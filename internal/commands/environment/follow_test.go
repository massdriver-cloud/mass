package environment_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/massdriver-cloud/mass/internal/commands/environment"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/streaming"
)

// stubFollowAPI is an in-test stub for environment.FollowAPI. Each test
// pushes events on `events`; the channel is closed (or ctx cancelled) to
// signal end-of-stream. TailLogs serves canned log text per deployment.
type stubFollowAPI struct {
	mu sync.Mutex

	instances []types.Instance

	events    chan types.Event
	resumed   chan struct{}
	streamErr error

	// instance ID returned by GetDeployment, keyed by deployment ID.
	depToInstance map[string]string
	depGetErr     error
	// status returned by GetDeployment, keyed by deployment ID.
	depStatus map[string]string
	// deployments returned by DeploymentsSince, keyed by instance ID.
	created map[string][]types.Deployment
	// getFailures is how many of the next GetDeployment calls fail.
	getFailures int

	logs   map[string]string
	logErr map[string]error
}

func newStubFollowAPI() *stubFollowAPI {
	return &stubFollowAPI{
		events:        make(chan types.Event, 32),
		resumed:       make(chan struct{}, 1),
		depToInstance: map[string]string{},
		depStatus:     map[string]string{},
		created:       map[string][]types.Deployment{},
		logs:          map[string]string{},
		logErr:        map[string]error{},
	}
}

func (s *stubFollowAPI) ListInstances(_ context.Context, _ string) ([]types.Instance, error) {
	return s.instances, nil
}

func (s *stubFollowAPI) StreamEnvironmentEvents(_ context.Context, _ string) (*streaming.Stream[types.Event], error) {
	stream := streaming.New(s.events, func() error {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.streamErr
	})
	stream.Resumed = s.resumed
	return stream, nil
}

func (s *stubFollowAPI) DeploymentsSince(_ context.Context, instanceID string, since time.Time) ([]types.Deployment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []types.Deployment
	for _, d := range s.created[instanceID] {
		if !d.CreatedAt.Before(since) {
			out = append(out, d)
		}
	}
	return out, nil
}

func (s *stubFollowAPI) setStatus(depID, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.depStatus[depID] = status
}

func (s *stubFollowAPI) GetDeployment(_ context.Context, id string) (*types.Deployment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.depGetErr != nil {
		return nil, s.depGetErr
	}
	if s.getFailures > 0 {
		s.getFailures--
		return nil, errors.New("502 Bad Gateway")
	}
	return &types.Deployment{
		ID:       id,
		Status:   s.depStatus[id],
		Instance: &types.Instance{ID: s.depToInstance[id]},
	}, nil
}

func (s *stubFollowAPI) TailLogs(_ context.Context, deploymentID string, w io.Writer) error {
	s.mu.Lock()
	logErr := s.logErr[deploymentID]
	logText := s.logs[deploymentID]
	s.mu.Unlock()
	if logErr != nil {
		return logErr
	}
	_, err := io.WriteString(w, logText)
	return err
}

func TestFollowEnvironment_PrefixesLinesWithInstanceID(t *testing.T) {
	environment.FollowQuietWindow = 100 * time.Millisecond                 //nolint:reassign // intentionally shortened in tests
	t.Cleanup(func() { environment.FollowQuietWindow = 30 * time.Second }) //nolint:reassign // restore default

	api := newStubFollowAPI()
	api.instances = []types.Instance{
		{ID: "ecomm-prod-db"},    // 13 chars
		{ID: "ecomm-prod-mysql"}, // 16 chars — sets pad width
	}
	api.depToInstance["dep-db-1"] = "ecomm-prod-db"
	api.depToInstance["dep-app-1"] = "ecomm-prod-mysql"
	api.logs["dep-db-1"] = "applying db schema\nmigrations done\n"
	api.logs["dep-app-1"] = "starting mysql\nready\n"

	// Fire a RUNNING then COMPLETED event for each deployment.
	api.events <- &types.DeploymentEvent{Deployment: types.Deployment{ID: "dep-db-1", Status: "RUNNING"}}
	api.events <- &types.DeploymentEvent{Deployment: types.Deployment{ID: "dep-app-1", Status: "RUNNING"}}
	api.events <- &types.DeploymentEvent{Deployment: types.Deployment{ID: "dep-db-1", Status: "COMPLETED"}}
	api.events <- &types.DeploymentEvent{Deployment: types.Deployment{ID: "dep-app-1", Status: "COMPLETED"}}
	// Don't close `events` — the watcher exits via the quiet window after
	// both deployments have transitioned to terminal status.

	var buf bytes.Buffer
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	if err := environment.FollowEnvironment(ctx, api, "ecomm-prod", &buf); err != nil {
		t.Fatalf("FollowEnvironment: %v", err)
	}

	// Pad width = 16 (mysql id). Shorter ids get 3 spaces of padding after `]`.
	out := buf.String()
	for _, want := range []string{
		"[ecomm-prod-db]    applying db schema\n",
		"[ecomm-prod-db]    migrations done\n",
		"[ecomm-prod-mysql] starting mysql\n",
		"[ecomm-prod-mysql] ready\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing expected line %q in output:\n%s", want, out)
		}
	}
}

