package environment

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/deployments"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/instances"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/streaming"
)

// FollowQuietWindow is how long the watcher waits with no active
// deployments and no fresh DeploymentEvents before declaring the
// rollout done. The environment deploys in dependency-ordered waves,
// so we can't bail the moment one wave's deployments are terminal —
// the next wave's haven't been created yet. The window has to outlast
// the gap between waves.
var FollowQuietWindow = 30 * time.Second

// FollowAPI is the narrow SDK surface FollowEnvironment needs. Tests
// supply a stub directly; production callers use [NewFollowAPI] to
// bind a *massdriver.Client.
type FollowAPI interface {
	// ListInstances pulls every instance in the environment up front so the
	// log-prefix column can be sized to the longest id and stay stable as
	// new deployments come online wave by wave.
	ListInstances(ctx context.Context, environmentID string) ([]types.Instance, error)
	StreamEnvironmentEvents(ctx context.Context, environmentID string) (*streaming.Stream[types.Event], error)
	GetDeployment(ctx context.Context, id string) (*types.Deployment, error)
	// LatestDeployment returns the instance's most recently created
	// deployment, or nil when it has none.
	LatestDeployment(ctx context.Context, instanceID string) (*types.Deployment, error)
	TailLogs(ctx context.Context, deploymentID string, w io.Writer) error
}

// NewFollowAPI returns the production [FollowAPI] backed by the SDK client.
func NewFollowAPI(c *massdriver.Client) FollowAPI { return sdkFollowAPI{c: c} }

type sdkFollowAPI struct{ c *massdriver.Client }

func (s sdkFollowAPI) ListInstances(ctx context.Context, environmentID string) ([]types.Instance, error) {
	return types.Collect(s.c.Instances.Iter(ctx, instances.ListInput{EnvironmentID: environmentID}))
}

func (s sdkFollowAPI) StreamEnvironmentEvents(ctx context.Context, environmentID string) (*streaming.Stream[types.Event], error) {
	return s.c.Environments.StreamEvents(ctx, environmentID)
}

func (s sdkFollowAPI) GetDeployment(ctx context.Context, id string) (*types.Deployment, error) {
	return s.c.Deployments.Get(ctx, id)
}

func (s sdkFollowAPI) LatestDeployment(ctx context.Context, instanceID string) (*types.Deployment, error) {
	page, err := s.c.Deployments.ListPage(ctx, deployments.ListInput{
		InstanceID: instanceID,
		SortBy:     deployments.SortByCreatedAt,
		SortOrder:  deployments.SortDesc,
		PageSize:   1,
	})
	if err != nil || len(page.Items) == 0 {
		return nil, err
	}
	return &page.Items[0], nil
}

func (s sdkFollowAPI) TailLogs(ctx context.Context, deploymentID string, w io.Writer) error {
	return s.c.Deployments.TailLogs(ctx, deploymentID, w)
}

// FollowEnvironment tails logs for every deployment that fires in an
// environment-level rollout, prefixing each line with the instance's
// id so the interleaved output stays grep-friendly.
//
// Subscribes to `environmentEvents` over WebSocket; every
// `DeploymentEvent` either kicks off a [Service.TailLogs] goroutine
// for a newly-seen deployment or updates the active set so the
// watcher knows when the rollout has gone quiet.
//
// Termination: when no deployments are active and no fresh
// DeploymentEvents have arrived for [FollowQuietWindow], the watcher
// exits. The environment deploys in dependency-ordered waves, so the
// quiet window has to outlast the gap between waves. It returns an
// error naming every deployment that did not complete.
//
// Events sent while the event stream was reconnecting never arrive, and
// an active deployment can go quiet for longer than the window. In both
// cases the watcher reads the deployments' state from the API.
func FollowEnvironment(ctx context.Context, api FollowAPI, envID string, w io.Writer) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// List instances first so we know the column width before any logs
	// land. New instances created later won't change the padding, but
	// for the env-deploy case that's never — fork created every instance
	// before the first deployment fires.
	insts, err := api.ListInstances(ctx, envID)
	if err != nil {
		return fmt.Errorf("list instances in %s: %w", envID, err)
	}
	padWidth := maxInstanceIDWidth(insts)

	events, err := api.StreamEnvironmentEvents(ctx, envID)
	if err != nil {
		return fmt.Errorf("subscribe to environment events for %s: %w", envID, err)
	}

	f := &follower{
		api:          api,
		insts:        insts,
		started:      time.Now(),
		lastActivity: time.Now(),
		sink:         newPrefixedSink(w, padWidth),
		seen:         map[string]followed{},
		active:       map[string]struct{}{},
	}

	defer f.tails.Wait()

	check := time.NewTicker(quietWindowTick(FollowQuietWindow))
	defer check.Stop()

	for {
		select {
		case ev, ok := <-events.C:
			if !ok {
				return f.streamEnded(events, envID)
			}
			if depEv, isDeploy := ev.(*types.DeploymentEvent); isDeploy {
				f.lastActivity = time.Now()
				f.handle(ctx, &depEv.Deployment)
			}

		case <-events.Resumed:
			f.resync(ctx)

		case <-check.C:
			if f.quiet(ctx) {
				return f.outcome()
			}

		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.Canceled) {
				return nil
			}
			return ctx.Err()
		}
	}
}

