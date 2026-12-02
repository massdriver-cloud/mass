package dashboard_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Khan/genqlient/graphql"
	"github.com/massdriver-cloud/mass/internal/commands/dashboard"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/stash"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/viewer"
)

func note(surface, typename, id, template string) dashboard.Annotation {
	return dashboard.Annotation{Kind: "NOTE", Surfaces: []string{surface}, Template: template,
		Entity: dashboard.AnnotationEntity{Typename: typename, ID: id}}
}

func withNotes() *fakeAPI {
	api := withStash()
	api.stash = append(api.stash,
		text(dashboard.Scope{Kind: stash.ScopeProject, ID: "care"}, "release-train", "2026.12"),
		text(dashboard.Scope{Kind: stash.ScopeInstance, ID: "care-dev-app"}, "owner", "visits-team"),
	)
	api.envPages[0][1].Instances[1].Component = ref("care-queue", "")
	edge := note(dashboard.SurfaceCanvasEdge, "Link", "l1", "{{ source.stash[\"md/v1/traffic\"].rps }} rps into {{ destination.id }}")
	edge.Entity.FromComponent, edge.Entity.ToComponent = ref("care-app", ""), ref("care-queue", "")
	api.annotations = map[string][]dashboard.Annotation{"care": {
		note(dashboard.SurfaceCanvasLegend, "Environment", "care-dev", "## Health: **{{ environment.id }}** ![chart](https://x/y.png)\n\nsee [runbook](https://wiki)"),
		note(dashboard.SurfaceCanvasNode, "Component", "care-app", "owned by {{ instance.stash.owner }}, {{ instance.stash[\"md/v1/health\"].state }}"),
		note(dashboard.SurfaceCanvasNode, "Component", "care-app", "component [{{ component.id }}{{ component.stash.owner }}]"),
		note(dashboard.SurfaceProject, "Project", "care", "train {{ project.stash[\"release-train\"] }}"),
		note(dashboard.SurfaceCanvasLegend, "Environment", "care-dev", "{% if %}"),
		edge,
	}}
	return api
}

func TestNotes(t *testing.T) {
	g := graphOf(t, withNotes())
	care := g.Env("care-dev")
	if !equal(care.ProjectNotes, []string{"train 2026.12"}) {
		t.Errorf("project notes = %q", care.ProjectNotes)
	}
	if len(care.Notes) != 3 || care.Notes[0] != "Health: care-dev" || care.Notes[1] != "see runbook" ||
		!strings.HasPrefix(care.Notes[2], "(note does not render") {
		t.Errorf("environment notes = %q, want markdown reduced to text and a broken template named", care.Notes)
	}
	if got := g.Instance("care-dev-app").Notes; !equal(got, []string{"owned by visits-team, degraded", "component []"}) {
		t.Errorf("instance notes = %q, want component notes on its instance with no component binding", got)
	}
	if len(care.LinkNotes) != 1 || care.LinkNotes[0].Text != "40 rps into care-dev-queue" || care.LinkNotes[0].From != "care-dev-app" {
		t.Errorf("link notes = %+v", care.LinkNotes)
	}
}

func TestNotesInTheView(t *testing.T) {
	out := view(press(loaded(t, withNotes(), config(&opener{}), 200, 60), "/", "c", "a", "r", "e", "enter"))
	for _, want := range []string{"✎ train 2026.12", "✎ Health: care-dev", "✎ owned by visits-team, degraded", "NOTES ON LINKS", "app ⟶ queue", "40 rps into care-dev-queue"} {
		if !strings.Contains(out, want) {
			t.Errorf("view is missing %q:\n%s", want, out)
		}
	}
}

func TestAnnotationsShowNoErrorWhenForbidden(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		wantErr bool
	}{
		{name: "a service account", err: errors.New("You do not have permission to use annotations as a service account")},
		{name: "a refusal", err: &graphql.HTTPError{StatusCode: http.StatusForbidden}},
		{name: "a failure", err: errors.New("boom"), wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			api := withNotes()
			api.annErr = tc.err
			snap := fixtureSnapshotFrom(t, api)
			if (snap.AnnotationsErr != nil) != tc.wantErr || len(snap.Annotations) != 0 {
				t.Errorf("annotations = %d, err %v; want none, err %v", len(snap.Annotations), snap.AnnotationsErr, tc.wantErr)
			}
			out := view(press(loaded(t, api, config(&opener{}), 200, 60), "?"))
			if strings.Contains(out, "could not be read") != tc.wantErr || strings.Contains(out, "personal access token. This profile") {
				t.Errorf("help should mention notes only for a failure:\n%s", out)
			}
		})
	}
}

type fakeViewer struct {
	kind  viewer.Kind
	calls int
}

func (f *fakeViewer) Get(context.Context) (*viewer.Viewer, error) {
	f.calls++
	return &viewer.Viewer{Kind: f.kind}, nil
}