func TestFollowEnvironment_ExitsWhenStreamCloses(t *testing.T) {
	api := newStubFollowAPI()
	close(api.events)

	var buf bytes.Buffer
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()

	if err := environment.FollowEnvironment(ctx, api, "ecomm-prod", &buf); err != nil {
		t.Fatalf("FollowEnvironment: %v", err)
	}
	if buf.Len() != 0 {
		t.Errorf("expected no output when no deployments fire; got %q", buf.String())
	}
}

func TestFollowEnvironment_PropagatesSubscribeError(t *testing.T) {
	api := errorAPI{err: errors.New("ws handshake failed")}

	err := environment.FollowEnvironment(t.Context(), api, "ecomm-prod", io.Discard)
	if err == nil || !strings.Contains(err.Error(), "ws handshake failed") {
		t.Errorf("expected subscribe error, got %v", err)
	}
}

type errorAPI struct{ err error }

func (e errorAPI) StreamEnvironmentEvents(_ context.Context, _ string) (*streaming.Stream[types.Event], error) {
	return nil, e.err
}
func (errorAPI) ListInstances(_ context.Context, _ string) ([]types.Instance, error) {
	return []types.Instance{}, nil
}
func (errorAPI) GetDeployment(_ context.Context, _ string) (*types.Deployment, error) {
	return &types.Deployment{}, nil
}
func (e errorAPI) DeploymentsSince(_ context.Context, _ string, _ time.Time) ([]types.Deployment, error) {
	return nil, e.err
}
func (errorAPI) TailLogs(_ context.Context, _ string, _ io.Writer) error { return nil }

func TestFollowEnvironment_ReturnsStreamError(t *testing.T) {
	api := newStubFollowAPI()
	api.streamErr = errors.New("websocket: close 1006 (abnormal closure)")
	close(api.events)

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()

	err := environment.FollowEnvironment(ctx, api, "ecomm-prod", io.Discard)
	if err == nil || err.Error() != "environment events for ecomm-prod: websocket: close 1006 (abnormal closure)" {
		t.Errorf("err = %v, want the stream's error", err)
	}
}

func TestFollowEnvironment_KeepsFollowingWhenOneTailFails(t *testing.T) {
	environment.FollowQuietWindow = 100 * time.Millisecond                 //nolint:reassign // intentionally shortened in tests
	t.Cleanup(func() { environment.FollowQuietWindow = 30 * time.Second }) //nolint:reassign // restore default

	api := newStubFollowAPI()
	api.instances = []types.Instance{{ID: "ecomm-prod-db"}, {ID: "ecomm-prod-app"}}
	api.depToInstance["dep-db-1"] = "ecomm-prod-db"
	api.depToInstance["dep-app-1"] = "ecomm-prod-app"
	api.logErr["dep-db-1"] = errors.New("absinthe socket closed")
	api.logs["dep-app-1"] = "ready\n"

	api.events <- &types.DeploymentEvent{Deployment: types.Deployment{ID: "dep-db-1", Status: "RUNNING"}}
	api.events <- &types.DeploymentEvent{Deployment: types.Deployment{ID: "dep-app-1", Status: "RUNNING"}}
	api.events <- &types.DeploymentEvent{Deployment: types.Deployment{ID: "dep-db-1", Status: "COMPLETED"}}
	api.events <- &types.DeploymentEvent{Deployment: types.Deployment{ID: "dep-app-1", Status: "COMPLETED"}}

	var buf bytes.Buffer
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	if err := environment.FollowEnvironment(ctx, api, "ecomm-prod", &buf); err != nil {
		t.Fatalf("FollowEnvironment: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"[ecomm-prod-db]  stopped following deployment dep-db-1: absinthe socket closed\n",
		"[ecomm-prod-app] ready\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in output:\n%s", want, out)
		}
	}
}

func shortenQuietWindow(t *testing.T) {
	t.Helper()
	environment.FollowReadRetry = time.Millisecond                         //nolint:reassign // intentionally shortened in tests
	t.Cleanup(func() { environment.FollowReadRetry = time.Second })        //nolint:reassign // restore default
	environment.FollowQuietWindow = 100 * time.Millisecond                 //nolint:reassign // intentionally shortened in tests
	t.Cleanup(func() { environment.FollowQuietWindow = 30 * time.Second }) //nolint:reassign // restore default
}