// followed is a deployment the watcher has seen.
type followed struct {
	instanceID string
	status     string
}

// follower holds the watcher's view of the rollout. Only FollowEnvironment's
// loop touches it; the tail goroutines only write to the sink.
type follower struct {
	api          FollowAPI
	insts        []types.Instance
	started      time.Time
	lastActivity time.Time
	sink         *prefixedSink
	seen         map[string]followed
	active       map[string]struct{}
	tails        sync.WaitGroup
}

// quiet reports whether the rollout is done: no active deployments and
// nothing new for [FollowQuietWindow]. Active deployments that have been
// quiet that long are read from the API in case their last event was lost.
func (f *follower) quiet(ctx context.Context) bool {
	if time.Since(f.lastActivity) < FollowQuietWindow {
		return false
	}
	if len(f.active) == 0 {
		return true
	}
	f.resync(ctx)
	return false
}

// handle kicks off a tail goroutine the first time we see a deployment
// and tracks whether it's still active. A deployment that arrives
// already-terminal still gets its logs streamed — TailLogs surfaces the
// historical batch and returns cleanly when the deployment is past
// terminal.
//
// A tail that fails prints one line under its instance's prefix and does
// not stop the follow: the other deployments in the rollout keep their
// tails.
func (f *follower) handle(ctx context.Context, d *types.Deployment) {
	depID := d.ID
	if depID == "" {
		return
	}

	entry, taken := f.seen[depID]
	if !taken {
		// Need the instance id to label this deployment's log lines.
		// The event payload trims it for bandwidth; one round-trip per
		// new deployment is cheap.
		dep, getErr := f.api.GetDeployment(ctx, depID)
		if getErr != nil || dep.Instance == nil {
			f.seen[depID] = followed{status: d.Status}
			return
		}
		entry.instanceID = dep.Instance.ID
		prefixWriter := f.sink.For(dep.Instance.ID)

		f.tails.Add(1)
		go func() {
			defer f.tails.Done()
			if tailErr := f.api.TailLogs(ctx, depID, prefixWriter); tailErr != nil && ctx.Err() == nil {
				fmt.Fprintf(prefixWriter, "stopped following deployment %s: %v\n", depID, tailErr)
			}
		}()
	}
	entry.status = d.Status
	f.seen[depID] = entry

	if deployments.IsTerminal(d.Status) {
		delete(f.active, depID)
	} else {
		f.active[depID] = struct{}{}
	}
}

// resync reads from the API what the event stream may have missed: the
// status of each active deployment, and any deployment created since the
// watcher started that it has not seen. A failed read leaves that
// deployment as it was, to be read again on the next resync.
func (f *follower) resync(ctx context.Context) {
	f.lastActivity = time.Now()
	for depID := range f.active {
		if dep, err := f.api.GetDeployment(ctx, depID); err == nil {
			f.handle(ctx, dep)
		}
	}
	for _, inst := range f.insts {
		dep, err := f.api.LatestDeployment(ctx, inst.ID)
		if err != nil || dep == nil || dep.CreatedAt.Before(f.started) {
			continue
		}
		if _, taken := f.seen[dep.ID]; !taken {
			f.handle(ctx, dep)
		}
	}
}

