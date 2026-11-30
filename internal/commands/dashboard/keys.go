package dashboard

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

type keyContext string

const (
	ctxTabs     keyContext = "tabs"
	ctxMap      keyContext = "map"
	ctxRuntimes keyContext = "runtimes"
	ctxDesk     keyContext = "deployments"
	ctxLogs     keyContext = "logs"
	ctxReplay   keyContext = "replay"
	ctxPicker   keyContext = "replay picker"
	ctxConfirm  keyContext = "approval"
	ctxReject   keyContext = "rejection reason"
	ctxSearch   keyContext = "search"
	ctxPeek     keyContext = "configuration"
	ctxWriteUp  keyContext = "write-up"
	ctxEditor   keyContext = "write-up editor"
	ctxDiscard  keyContext = "unsaved write-up"
	ctxTutorial keyContext = "tutorial"
)

// action is an alias rather than a named type so exhaustive does not ask
// every key switch to list all of them.
type action = string

const (
	actQuit           action = "quit"
	actForceQuit      action = "force_quit"
	actConstellation  action = "constellation"
	actRuntimes       action = "runtimes"
	actAlarms         action = "alarms"
	actUpgrades       action = "upgrades"
	actDeployments    action = "deployments"
	actUp             action = "up"
	actDown           action = "down"
	actLeft           action = "left"
	actRight          action = "right"
	actNext           action = "next"
	actPrev           action = "prev"
	actSelect         action = "select"
	actReload         action = "reload"
	actOpen           action = "open"
	actWriteUp        action = "write_up"
	actHelp           action = "help"
	actDismiss        action = "dismiss"
	actExport         action = "export"
	actReplay         action = "replay"
	actFollowLogs     action = "follow_logs"
	actToggleBlast    action = "toggle_blast"
	actToggleApps     action = "toggle_apps"
	actToggleCost     action = "toggle_cost"
	actToggleProjects action = "toggle_projects"
	actToggleStack    action = "toggle_stack"
	actTheme          action = "theme"
	actPalette        action = "palette"
	actFind           action = "find"
	actPickNext       action = "pick_next"
	actPickPrev       action = "pick_prev"
	actApprove        action = "approve"
	actDeploy         action = "deploy"
	actPause          action = "pause"
	actFaster         action = "faster"
	actSlower         action = "slower"
	actCancel         action = "cancel"
	actBumpNone       action = "bump_none"
	actBumpPatch      action = "bump_patch"
	actBumpMinor      action = "bump_minor"
	actBumpMajor      action = "bump_major"
	actConfig         action = "config"
	actReject         action = "reject"
	actConfirm        action = "confirm"
	actSubmit         action = "submit"
	actScrollUp       action = "scroll_up"
	actScrollDown     action = "scroll_down"
	actPageUp         action = "page_up"
	actPageDown       action = "page_down"
	actHalfPageUp     action = "half_page_up"
	actHalfPageDown   action = "half_page_down"
	actTop            action = "top"
	actLogsUp         action = "logs_up"
	actLogsDown       action = "logs_down"
	actLogsPageUp     action = "logs_page_up"
	actLogsPageDown   action = "logs_page_down"
	actLogsTop        action = "logs_top"
	actLogsBottom     action = "logs_bottom"
	actBottom         action = "bottom"
	actClose          action = "close"
	actEdit           action = "edit"
	actSave           action = "save"
	actPreview        action = "preview"
	actDiscard        action = "discard"
	actForward        action = "forward"
	actBackward       action = "backward"
)

type binding struct {
	ctx    keyContext
	action action
	keys   []string
}

