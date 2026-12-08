package dashboard

import (
	"context"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

const statusQuery = `query dashboardEnvironmentStatus($organizationId: ID!, $ids: [ID!]!, $cursor: Cursor) {
  environments(organizationId: $organizationId, filter: {id: {in: $ids}}, cursor: $cursor) {
    cursor { next }
    items {
      id
      instances {
        id status deployedVersion availableUpgrade firingAlarmCount
        bundle { name version runtime { name version } }
        latestProvision { createdAt bundle { name version runtime { name version } } }
        latestDeployment { id status action createdAt }
        alarms { items { displayName currentState { status message occurredAt } } }
      }
    }
  }
}`

func (a *gqlAPI) EnvironmentStatus(ctx context.Context, ids []string, cursor string) ([]Environment, string, error) {
	return a.environments(ctx, "dashboardEnvironmentStatus", statusQuery, ids, cursor)
}

// FetchStatus reads what changes from moment to moment in the environments
// snap holds: each instance's status, version, latest deployment, and alarms.
// It returns a copy of snap with them, and everything that shapes the map,
// from which environments are in view to how they are linked, as it was.
func FetchStatus(ctx context.Context, api API, snap *Snapshot) (*Snapshot, error) {
	ids := make([]string, 0, len(snap.Environments))
	for _, env := range snap.Environments {
		ids = append(ids, env.ID)
	}
	status, err := loadIDs(ctx, ids, api.EnvironmentStatus)
	if err != nil {
		return nil, err
	}
	return withStatus(snap, status), nil
}

func withStatus(snap *Snapshot, status []Environment) *Snapshot {
	latest := map[string]Instance{}
	for _, env := range status {
		for _, inst := range env.Instances {
			cleanInstance(&inst)
			latest[inst.ID] = inst
		}
	}
	out := *snap
	out.Environments = slices.Clone(snap.Environments)
	for i := range out.Environments {
		env := &out.Environments[i]
		env.Instances = slices.Clone(env.Instances)
		for j := range env.Instances {
			inst := &env.Instances[j]
			s, ok := latest[inst.ID]
			if !ok {
				continue
			}
			inst.Status, inst.DeployedVersion, inst.AvailableUpgrade = s.Status, s.DeployedVersion, s.AvailableUpgrade
			inst.FiringAlarmCount, inst.Alarms = s.FiringAlarmCount, s.Alarms
			inst.Bundle, inst.LatestProvision, inst.LatestDeployment = s.Bundle, s.LatestProvision, s.LatestDeployment
		}
	}
	return &out
}

// refreshStatus re-reads the status of what is in view. While every
// environment streams its stash and the audit log is followed, the events
// already say when a deployment or an alarm moves, so the status is read
// only when one arrives.
func (m Model) refreshStatus() (Model, tea.Cmd) {
	if m.live() && m.cfg.EventPoll > 0 {
		return m, after(m.cfg.Refresh, refreshMsg{seq: m.refreshSeq})
	}
	if m.loading {
		return m, nil
	}
	return m.fetchStatus()
}

func (m Model) fetchStatus() (Model, tea.Cmd) {
	if m.snap == nil {
		return m.fetch()
	}
	m, ctx, cancel := m.startRead()
	api, now, snap, seq := m.api, m.cfg.Now, m.snap, m.fetchSeq
	return m, func() tea.Msg {
		defer cancel()
		next, err := FetchStatus(ctx, api, snap)
		return snapshotMsg{snap: next, err: err, at: now(), seq: seq}
	}
}

// startRead cancels a read still in flight, whose answer would be thrown
// away, and starts the next in line.
func (m Model) startRead() (Model, context.Context, context.CancelFunc) {
	if m.cancelFetch != nil {
		m.cancelFetch()
	}
	ctx, cancel := context.WithCancel(m.ctx())
	m.fetchSeq++
	m.loading, m.cancelFetch = true, cancel
	return m, ctx, cancel
}

// readAfter re-reads what events in view changed: everything, when one
// changes the shape of the map, or else only the status, when a deployment
// or an alarm moved.
func (m Model) readAfter(events []Event, poll tea.Cmd) (Model, tea.Cmd) {
	layout, status := false, false
	for _, ev := range events {
		layout = layout || m.reshapes(ev)
		status = status || m.changesTheView(ev)
	}
	var read tea.Cmd
	switch {
	case m.graph == nil:
	case layout:
		m, read = m.fetch()
	case status && m.loading:
		m.pendingStatus = true
	case status:
		m, read = m.fetchStatus()
	}
	return m, tea.Batch(poll, read)
}

// applyRead applies a read, then the status read an event asked for while
// it was in flight, since the read may have started before the event.
func (m Model) applyRead(msg snapshotMsg) (Model, tea.Cmd) {
	m, cmd := m.applySnapshot(msg)
	if m.loading || !m.pendingStatus {
		return m, cmd
	}
	m.pendingStatus = false
	m, read := m.fetchStatus()
	return m, tea.Batch(cmd, read)
}

var (
	// reshapingEvents add or remove an instance or a link between instances
	// in the environment they happen in.
	reshapingEvents = []string{"instance.created", "instance.deleted", "instance.moved", "connection.created", "connection.deleted"}
	// reachingEvents link an environment to a resource in another one, so
	// one outside the view can bring it a new neighbor.
	reachingEvents = []string{"remote_reference.", "environment_default."}
)

func (m Model) reshapes(ev Event) bool {
	for _, prefix := range reachingEvents {
		if strings.HasPrefix(ev.Type, prefix) {
			return true
		}
	}
	return slices.Contains(reshapingEvents, ev.Type) && m.graph != nil && m.graph.Env(ev.EnvID) != nil
}
