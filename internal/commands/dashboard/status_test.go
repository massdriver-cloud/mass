package dashboard_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/massdriver-cloud/mass/internal/commands/dashboard"
)

// firstReads is how many environment reads the fixture's first load takes:
// the focus, then the ring around it.
const firstReads = 2

func TestReadsAfterRefreshesAndEvents(t *testing.T) {
	tests := []struct {
		name       string
		refresh    time.Duration
		event      dashboard.Event
		wantLayout bool
		wantStatus bool
	}{
		{name: "a refresh reads status", refresh: time.Millisecond, wantStatus: true},
		{name: "a deployment reads status", event: dashboard.Event{Type: "deployment.completed", EnvID: "billing-dev"}, wantStatus: true},
		{name: "an alarm reads status", event: dashboard.Event{Type: "alarm_state.created", EnvID: "care-dev"}, wantStatus: true},
		{name: "an instance created reads the layout", event: dashboard.Event{Type: "instance.created", EnvID: "care-dev"}, wantLayout: true},
		{name: "an instance deleted reads the layout", event: dashboard.Event{Type: "instance.deleted", EnvID: "platform-dev"}, wantLayout: true},
		{name: "a connection created reads the layout", event: dashboard.Event{Type: "connection.created", EnvID: "billing-dev"}, wantLayout: true},
		{name: "a remote reference anywhere reads the layout", event: dashboard.Event{Type: "remote_reference.assigned", EnvID: "far-prod"}, wantLayout: true},
		{name: "an environment default reads the layout", event: dashboard.Event{Type: "environment_default.created", EnvID: "far-prod"}, wantLayout: true},
		{name: "an instance created out of view reads nothing", event: dashboard.Event{Type: "instance.created", EnvID: "far-prod"}},
		{name: "a deployment out of view reads nothing", event: dashboard.Event{Type: "deployment.completed", EnvID: "far-prod"}},
		{name: "a secret reads nothing", event: dashboard.Event{Type: "secret.set", EnvID: "care-dev"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			api := fixture()
			if tc.event.Type != "" {
				ev := tc.event
				ev.ID, ev.At = "ev", fixedNow()
				api.eventReads = []dashboard.Log{{}, {Events: []dashboard.Event{ev}}}
			}
			cfg := config(&opener{})
			cfg.Refresh = tc.refresh
			var m tea.Model = dashboard.NewModel(api, cfg)
			m, _ = m.Update(tea.WindowSizeMsg{Width: 200, Height: 48})
			pump(t, m, []tea.Cmd{m.Init()}, 30)
			if layout := len(api.envReads) > firstReads; layout != tc.wantLayout {
				t.Errorf("read the layout %d times, want a second read %v", len(api.envReads), tc.wantLayout)
			}
			if status := len(api.statusReads) > 0; status != tc.wantStatus {
				t.Errorf("read status %d times, want a read %v", len(api.statusReads), tc.wantStatus)
			}
		})
	}
}

// pumpFor is pump for commands that can block, as waiting on a live stream
// does: one that has not answered in a moment is dropped. It returns what is
// still queued, to go on with.
func pumpFor(t *testing.T, m tea.Model, queue []tea.Cmd, steps int) (tea.Model, []tea.Cmd) {
	t.Helper()
	for i := 0; i < steps && len(queue) > 0; i++ {
		cmd := queue[0]
		queue = queue[1:]
		if cmd == nil {
			continue
		}
		done := make(chan tea.Msg, 1)
		go func() { done <- cmd() }()
		var msg tea.Msg
		select {
		case msg = <-done:
		case <-time.After(200 * time.Millisecond):
			continue
		}
		if batch, ok := msg.(tea.BatchMsg); ok {
			queue = append(queue, batch...)
			continue
		}
		var next tea.Cmd
		m, next = m.Update(msg)
		queue = append(queue, next)
	}
	return m, queue
}

func TestLiveViewsSkipTheRefreshTimer(t *testing.T) {
	tests := []struct {
		name       string
		held       bool
		wantStatus bool
	}{
		{name: "every environment streams", held: true},
		{name: "streams end and the stash is polled", wantStatus: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			api := fixture()
			api.streamed, api.holdStreams = map[string][]dashboard.StashEvent{}, tc.held
			cfg := config(&opener{})
			cfg.Refresh = time.Millisecond
			var m tea.Model = dashboard.NewModel(api, cfg)
			m, _ = m.Update(tea.WindowSizeMsg{Width: 200, Height: 48})
			m, queue := pumpFor(t, m, []tea.Cmd{m.Init()}, 30)
			if tc.held && len(api.subscribed) != 3 {
				t.Fatalf("subscribed %v, want every environment in view", api.subscribed)
			}
			// A refresh already queued before the streams came up still reads.
			m, queue = pumpFor(t, m, queue, 20)
			reads, statuses := len(api.envReads), len(api.statusReads)
			pumpFor(t, m, queue, 30)
			if more := len(api.statusReads) > statuses; more != tc.wantStatus || len(api.envReads) != reads {
				t.Errorf("read status %d more times and the layout %d more; want status reads %v, no layout reads",
					len(api.statusReads)-statuses, len(api.envReads)-reads, tc.wantStatus)
			}
		})
	}
}