// defaultBindings is every action the dashboard knows, in each context it
// works in. A file's binding for an action replaces its keys in all of them.
var defaultBindings = []binding{
	{ctxTabs, actQuit, []string{"q", "ctrl+c"}},
	{ctxTabs, actConstellation, []string{"1"}},
	{ctxTabs, actRuntimes, []string{"2"}},
	{ctxTabs, actAlarms, []string{"3"}},
	{ctxTabs, actUpgrades, []string{"4"}},
	{ctxTabs, actDeployments, []string{"5"}},
	{ctxTabs, actUp, []string{"up", "k"}},
	{ctxTabs, actDown, []string{"down", "j"}},
	{ctxTabs, actLeft, []string{"left", "h"}},
	{ctxTabs, actRight, []string{"right", "l"}},
	{ctxTabs, actNext, []string{"tab"}},
	{ctxTabs, actPrev, []string{"shift+tab"}},
	{ctxTabs, actSelect, []string{"enter"}},
	{ctxTabs, actReload, []string{"r"}},
	{ctxTabs, actOpen, []string{"o"}},
	{ctxTabs, actWriteUp, []string{"w"}},
	{ctxTabs, actHelp, []string{"?"}},
	{ctxTabs, actDismiss, []string{"esc"}},

	{ctxMap, actFind, []string{"/"}},
	{ctxMap, actFollowLogs, []string{"f"}},
	{ctxMap, actPickNext, []string{"n"}},
	{ctxMap, actPickPrev, []string{"N"}},
	{ctxMap, actApprove, []string{"y"}},
	{ctxMap, actDeploy, []string{"d"}},
	{ctxMap, actReplay, []string{"t"}},
	{ctxMap, actTheme, []string{"v"}},
	{ctxMap, actPalette, []string{"p"}},
	{ctxMap, actExport, []string{"e"}},
	{ctxMap, actToggleBlast, []string{"b"}},
	{ctxMap, actToggleApps, []string{"a"}},
	{ctxMap, actToggleCost, []string{"c"}},
	{ctxMap, actToggleProjects, []string{"g"}},
	{ctxMap, actToggleStack, []string{"s"}},

	{ctxReplay, actPause, []string{" "}},
	{ctxReplay, actSlower, []string{"["}},
	{ctxReplay, actFaster, []string{"]"}},

	{ctxPicker, actLeft, []string{"left", "h"}},
	{ctxPicker, actRight, []string{"right", "l"}},
	{ctxPicker, actSelect, []string{"enter", " "}},
	{ctxPicker, actCancel, []string{"esc", "t"}},
	{ctxPicker, actQuit, []string{"ctrl+c", "q"}},

	{ctxRuntimes, actBumpNone, []string{"0"}},
	{ctxRuntimes, actBumpPatch, []string{"p"}},
	{ctxRuntimes, actBumpMinor, []string{"m"}},
	{ctxRuntimes, actBumpMajor, []string{"M"}},

	{ctxDesk, actConfig, []string{"c"}},
	{ctxDesk, actFollowLogs, []string{"f"}},
	{ctxDesk, actApprove, []string{"y"}},
	{ctxDesk, actReject, []string{"x"}},

	{ctxLogs, actLogsPageUp, []string{"pgup", "ctrl+u"}},
	{ctxLogs, actLogsPageDown, []string{"pgdown", "ctrl+d"}},
	{ctxLogs, actLogsUp, []string{"shift+up"}},
	{ctxLogs, actLogsDown, []string{"shift+down"}},
	{ctxLogs, actLogsTop, []string{"home"}},
	{ctxLogs, actLogsBottom, []string{"end", "G"}},

	{ctxConfirm, actConfirm, []string{"y", "enter"}},
	{ctxConfirm, actConfig, []string{"c"}},

	{ctxReject, actSubmit, []string{"enter"}},
	{ctxReject, actCancel, []string{"esc", "ctrl+c"}},

	{ctxSearch, actSubmit, []string{"enter"}},
	{ctxSearch, actCancel, []string{"esc"}},

	{ctxPeek, actScrollUp, []string{"up", "k"}},
	{ctxPeek, actScrollDown, []string{"down", "j"}},
	{ctxPeek, actPageUp, []string{"pgup", "b"}},
	{ctxPeek, actPageDown, []string{"pgdown", " ", "f"}},
	{ctxPeek, actTop, []string{"home", "g"}},
	{ctxPeek, actBottom, []string{"end", "G"}},
	{ctxPeek, actClose, []string{"esc", "c", "q"}},
	{ctxPeek, actForceQuit, []string{"ctrl+c"}},

	{ctxWriteUp, actScrollUp, []string{"up", "k"}},
	{ctxWriteUp, actScrollDown, []string{"down", "j"}},
	{ctxWriteUp, actPageUp, []string{"pgup", "b"}},
	{ctxWriteUp, actPageDown, []string{"pgdown", " ", "f"}},
	{ctxWriteUp, actHalfPageUp, []string{"u", "ctrl+u"}},
	{ctxWriteUp, actHalfPageDown, []string{"d", "ctrl+d"}},
	{ctxWriteUp, actTop, []string{"g", "home"}},
	{ctxWriteUp, actBottom, []string{"G", "end"}},
	{ctxWriteUp, actEdit, []string{"e"}},
	{ctxWriteUp, actSave, []string{"ctrl+s"}},
	{ctxWriteUp, actClose, []string{"q", "esc"}},
	{ctxWriteUp, actForceQuit, []string{"ctrl+c"}},

	{ctxEditor, actSave, []string{"ctrl+s"}},
	{ctxEditor, actPreview, []string{"esc"}},
	{ctxEditor, actForceQuit, []string{"ctrl+c"}},

	{ctxDiscard, actDiscard, []string{"y"}},
	{ctxDiscard, actSave, []string{"ctrl+s"}},
	{ctxDiscard, actForceQuit, []string{"ctrl+c"}},

	{ctxTutorial, actForward, []string{"right", " ", "enter"}},
	{ctxTutorial, actBackward, []string{"left"}},
	{ctxTutorial, actQuit, []string{"q", "esc", "ctrl+c"}},
}