// refusingClient answers like recordingClient, and refuses annotations with
// refuse when it is set. Fetch sends its reads at once, so it takes them one
// at a time.
type refusingClient struct {
	recordingClient
	mu     sync.Mutex
	refuse error
	notes  int
}

func (c *refusingClient) MakeRequest(ctx context.Context, req *graphql.Request, resp *graphql.Response) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if req.OpName == "dashboardAnnotations" {
		c.notes++
		if c.refuse != nil {
			return c.refuse
		}
	}
	return c.recordingClient.MakeRequest(ctx, req, resp)
}

func TestAnnotationsStopForAServiceAccount(t *testing.T) {
	forbidden := errors.New(`input:2:3: You do not have permission to use annotations as a service account`)
	tests := []struct {
		name      string
		kind      viewer.Kind
		refuse    error
		wantNotes int
		wantRead  int
		wantErr   bool
	}{
		{name: "a person reads them each time", kind: viewer.KindAccount, wantNotes: 2, wantRead: 2},
		{name: "a service account never asks", kind: viewer.KindServiceAccount},
		{name: "a refusal by its text asks again, quietly", kind: viewer.KindAccount, refuse: forbidden, wantNotes: 2},
		{name: "a 403 stops the asking", kind: viewer.KindAccount, refuse: &graphql.HTTPError{StatusCode: http.StatusForbidden}, wantNotes: 1},
		{name: "a failure asks again", kind: viewer.KindAccount, refuse: errors.New("boom"), wantNotes: 2, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client := &refusingClient{refuse: tc.refuse, recordingClient: recordingClient{data: map[string]string{
				"dashboardEnvironments": `{"environments":{"cursor":{"next":null},"items":[{"id":"e1","name":"Dev","project":{"id":"p1","name":"P"}}]}}`,
				"dashboardRuntimes":     `{"runtimes":{"cursor":{"next":null},"items":[]}}`,
				"dashboardApplications": `{"applications":{"cursor":{"next":null},"items":[]}}`,
				"dashboardAnnotations": `{"alphaAnnotations":{"cursor":{"next":null},"items":[` +
					`{"id":"a1","kind":"NOTE","surfaces":["environment.canvas_legend"],"template":"hi","entity":{"__typename":"Environment","id":"e1"}}]}}`,
			}}}
			who := &fakeViewer{kind: tc.kind}
			api := dashboard.NewAPIWithClient(client, dashboard.Services{Audit: &fakeAudit{}, Viewer: who}, "acme")
			read := 0
			for range 2 {
				snap, err := dashboard.Fetch(t.Context(), api, dashboard.Where{Focus: "e1"})
				if err != nil {
					t.Fatal(err)
				}
				read += len(snap.Annotations)
				if (snap.AnnotationsErr != nil) != tc.wantErr {
					t.Errorf("annotations err = %v, want err %v", snap.AnnotationsErr, tc.wantErr)
				}
			}
			if client.notes != tc.wantNotes || read != tc.wantRead || who.calls != 1 {
				t.Errorf("asked for annotations %d times and read %d, asked who signs in %d times; want %d, %d, once",
					client.notes, read, who.calls, tc.wantNotes, tc.wantRead)
			}
		})
	}
}

func TestSlowNote(t *testing.T) {
	api := withNotes()
	api.annotations["care"] = append(api.annotations["care"],
		note(dashboard.SurfaceCanvasLegend, "Environment", "care-dev", "{% for i in (1..100000000) %}x{% endfor %}"))
	start := time.Now()
	g := graphOf(t, api)
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("a slow note held the screen for %v", elapsed)
	}
	if notes := g.Env("care-dev").Notes; notes[len(notes)-1] != "(note takes too long to render)" {
		t.Errorf("notes = %q, want the slow one cut off", notes)
	}
	api.stash = append(api.stash, text(env("care-dev"), "counter", "2"))
	start = time.Now()
	g = graphOf(t, api)
	if elapsed := time.Since(start); elapsed > 100*time.Millisecond {
		t.Errorf("a note that was too slow should not render again with new values; took %v", elapsed)
	}
	if notes := g.Env("care-dev").Notes; notes[len(notes)-1] != "(note takes too long to render)" {
		t.Errorf("notes = %q", notes)
	}
}

func TestPartialStashRead(t *testing.T) {
	api := withStash()
	m := press(loaded(t, api, config(&opener{}), 200, 48), "/", "c", "a", "r", "e", "enter")
	api.failScope = "care-dev"
	out := view(refreshed(t, m))
	if strings.Contains(out, "stash deleted") {
		t.Errorf("a project that could not be read is not deleted:\n%s", out)
	}
	if !strings.Contains(out, "degraded") || !strings.Contains(out, "Load test until 5pm") {
		t.Errorf("a project that could not be read keeps its widgets:\n%s", out)
	}
}
