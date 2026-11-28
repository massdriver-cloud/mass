package dashboard_test

import (
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/massdriver-cloud/mass/internal/commands/dashboard"
)

func keymap(t *testing.T, yaml string) dashboard.Keymap {
	t.Helper()
	k, err := dashboard.ReadKeys(strings.NewReader(yaml))
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestLoadKeys(t *testing.T) {
	tests := []struct {
		name     string
		file     string
		missing  bool
		required bool
		wantErr  []string
	}{
		{name: "no default file", missing: true},
		{name: "no file named", missing: true, required: true, wantErr: []string{"no such file"}},
		{name: "empty file"},
		{name: "example", file: "keys:\n  approve: [y]\n  follow_logs: [f, L]\n  quit: [q, ctrl+c]\n"},
		{name: "digits, space, and alt", file: "keys:\n  constellation: [1]\n  pause: [space]\n  theme: [alt+v]\n"},
		{name: "punctuation", file: "keys:\n  help: [\"?\"]\n  find: [/]\n  slower: [\"[\"]\n"},
		{name: "unbound", file: "keys:\n  deploy: []\n"},
		{name: "unknown action", file: "keys:\n  aprove: [y]\n", wantErr: []string{`no action "aprove"`}},
		{name: "unknown key", file: "keys:\n  quit: [ctl+c]\n", wantErr: []string{"quit", `no key "ctl+c"`}},
		{name: "malformed", file: "keys:\n  approve: [y\n", wantErr: []string{"yaml"}},
		{name: "not a list", file: "keys:\n  approve: y\n", wantErr: []string{"yaml"}},
		{name: "unknown setting", file: "key:\n  approve: [y]\n", wantErr: []string{"field key not found"}},
		{name: "two actions in one context", file: "keys:\n  approve: [x]\n", wantErr: []string{"x is bound to both approve and reject in deployments"}},
		{name: "two actions on one screen", file: "keys:\n  logs_top: [g]\n", wantErr: []string{"g is bound to both", "logs_top in logs", "toggle_projects in map"}},
		{name: "typed text", file: "keys:\n  submit: [q]\n", wantErr: []string{"submit cannot be bound to q", "takes it as typed text"}},
		{name: "typed space", file: "keys:\n  submit: [space]\n", wantErr: []string{"submit cannot be bound to space"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fsys := fstest.MapFS{}
			if !tc.missing {
				fsys["dashboard.yaml"] = &fstest.MapFile{Data: []byte(tc.file)}
			}
			_, err := dashboard.LoadKeys(fsys, "dashboard.yaml", tc.required)
			if len(tc.wantErr) == 0 {
				if err != nil {
					t.Fatalf("err = %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("err = nil, want %q", tc.wantErr)
			}
			for _, want := range tc.wantErr {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("err = %q, want it to say %q", err, want)
				}
			}
		})
	}
}

func TestDefaultKeysPath(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{name: "xdg", env: map[string]string{"XDG_CONFIG_HOME": "/xdg", "HOME": "/home/ana"}, want: filepath.Join("/xdg", "massdriver", "dashboard.yaml")},
		{name: "home", env: map[string]string{"HOME": "/home/ana"}, want: filepath.Join("/home/ana", ".config", "massdriver", "dashboard.yaml")},
		{name: "windows", env: map[string]string{"USERPROFILE": `C:\Users\ana`}, want: filepath.Join(`C:\Users\ana`, ".config", "massdriver", "dashboard.yaml")},
		{name: "nowhere", env: map[string]string{}, want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := dashboard.DefaultKeysPath(func(k string) string { return tc.env[k] }); got != tc.want {
				t.Errorf("path = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRemappedKeys(t *testing.T) {
	remap := "keys:\n  toggle_blast: [B]\n  help: [H]\n  deployments: [D]\n  quit: [Q]\n"
	tests := []struct {
		name     string
		keys     []string
		wantTab  dashboard.Tab
		wantQuit bool
		wantView []string
		unwanted []string
	}{
		{name: "footer", wantView: []string{"H help", "Q quit", "1 2 3 4 D tabs"}, unwanted: []string{"? help", "q quit", "1-5"}},
		{name: "new key", keys: []string{"B"}, wantView: []string{"B blast ○", "a apps ●"}},
		{name: "old key", keys: []string{"b"}, unwanted: []string{"blast ○", "blast ●"}},
		{name: "legend", keys: []string{"H"}, wantView: []string{"WHAT MOVES", "B blast", "D deployments to approve"}, unwanted: []string{"b blast"}},
		{name: "old legend key", keys: []string{"?"}, unwanted: []string{"WHAT MOVES"}},
		{name: "new tab key", keys: []string{"D"}, wantTab: dashboard.TabDeployments},
		{name: "old tab key", keys: []string{"5"}, wantTab: dashboard.TabConstellation},
		{name: "tab help", keys: []string{"D", "H"}, wantTab: dashboard.TabDeployments, wantView: []string{"DEPLOYMENTS", "y approves a proposed deployment"}},
		{name: "new quit key", keys: []string{"Q"}, wantQuit: true},
		{name: "old quit key", keys: []string{"q"}},
		{name: "search types bound keys", keys: []string{"/", "B", "Q", "H"}, wantView: []string{"/ BQH"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config(&opener{})
			cfg.Keys = keymap(t, remap)
			m, cmd := pressCmd(loaded(t, fixture(), cfg, 200, 48), tc.keys...)
			quit := false
			if cmd != nil {
				_, quit = cmd().(tea.QuitMsg)
			}
			if quit != tc.wantQuit {
				t.Errorf("quit = %v, want %v", quit, tc.wantQuit)
			}
			if m.ActiveTab() != tc.wantTab {
				t.Errorf("tab = %d, want %d", m.ActiveTab(), tc.wantTab)
			}
			out := view(m)
			for _, want := range tc.wantView {
				if !strings.Contains(out, want) {
					t.Errorf("view is missing %q:\n%s", want, out)
				}
			}
			for _, bad := range tc.unwanted {
				if strings.Contains(out, bad) {
					t.Errorf("view has %q:\n%s", bad, out)
				}
			}
		})
	}
}

func TestRemappedTutorial(t *testing.T) {
	api, cfg := dashboard.Tutorial(dashboard.Config{Now: fixedNow, EventPoll: time.Millisecond})
	cfg.Keys = keymap(t, "keys:\n  forward: [N]\n  follow_logs: [L]\n  alarms: [A]\n")
	m := loaded(t, api, cfg, 200, 50)
	tests := []struct {
		name     string
		keys     []string
		wantView []string
		unwanted []string
	}{
		{name: "footer", wantView: []string{"1/", "N next"}, unwanted: []string{"→ next"}},
		{name: "old key", keys: []string{"right"}, wantView: []string{"The constellation"}},
		{name: "caption", keys: []string{"N", "N", "N"}, wantView: []string{"The Alarms tab (A)"}},
		{name: "caption key", keys: []string{"N", "N", "N", "N"}, wantView: []string{"L follows its logs"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out := view(press(m, tc.keys...))
			for _, want := range tc.wantView {
				if !strings.Contains(out, want) {
					t.Errorf("view is missing %q:\n%s", want, out)
				}
			}
			for _, bad := range tc.unwanted {
				if strings.Contains(out, bad) {
					t.Errorf("view has %q:\n%s", bad, out)
				}
			}
		})
	}
}