// screens are the contexts whose keys are live at the same moment, so a key
// may do only one thing across each.
var screens = [][]keyContext{
	{ctxLogs, ctxTabs, ctxMap, ctxReplay},
	{ctxLogs, ctxTabs, ctxDesk, ctxReplay},
	{ctxTabs, ctxRuntimes, ctxReplay},
	{ctxPicker}, {ctxConfirm}, {ctxReject}, {ctxSearch}, {ctxPeek},
	{ctxWriteUp}, {ctxEditor}, {ctxDiscard}, {ctxTutorial},
}

// typing are the contexts that take typed text, which no binding may claim.
var typing = []keyContext{ctxSearch, ctxReject, ctxEditor}

// Keymap binds the dashboard's actions to keys.
type Keymap struct {
	keys    map[keyContext]map[action][]string
	actions map[keyContext]map[string]action
}

// DefaultKeymap is the dashboard's built-in keys.
func DefaultKeymap() Keymap {
	k, err := newKeymap(nil)
	if err != nil {
		panic(err)
	}
	return k
}

// interrupt is never rebound, so no file can lock anyone in.
const interrupt = "ctrl+c"

func newKeymap(overrides map[action][]string) (Keymap, error) {
	k := Keymap{keys: map[keyContext]map[action][]string{}, actions: map[keyContext]map[string]action{}}
	for _, b := range defaultBindings {
		keys := b.keys
		if o, ok := overrides[b.action]; ok {
			keys = o
			if slices.Contains(b.keys, interrupt) && !slices.Contains(keys, interrupt) {
				keys = append(slices.Clone(keys), interrupt)
			}
		}
		if k.keys[b.ctx] == nil {
			k.keys[b.ctx], k.actions[b.ctx] = map[action][]string{}, map[string]action{}
		}
		k.keys[b.ctx][b.action] = keys
		for _, key := range keys {
			if prev, ok := k.actions[b.ctx][key]; ok && prev != b.action {
				return Keymap{}, fmt.Errorf("%s is bound to both %s and %s in %s", keyLabel(key), prev, b.action, b.ctx)
			}
			k.actions[b.ctx][key] = b.action
		}
	}
	return k, k.validate()
}