// streamEnded returns the event stream's error, or the rollout's outcome
// when the server ended the stream.
func (f *follower) streamEnded(events *streaming.Stream[types.Event], envID string) error {
	if err := events.Err(); err != nil {
		return fmt.Errorf("environment events for %s: %w", envID, err)
	}
	return f.outcome()
}

// outcome reports every followed deployment that ended in a status other
// than COMPLETED.
func (f *follower) outcome() error {
	var failed []string
	for depID, d := range f.seen {
		if d.status == string(deployments.StatusCompleted) {
			continue
		}
		name := d.instanceID
		if name == "" {
			name = "deployment " + depID
		}
		failed = append(failed, fmt.Sprintf("%s %s", name, d.status))
	}
	if len(failed) == 0 {
		return nil
	}
	slices.Sort(failed)
	return fmt.Errorf("%d deployment(s) did not complete: %s", len(failed), strings.Join(failed, ", "))
}

// quietWindowTick chooses how often to check the termination condition.
// Polling at the quiet window itself feels laggy; polling at 1/4 of it
// gives us a tighter "is the rollout actually idle" answer without
// burning cycles.
func quietWindowTick(window time.Duration) time.Duration {
	tick := window / 4
	if tick < 250*time.Millisecond {
		tick = 250 * time.Millisecond
	}
	return tick
}

// maxInstanceIDWidth returns the longest instance.ID across the list, used
// to right-pad log prefixes so multi-instance tails stay column-aligned
// (no horizontal jitter as `[fancy-claude-pg]` and `[fancy-claude-mysql]`
// interleave).
func maxInstanceIDWidth(insts []types.Instance) int {
	width := 0
	for _, inst := range insts {
		if n := len(inst.ID); n > width {
			width = n
		}
	}
	return width
}

// prefixedSink serializes interleaved writes from per-instance tail
// goroutines and tags each line with the instance id. Writers handed
// out by [prefixedSink.For] line-buffer until they see a `\n`, then
// emit a single `[id] <line>` write under the sink's mutex so two
// goroutines never scribble on top of each other.
//
// Each prefix is right-padded to padWidth (the longest instance id in
// the environment) so multi-instance tails stay column-aligned.
type prefixedSink struct {
	mu       sync.Mutex
	w        io.Writer
	padWidth int
}

func newPrefixedSink(w io.Writer, padWidth int) *prefixedSink {
	return &prefixedSink{w: w, padWidth: padWidth}
}

// For returns an io.Writer that prefixes every line it writes with
// "[<id>] " (padded to the sink's column width) and forwards to the
// shared writer.
func (s *prefixedSink) For(id string) io.Writer {
	padding := s.padWidth - len(id)
	if padding < 0 {
		padding = 0
	}
	// "[" + id + "]" + repeated space + trailing separator
	prefix := make([]byte, 0, 3+len(id)+padding+1)
	prefix = append(prefix, '[')
	prefix = append(prefix, id...)
	prefix = append(prefix, ']')
	for range padding {
		prefix = append(prefix, ' ')
	}
	prefix = append(prefix, ' ')
	return &prefixedWriter{sink: s, prefix: prefix}
}

type prefixedWriter struct {
	sink   *prefixedSink
	prefix []byte
	buf    bytes.Buffer
}

func (p *prefixedWriter) Write(b []byte) (int, error) {
	n := len(b)
	p.buf.Write(b)
	if writeErr := p.flushCompleteLines(); writeErr != nil {
		return n, writeErr
	}
	return n, nil
}

// flushCompleteLines emits every fully-terminated line in the buffer
// under the sink mutex. A trailing partial line stays in the buffer
// until the next Write provides the terminating newline.
func (p *prefixedWriter) flushCompleteLines() error {
	for {
		raw := p.buf.Bytes()
		idx := bytes.IndexByte(raw, '\n')
		if idx < 0 {
			return nil
		}
		line := raw[:idx+1]
		p.sink.mu.Lock()
		if _, err := p.sink.w.Write(p.prefix); err != nil {
			p.sink.mu.Unlock()
			return err
		}
		if _, err := p.sink.w.Write(line); err != nil {
			p.sink.mu.Unlock()
			return err
		}
		p.sink.mu.Unlock()
		p.buf.Next(idx + 1)
	}
}