func TestStatusKeepsTheLayout(t *testing.T) {
	api := fixture()
	var tm tea.Model = dashboard.NewModel(api, config(&opener{}))
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 200, Height: 48})
	tm, queue := pumpFor(t, tm, []tea.Cmd{tm.Init()}, 12)
	m, _ := tabTo(t, tm.(dashboard.Model), "billing-dev") //nolint:errcheck,forcetypeassert // Update always returns a Model
	if out := view(m); !strings.Contains(out, "1 alarming") || !strings.Contains(out, "3 environments") {
		t.Fatalf("view before:\n%s", out)
	}

	care := api.envPages[0][1]
	care.Instances = slices.Clone(care.Instances)
	care.Instances[1].Alarms = dashboard.AlarmsPage{Items: []dashboard.Alarm{
		{DisplayName: "Queue backed up", CurrentState: &dashboard.AlarmState{Status: "ALARM", Message: "deep"}},
	}}
	care.Instances[0].Dependencies = append(slices.Clone(care.Instances[0].Dependencies), dependsOn("sandbox-demo-db", "sandbox-demo"))
	care.Instances = append(care.Instances, dashboard.Instance{ID: "care-dev-new", Status: "PROVISIONED"})
	api.statusEnvs = []dashboard.Environment{api.envPages[0][0], care, api.envPages[0][2]}

	deployed := dashboard.Event{ID: "d1", Type: "deployment.completed", EnvID: "care-dev", At: fixedNow()}
	api.eventReads = append(make([]dashboard.Log, api.eventCalls), dashboard.Log{Events: []dashboard.Event{deployed}})
	reads, statuses := len(api.envReads), len(api.statusReads)
	tm, _ = pumpFor(t, m, queue, 40)
	m = tm.(dashboard.Model) //nolint:errcheck,forcetypeassert // Update always returns a Model
	if len(api.statusReads) != statuses+1 || len(api.envReads) != reads {
		t.Fatalf("read status %d times and the layout %d; want one status read and no layout read",
			len(api.statusReads)-statuses, len(api.envReads)-reads)
	}
	if m.Focus() != "care-dev" || m.Selected() != "billing-dev" {
		t.Errorf("focus %s, selected %s; a status read should leave both where they were", m.Focus(), m.Selected())
	}
	out := view(m)
	if !strings.Contains(out, "2 alarming") {
		t.Errorf("the status read should bring the new alarm:\n%s", out)
	}
	if !strings.Contains(out, "3 environments") || strings.Contains(out, "sandbox") {
		t.Errorf("a status read should not change what is in view:\n%s", out)
	}
}

func TestStatusQueryRetriesSmallerPages(t *testing.T) {
	client := &costlyClient{most: 20}
	api := dashboard.NewAPIWithClient(client, dashboard.Services{Audit: &fakeAudit{}}, "acme")
	for range 2 {
		envs, _, err := api.EnvironmentStatus(t.Context(), []string{"e1"}, "")
		if err != nil || len(envs) != 1 {
			t.Fatalf("EnvironmentStatus = %v, %v", envs, err)
		}
	}
	if want := []int{50, 18, 18}; !slices.Equal(client.limits, want) {
		t.Errorf("limits = %v, want %v", client.limits, want)
	}
}

func TestStatusEventDuringARead(t *testing.T) {
	api := fixture()
	var tm tea.Model = dashboard.NewModel(api, config(&opener{}))
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 200, Height: 48})
	tm, queue := pumpFor(t, tm, []tea.Cmd{tm.Init()}, 12)
	m, read := pressCmd(tm.(dashboard.Model), "r") //nolint:errcheck,forcetypeassert // Update always returns a Model

	deployed := dashboard.Event{ID: "d1", Type: "deployment.completed", EnvID: "care-dev", At: fixedNow()}
	api.eventReads = append(make([]dashboard.Log, api.eventCalls), dashboard.Log{Events: []dashboard.Event{deployed}})
	calls, reads, statuses := api.eventCalls, len(api.envReads), len(api.statusReads)
	tm = m
	for range 40 {
		if api.eventCalls > calls {
			break
		}
		tm, queue = pumpFor(t, tm, queue, 1)
	}
	if api.eventCalls <= calls || len(api.statusReads) != statuses {
		t.Fatalf("read the audit log %d more times and status %d; want the event to land while the read is in flight",
			api.eventCalls-calls, len(api.statusReads)-statuses)
	}
	pumpFor(t, tm, append(queue, read), 40)
	if len(api.statusReads) != statuses+1 || len(api.envReads) != reads+firstReads {
		t.Errorf("read status %d times and the layout %d; want the read in flight, then one status read",
			len(api.statusReads)-statuses, len(api.envReads)-reads)
	}
}