func (k Keymap) validate() error {
	for _, ctx := range typing {
		if err := k.each(ctx, func(a action, key string) error {
			if utf8.RuneCountInString(key) == 1 {
				return fmt.Errorf("%s cannot be bound to %s: %s takes it as typed text", a, keyLabel(key), ctx)
			}
			return nil
		}); err != nil {
			return err
		}
	}
	for _, screen := range screens {
		owner := map[string]keyContext{}
		for _, ctx := range screen {
			if err := k.each(ctx, func(a action, key string) error {
				if other, ok := owner[key]; ok && other != ctx {
					return fmt.Errorf("%s is bound to both %s in %s and %s in %s", keyLabel(key), k.actions[other][key], other, a, ctx)
				}
				owner[key] = ctx
				return nil
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (k Keymap) each(ctx keyContext, fn func(a action, key string) error) error {
	for _, b := range defaultBindings {
		if b.ctx != ctx {
			continue
		}
		for _, key := range k.keys[ctx][b.action] {
			if err := fn(b.action, key); err != nil {
				return err
			}
		}
	}
	return nil
}

func (k Keymap) action(ctx keyContext, key string) action {
	return k.actions[ctx][key]
}

func (k Keymap) bound(ctx keyContext, a action) []string {
	return k.keys[ctx][a]
}

// label is how the footer and help name an action's first key; empty when
// nothing is bound to it.
func (k Keymap) label(ctx keyContext, a action) string {
	if keys := k.keys[ctx][a]; len(keys) > 0 {
		return keyLabel(keys[0])
	}
	return ""
}

// labels names the first key of each action, run together when every one is
// an arrow, as ←↑↓→ is.
func (k Keymap) labels(ctx keyContext, actions ...action) string {
	parts := make([]string, 0, len(actions))
	glyphs := true
	for _, a := range actions {
		l := k.label(ctx, a)
		if l == "" {
			continue
		}
		glyphs = glyphs && slices.Contains(arrows, l)
		parts = append(parts, l)
	}
	if glyphs {
		return strings.Join(parts, "")
	}
	return strings.Join(parts, " ")
}

func (k Keymap) all(ctx keyContext, a action, sep string) string {
	keys := k.keys[ctx][a]
	labels := make([]string, 0, len(keys))
	for _, key := range keys {
		labels = append(labels, keyLabel(key))
	}
	return strings.Join(labels, sep)
}

var arrows = []string{"←", "↑", "↓", "→"}

var tabActions = []action{actConstellation, actRuntimes, actAlarms, actUpgrades, actDeployments}

// tabsLabel names the tab keys as 1-5 while they run in order.
func (k Keymap) tabsLabel() string {
	labels := make([]string, 0, len(tabActions))
	for _, a := range tabActions {
		labels = append(labels, k.label(ctxTabs, a))
	}
	if strings.Join(labels, "") == "12345" {
		return "1-5"
	}
	return strings.Join(slices.DeleteFunc(labels, func(l string) bool { return l == "" }), " ")
}

func (k Keymap) tab(a action) (Tab, bool) {
	i := slices.Index(tabActions, a)
	return Tab(i), i >= 0
}

var keyGlyphs = map[string]string{"up": "↑", "down": "↓", "left": "←", "right": "→", " ": "space", "pgdown": "pgdn"}

func keyLabel(key string) string {
	if g, ok := keyGlyphs[key]; ok {
		return g
	}
	return key
}

var placeholder = regexp.MustCompile(`\{([a-z -]+)\.([a-z_]+)\}`)

// expand fills {context.action} in text with the action's key.
func (k Keymap) expand(text string) string {
	return placeholder.ReplaceAllStringFunc(text, func(s string) string {
		m := placeholder.FindStringSubmatch(s)
		return k.label(keyContext(m[1]), m[2])
	})
}

var keyNames = func() map[string]bool {
	names := map[string]bool{}
	for _, n := range []string{
		"esc", "enter", "tab", "shift+tab", "backspace", "delete", "insert",
		"up", "down", "left", "right", "shift+up", "shift+down", "shift+left", "shift+right",
		"ctrl+up", "ctrl+down", "ctrl+left", "ctrl+right", "ctrl+shift+up", "ctrl+shift+down", "ctrl+shift+left", "ctrl+shift+right",
		"home", "end", "shift+home", "shift+end", "ctrl+home", "ctrl+end", "ctrl+shift+home", "ctrl+shift+end",
		"pgup", "pgdown", "ctrl+pgup", "ctrl+pgdown",
		"ctrl+@", "ctrl+\\", "ctrl+]", "ctrl+^", "ctrl+_",
	} {
		names[n] = true
	}
	// ctrl+i, ctrl+m, and ctrl+[ arrive as tab, enter, and esc.
	for c := 'a'; c <= 'z'; c++ {
		if c != 'i' && c != 'm' {
			names["ctrl+"+string(c)] = true
		}
	}
	for i := 1; i <= 20; i++ {
		names[fmt.Sprintf("f%d", i)] = true
	}
	return names
}()

func normalizeKey(key string) (string, bool) {
	alt := strings.HasPrefix(key, "alt+") && len(key) > len("alt+")
	base := key
	if alt {
		base = strings.TrimPrefix(key, "alt+")
	}
	switch {
	case base == "space":
		base = " "
	case utf8.RuneCountInString(base) == 1, keyNames[base]:
	default:
		return "", false
	}
	if alt {
		return "alt+" + base, true
	}
	return base, true
}

func readKeyList(name action, node yaml.Node) ([]string, error) {
	var raw []string
	switch {
	case node.Kind == yaml.ScalarNode && node.Tag == "!!null":
	case node.Kind == yaml.ScalarNode:
		raw = []string{node.Value}
	default:
		if err := node.Decode(&raw); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	defaults := map[string]bool{}
	for _, b := range defaultBindings {
		if b.action == name {
			for _, key := range b.keys {
				defaults[key] = true
			}
		}
	}
	keys := []string{}
	for _, key := range raw {
		norm, ok := normalizeKey(key)
		if !ok {
			return nil, fmt.Errorf("%s: no key %q", name, key)
		}
		if norm == interrupt {
			if !defaults[interrupt] {
				return nil, fmt.Errorf("%s: %s always quits and cannot be bound to anything else", name, interrupt)
			}
			// newKeymap puts it back only where it is a default, so listing it
			// cannot spread it to another screen.
			continue
		}
		if !slices.Contains(keys, norm) {
			keys = append(keys, norm)
		}
	}
	return keys, nil
}

// DefaultKeysPath is where the dashboard looks for key bindings when
// --keys is not given; empty when there is no home to look in.
func DefaultKeysPath(getenv func(string) string) string {
	if dir := getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "massdriver", "dashboard.yaml")
	}
	for _, home := range []string{getenv("HOME"), getenv("USERPROFILE")} {
		if home != "" {
			return filepath.Join(home, ".config", "massdriver", "dashboard.yaml")
		}
	}
	return ""
}

// LoadKeys reads key bindings from the file open opens at path. A missing
// file is the built-in keys unless required.
func LoadKeys(open func(path string) (io.ReadCloser, error), path string, required bool) (Keymap, error) {
	f, err := open(path)
	if errors.Is(err, fs.ErrNotExist) {
		if required {
			return Keymap{}, errors.New("no such file")
		}
		return DefaultKeymap(), nil
	}
	if err != nil {
		return Keymap{}, err
	}
	defer f.Close()
	return ReadKeys(f)
}

// ReadKeys reads key bindings from YAML: under keys, each action names the
// keys that do it.
func ReadKeys(r io.Reader) (Keymap, error) {
	var file struct {
		Keys map[string]yaml.Node `yaml:"keys"`
	}
	dec := yaml.NewDecoder(r)
	dec.KnownFields(true)
	if err := dec.Decode(&file); err != nil && !errors.Is(err, io.EOF) {
		return Keymap{}, err
	}
	known := map[action]bool{}
	for _, b := range defaultBindings {
		known[b.action] = true
	}
	overrides := map[action][]string{}
	for _, name := range slices.Sorted(maps.Keys(file.Keys)) {
		if !known[name] {
			return Keymap{}, fmt.Errorf("no action %q", name)
		}
		keys, err := readKeyList(name, file.Keys[name])
		if err != nil {
			return Keymap{}, err
		}
		overrides[name] = keys
	}
	return newKeymap(overrides)
}