func TestFollowEnvironment_Outcomes(t *testing.T) {
	shortenQuietWindow(t)

	tests := []struct {
		name string
		// setup queues events and API state on a stub whose instances are
		// ecomm-prod-db (dep-db-1) and ecomm-prod-app (dep-app-1).
		setup   func(api *stubFollowAPI)
		wantErr string
		wantOut []string
	}{
		{
			name: "a failed deployment fails the follow",
			setup: func(api *stubFollowAPI) {
				api.events <- &types.DeploymentEvent{Deployment: types.Deployment{ID: "dep-db-1", Status: "FAILED"}}
				api.events <- &types.DeploymentEvent{Deployment: types.Deployment{ID: "dep-app-1", Status: "COMPLETED"}}
			},
			wantErr: "1 deployment(s) did not complete: ecomm-prod-db FAILED",
		},
		{
			name: "after a resume, deployments that changed or started during the gap are read back",
			setup: func(api *stubFollowAPI) {
				api.events <- &types.DeploymentEvent{Deployment: types.Deployment{ID: "dep-db-1", Status: "RUNNING"}}
				api.setStatus("dep-db-1", "COMPLETED")
				api.setStatus("dep-app-1", "COMPLETED")
				api.created["ecomm-prod-app"] = []types.Deployment{
					{ID: "dep-app-1", Status: "COMPLETED", CreatedAt: time.Now().Add(time.Minute)},
					{ID: "dep-app-0", Status: "COMPLETED", CreatedAt: time.Now().Add(-time.Hour)},
				}
				api.resumed <- struct{}{}
			},
			wantOut: []string{"[ecomm-prod-app] app ready\n"},
		},
		{
			name: "a deployment that went quiet is read back",
			setup: func(api *stubFollowAPI) {
				api.events <- &types.DeploymentEvent{Deployment: types.Deployment{ID: "dep-db-1", Status: "RUNNING"}}
				api.setStatus("dep-db-1", "COMPLETED")
			},
		},
		{
			name: "a failed read of a new deployment is retried",
			setup: func(api *stubFollowAPI) {
				api.getFailures = 3
				api.events <- &types.DeploymentEvent{Deployment: types.Deployment{ID: "dep-app-1", Status: "RUNNING"}}
				api.events <- &types.DeploymentEvent{Deployment: types.Deployment{ID: "dep-app-1", Status: "COMPLETED"}}
			},
			wantOut: []string{"[ecomm-prod-app] app ready\n"},
		},
		{
			name: "a deployment that can never be read ends the follow",
			setup: func(api *stubFollowAPI) {
				api.depGetErr = errors.New("deployment not found")
				api.events <- &types.DeploymentEvent{Deployment: types.Deployment{ID: "dep-db-1", Status: "RUNNING"}}
			},
			wantErr: "1 deployment(s) did not complete: deployment dep-db-1 RUNNING",
		},
		{
			name: "a failed read of a finished deployment is retried",
			setup: func(api *stubFollowAPI) {
				api.getFailures = 2
				api.events <- &types.DeploymentEvent{Deployment: types.Deployment{ID: "dep-app-1", Status: "COMPLETED"}}
			},
			wantOut: []string{"[ecomm-prod-app] app ready\n"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newStubFollowAPI()
			api.instances = []types.Instance{{ID: "ecomm-prod-db"}, {ID: "ecomm-prod-app"}}
			api.depToInstance["dep-db-1"] = "ecomm-prod-db"
			api.depToInstance["dep-app-1"] = "ecomm-prod-app"
			api.logs["dep-app-1"] = "app ready\n"
			tt.setup(api)

			var buf bytes.Buffer
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()

			err := environment.FollowEnvironment(ctx, api, "ecomm-prod", &buf)
			if tt.wantErr == "" && err != nil {
				t.Fatalf("FollowEnvironment: %v", err)
			}
			if tt.wantErr != "" && (err == nil || err.Error() != tt.wantErr) {
				t.Fatalf("err = %v, want %q", err, tt.wantErr)
			}
			for _, want := range tt.wantOut {
				if !strings.Contains(buf.String(), want) {
					t.Errorf("missing %q in output:\n%s", want, buf.String())
				}
			}
		})
	}
}

func TestFollowEnvironment_InterruptReportsEndedFailures(t *testing.T) {
	api := newStubFollowAPI()
	api.instances = []types.Instance{{ID: "ecomm-prod-db"}, {ID: "ecomm-prod-app"}}
	api.depToInstance["dep-db-1"] = "ecomm-prod-db"
	api.depToInstance["dep-app-1"] = "ecomm-prod-app"
	api.events <- &types.DeploymentEvent{Deployment: types.Deployment{ID: "dep-db-1", Status: "FAILED"}}
	api.events <- &types.DeploymentEvent{Deployment: types.Deployment{ID: "dep-app-1", Status: "RUNNING"}}

	ctx, cancel := context.WithCancel(t.Context())
	time.AfterFunc(200*time.Millisecond, cancel)

	err := environment.FollowEnvironment(ctx, api, "ecomm-prod", io.Discard)
	want := "1 deployment(s) did not complete: ecomm-prod-db FAILED"
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

func TestFollowEnvironment_InterruptWithNothingFailedExitsCleanly(t *testing.T) {
	api := newStubFollowAPI()
	api.instances = []types.Instance{{ID: "ecomm-prod-app"}}
	api.depToInstance["dep-app-1"] = "ecomm-prod-app"
	api.events <- &types.DeploymentEvent{Deployment: types.Deployment{ID: "dep-app-1", Status: "RUNNING"}}

	ctx, cancel := context.WithCancel(t.Context())
	time.AfterFunc(200*time.Millisecond, cancel)

	if err := environment.FollowEnvironment(ctx, api, "ecomm-prod", io.Discard); err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}
