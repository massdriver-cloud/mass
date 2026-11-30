package dashboard

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// Tab is one page of the dashboard.
type Tab int

const (
	// TabConstellation shows environments linked by the resources they share.
	TabConstellation Tab = iota
	// TabRuntimes shows how far applications are behind their runtimes.
	TabRuntimes
	// TabAlarms lists every firing alarm.
	TabAlarms
	// TabUpgrades lists every instance with a newer bundle version available.
	TabUpgrades
	// TabDeployments lists deployments awaiting approval, in flight, and
	// recently finished.
	TabDeployments
)

var tabNames = []string{"Constellation", "Runtimes", "Alarms", "Upgrades", "Deployments"}

const (
	frameInterval = 80 * time.Millisecond
	// motionInterval is how often the map redraws while it moves, so motion
	// is smooth though the rest of the animation runs at frameInterval.
	motionInterval = 16 * time.Millisecond
	introFrames    = 22
	eventBacklog   = time.Hour
	eventsKept     = 40
	toastFrames    = 50
	// eventOverlap re-reads the tail of the last poll. An event is stamped
	// before the transaction that writes it commits, so it can land behind
	// events already read.
	eventOverlap = 30 * time.Second
)

// Links builds web app URLs for what the dashboard shows.
type Links interface {
	Environment(id string) string
	Instance(id string) string
	Runtime(id string) string
}

// Config configures a [Model].
type Config struct {
	// Context cancels reads still in flight when the dashboard closes.
	Context context.Context //nolint:containedctx // the model outlives any one call
	Org     string
	// Refresh is how often to re-read the status of what is in view; zero
	// reads it only when an event says it changed.
	Refresh time.Duration
	// EventPoll is how often to read new audit log events; zero never does.
	EventPoll time.Duration
	// StashPoll is how often to read the stash when it cannot be streamed;
	// zero reads it only with each refresh.
	StashPoll time.Duration
	// LogPoll is how often to read a followed deployment's logs when they
	// cannot be streamed, and to check whether a streamed one has ended.
	LogPoll time.Duration
	Now     func() time.Time
	Links   Links
	// Open opens a URL in the browser.
	Open func(url string) error
	// Focus is the environment to center on; empty is the most recently
	// deployed one.
	Focus string
	// Depth is how many hops from the focus to read.
	Depth int
	// Theme is how the map is drawn.
	Theme string
	// Render is how the map's dots are drawn.
	Render string
	// Flashes is what rises where something happened: emoji, words, or off.
	Flashes string
	// Watch takes the view to each alarm that starts firing.
	Watch bool
	// Notify tells someone away from the dashboard that an alarm started firing.
	Notify func(title, body string)
	// ReadOnly turns off approving, rejecting, and deploying.
	ReadOnly bool
	// WriteFile saves incident write-ups, recordings, and map exports.
	WriteFile func(name string, data []byte) error
	// Replay starts a replay this far back as soon as the dashboard opens.
	Replay time.Duration
	// Tutorial walks through what the map shows, one caption at a time.
	Tutorial bool
	// Keys binds actions to keys; the zero value is [DefaultKeymap].
	Keys Keymap
}

type (
	snapshotMsg struct {
		snap *Snapshot
		err  error
		at   time.Time
		// seq is the read's place in line; only the latest read is applied.
		seq int
	}
	eventsMsg struct {
		log     Log
		err     error
		initial bool
	}
	openedMsg struct {
		url string
		err error
	}
	stashMsg struct {
		read    StashRead
		initial bool
		// at is when the read started.
		at time.Time
	}
	frameMsg     time.Time
	motionMsg    time.Time
	refreshMsg   struct{ seq int }
	eventPollMsg struct{}
	stashPollMsg struct{}
	refocusMsg   struct {
		id  string
		seq int
	}
	directoryMsg struct {
		places []Place
		err    error
		query  string
		// selected is the selection when the search ended, so a late answer
		// does not undo a selection made since.
		selected string
	}
)

const (
	// refocusDelay is how long a selection rests before the view moves its
	// focus there, so stepping across the map does not read every stop.
	refocusDelay = 700 * time.Millisecond
	moveFrames   = 14
)

// Model is the dashboard's bubbletea model.
type Model struct {
	api      API
	cfg      Config
	snap     *Snapshot
	graph    *Graph
	err      error
	loading  bool
	fetched  time.Time
	width    int
	height   int
	tab      Tab
	frame    int
	selected string
	blastOn  bool
	showApps bool
	grouped  bool
	stacked  bool
	showCost bool
	help     bool

	searching  bool
	searchFrom string
	filter     string

	runtimeIdx int
	bump       Bump
	alarmIdx   int
	upgradeIdx int

	replay      replay
	focus       string
	shownFocus  string
	refocusSeq  int
	directory   []Place
	fetchSeq    int
	cancelFetch context.CancelFunc
	// refreshSeq keeps one refresh timer running: a read the focus started
	// sets its own, and the one before it stops.
	refreshSeq int

	pan     motion
	unfold  motion
	clock   time.Time
	moving  bool
	settled map[string]Point
	shape   string

	stash         Stash
	stashOn       bool
	feed          feed
	watch         watchState
	incidents     []incidentRecord
	replayRequest int
	// pendingStatus is a status read an event asked for during another read.
	pendingStatus bool
	events        []Event
	seen          map[string]time.Time
	since         time.Time
	flashes       map[string]Flash
	toast         string
	toastAt       int
	picked        string
	confirm       *pendingAction
	peek          *peekView
	desk          deskState
	pos           map[string]Point
	layoutKey     layoutKey
	logs          logView
	post          *postmortem
	drafts        map[string]string
	tutorial      tutorialState
}

// NewModel returns a dashboard that reads from api.
func NewModel(api API, cfg Config) Model {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Theme == "" {
		cfg.Theme = DefaultTheme
	}
	if cfg.LogPoll == 0 {
		cfg.LogPoll = defaultLogPoll
	}
	if cfg.Keys.keys == nil {
		cfg.Keys = DefaultKeymap()
	}
	m := Model{
		api: api, cfg: cfg, loading: true, blastOn: true, showApps: true, focus: cfg.Focus,
		seen: map[string]time.Time{}, flashes: map[string]Flash{}, since: cfg.Now().Add(-eventBacklog),
	}
	if cfg.Tutorial {
		m.tutorial = tutorialState{on: true, shown: -1}
	}
	if cfg.Replay > 0 {
		m.replay, m.replayRequest = replay{window: cfg.Replay, loading: true, speed: 1}, 1
	}
	return m
}

// Init starts the first reads and the animation clock.
func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{m.read(m.ctx(), func() {}), frame()}
	if m.cfg.EventPoll > 0 {
		cmds = append(cmds, m.fetchEvents(true))
	}
	if m.replay.loading {
		cmds = append(cmds, m.readHistory())
	}
	return tea.Batch(cmds...)
}

func frame() tea.Cmd {
	return tea.Tick(frameInterval, func(t time.Time) tea.Msg { return frameMsg(t) })
}

// fetch reads the organization around the focus, cancelling a read still in
// flight, whose answer would be thrown away.
func (m Model) fetch() (Model, tea.Cmd) {
	m.pendingStatus = false
	m, ctx, cancel := m.startRead()
	return m, m.read(ctx, cancel)
}

func (m Model) read(ctx context.Context, done func()) tea.Cmd {
	api, now, where, seq := m.api, m.cfg.Now, Where{Focus: m.focus, Depth: m.cfg.Depth}, m.fetchSeq
	return func() tea.Msg {
		defer done()
		snap, err := Fetch(ctx, api, where)
		return snapshotMsg{snap: snap, err: err, at: now(), seq: seq}
	}
}

func (m Model) fetchEvents(initial bool) tea.Cmd {
	api, ctx, since := m.api, m.ctx(), m.since.Add(-eventOverlap)
	return func() tea.Msg {
		log, err := api.Events(ctx, since)
		return eventsMsg{log: log, err: err, initial: initial}
	}
}

func (m Model) ctx() context.Context {
	if m.cfg.Context == nil {
		return context.Background()
	}
	return m.cfg.Context
}

func after(d time.Duration, msg tea.Msg) tea.Cmd {
	if d <= 0 {
		return nil
	}
	return tea.Tick(d, func(time.Time) tea.Msg { return msg })
}

// Update handles one message.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.update(msg)
	if next.graph != nil {
		next = next.withLayout(next.canvasSize())
	}
	if next.selected != m.selected {
		next.picked = ""
	}
	if next.logs.open && !next.logsInView() {
		next = next.closeLogs()
	}
	if next.post != nil {
		next = next.fitPostmortem()
	}
	if !next.moving && next.animating() {
		next.moving = true
		cmd = tea.Batch(cmd, motionTick())
	}
	// Only a key moves the focus: a search still being typed, or a selection
	// --watch makes, does not.
	_, key := msg.(tea.KeyMsg)
	if key && !next.searching && next.graph != nil && next.selected != m.selected && next.selected != next.focus {
		next.refocusSeq++
		cmd = tea.Batch(cmd, after(refocusDelay, refocusMsg{id: next.selected, seq: next.refocusSeq}))
	}
	return next, cmd
}

// refocus moves the focus to the selected environment, once the selection
// has rested there, and reads what is within reach of it.
func (m Model) refocus(msg refocusMsg) (Model, tea.Cmd) {
	env := m.graph.Env(msg.id)
	if m.tutorial.on || msg.seq != m.refocusSeq || m.selected != msg.id || msg.id == m.focus || env == nil || env.Restricted {
		return m, nil
	}
	m.focus = msg.id
	return m.fetch()
}

// searchDirectory finds an environment that is not in view by name, and
// moves the focus there.
func (m Model) searchDirectory(query string) (Model, tea.Cmd) {
	if m.directory != nil {
		return m.applyDirectory(directoryMsg{places: m.directory, query: query, selected: m.selected})
	}
	api, ctx, selected := m.api, m.ctx(), m.selected
	return m, func() tea.Msg {
		places, err := drain(ctx, api.Directory)
		return directoryMsg{places: places, err: err, query: query, selected: selected}
	}
}

func (m Model) applyDirectory(msg directoryMsg) (Model, tea.Cmd) {
	if msg.err != nil {
		m.toast, m.toastAt = "could not search: "+clean(msg.err.Error()), m.frame
		return m.searchFailed(msg), nil
	}
	m.directory = msg.places
	p, ok := FindPlace(m.directory, msg.query)
	if !ok {
		m.toast, m.toastAt = "no environment matches "+clean(msg.query), m.frame
		return m.searchFailed(msg), nil
	}
	if p.ID == m.focus {
		if !m.movedOn(msg) {
			m.selected = m.focus
		}
		return m, nil
	}
	// A match moves the focus even if the selection moved meanwhile: enter on
	// the search asked to go there.
	m.focus = p.ID
	return m.fetch()
}

// motion is an animation that runs for a number of frames. Once motion ticks
// arrive it keeps time with them too, so it moves between frames.
type motion struct {
	on    bool
	frame int
	at    time.Time
	// from is where each node was when a move started.
	from map[string]Point
}

func motionTick() tea.Cmd {
	return tea.Tick(motionInterval, func(t time.Time) tea.Msg { return motionMsg(t) })
}

// progress runs from 0 to 1 over frames frames.
func (m Model) progress(mo motion, frames int) float64 {
	if !mo.on {
		return 1
	}
	t := float64(m.frame-mo.frame) / float64(frames)
	if !mo.at.IsZero() {
		t = max(t, float64(m.clock.Sub(mo.at))/float64(time.Duration(frames)*frameInterval))
	}
	return min(t, 1)
}

func (m Model) animating() bool {
	return m.progress(m.pan, moveFrames) < 1 || m.progress(m.unfold, introFrames) < 1
}

func (m Model) tickMotion(now time.Time) (Model, tea.Cmd) {
	m.clock = now
	for _, mo := range []*motion{&m.pan, &m.unfold} {
		if mo.on && mo.at.IsZero() {
			mo.at, mo.frame = now, m.frame
		}
	}
	if !m.animating() {
		m.moving = false
		return m, nil
	}
	return m, motionTick()
}

// animatedPos eases each node from where it was when the layout last
// changed to where it is now. A node new to the view grows out of the focus.
func (m Model) animatedPos() map[string]Point {
	t := m.progress(m.pan, moveFrames)
	if t >= 1 {
		return m.pos
	}
	t = 1 - (1-t)*(1-t)*(1-t)
	origin, ok := m.pan.from[m.focus]
	if !ok {
		origin = m.pos[m.focus]
	}
	out := make(map[string]Point, len(m.pos))
	for id, to := range m.pos {
		from, ok := m.pan.from[id]
		if !ok {
			from = origin
		}
		out[id] = Point{X: from.X + (to.X-from.X)*t, Y: from.Y + (to.Y-from.Y)*t}
	}
	return out
}

func (m Model) update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case frameMsg:
		m.clock = time.Time(msg)
		return m.tick(), frame()
	case motionMsg:
		return m.tickMotion(time.Time(msg))
	case refreshMsg:
		if msg.seq != m.refreshSeq {
			return m, nil
		}
		return m.refreshStatus()
	case eventPollMsg:
		return m, m.fetchEvents(false)
	case stashPollMsg, stashMsg, subscribedMsg, stashEventsMsg, stashClosedMsg, resubscribeMsg:
		return m.updateFeed(msg)
	case logsMsg:
		return m.updateLogs(msg)
	case deskMsg, peekMsg:
		return m.updateDesk(msg)
	case refocusMsg:
		return m.refocus(msg)
	case directoryMsg:
		return m.applyDirectory(msg)
	case snapshotMsg:
		return m.applyRead(msg)
	case eventsMsg:
		return m.applyEvents(msg)
	case historyMsg:
		return m.applyHistory(msg), nil
	case actionMsg:
		return m.applyAction(msg)
	case writtenMsg:
		return m.applyWritten(msg), nil
	case exportedMsg:
		return m.applyExported(msg), nil
	case openedMsg:
		m.toast, m.toastAt = "↗ opened "+msg.url, m.frame
		if msg.err != nil {
			m.toast = "↗ could not open a browser: " + msg.url
		}
	case tea.KeyMsg:
		return m.handleKey(msg)
	default:
		// The write-up editor's own commands answer with messages of their
		// own, such as a ctrl+v paste.
		return m.passToEditor(msg)
	}
	return m, nil
}

func (m Model) updateFeed(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case stashPollMsg:
		return m.pollStash()
	case stashMsg:
		return m.applyStash(msg)
	case subscribedMsg:
		return m.applySubscribed(msg)
	case stashEventsMsg:
		return m.applyStashEvents(msg)
	case stashClosedMsg:
		return m.applyStashClosed(msg)
	case resubscribeMsg:
		return m.applyResubscribe(msg)
	}
	return m, nil
}

func (m Model) tick() Model {
	m.frame++
	if len(m.flashes) > 0 {
		flashes := make(map[string]Flash, len(m.flashes))
		for id, f := range m.flashes {
			if f.Age+1 < FlashFrames {
				f.Age++
				flashes[id] = f
			}
		}
		m.flashes = flashes
	}
	return m.advanceReplay().settleWatch().tickTutorial()
}

func (m Model) reload() (Model, tea.Cmd) {
	if m.loading {
		return m, nil
	}
	return m.fetch()
}

func (m Model) applySnapshot(msg snapshotMsg) (Model, tea.Cmd) {
	if msg.seq != m.fetchSeq {
		return m, nil
	}
	if msg.err != nil && m.graph != nil {
		m.focus = m.shownFocus
	}
	m.loading = false
	m.err = msg.err
	var alert tea.Cmd
	if msg.err == nil {
		before := m.graph
		m.snap, m.graph, m.fetched = msg.snap, BuildGraph(msg.snap), msg.at
		m.shape = m.graph.Shape()
		m.focus = msg.snap.Focus
		if m.shownFocus != m.focus {
			m.shownFocus, m.selected = m.focus, m.focus
		}
		if !m.unfold.on {
			m.unfold = motion{on: true, frame: m.frame}
		}
		if m.graph.Env(m.selected) == nil {
			m.selected = m.firstSelection()
		}
		m.runtimeIdx = min(m.runtimeIdx, max(len(m.snap.Runtimes)-1, 0))
		m.alarmIdx = min(m.alarmIdx, max(len(m.graph.Firing)-1, 0))
		m.upgradeIdx = min(m.upgradeIdx, max(len(m.upgrades())-1, 0))
		m, alert = m.watchAlarms(before)
		m.graph.ApplyStash(m.stash, m.snap.Annotations, m.cfg.Now())
		var read, subs tea.Cmd
		m, read = m.fetchStash(!m.stashOn)
		m, subs = m.syncSubscriptions()
		alert = tea.Batch(alert, read, subs)
		if !m.stashOn {
			alert = tea.Batch(alert, after(m.cfg.StashPoll, stashPollMsg{}))
			m.stashOn = true
		}
	}
	// The desk reads on its own, so a failed read of the map does not keep
	// r from retrying it.
	m, desk := m.refreshDesk()
	m.refreshSeq++
	return m, tea.Batch(after(m.cfg.Refresh, refreshMsg{seq: m.refreshSeq}), alert, desk)
}

func (m Model) freshEvents(events []Event) (Model, []Event) {
	fresh := make([]Event, 0, len(events))
	for _, ev := range events {
		if ev.At.After(m.since) {
			m.since = ev.At
		}
		// The stash feed already carries each stash change, with its value.
		if strings.HasPrefix(ev.Type, "stash") {
			continue
		}
		if _, ok := m.seen[ev.ID]; !ok {
			m.seen[ev.ID] = ev.At
			fresh = append(fresh, ev)
		}
	}
	for id, at := range m.seen {
		if at.Before(m.since.Add(-eventOverlap)) {
			delete(m.seen, id)
		}
	}
	return m, fresh
}

func (m Model) applyEvents(msg eventsMsg) (Model, tea.Cmd) {
	poll := after(m.cfg.EventPoll, eventPollMsg{})
	if msg.err != nil {
		return m, poll
	}
	// Each poll re-reads a window the last one already covered, so a read cut
	// short within that window missed nothing new.
	if msg.log.Truncated && !msg.initial && len(msg.log.Events) > 0 && msg.log.Events[0].At.After(m.since) {
		m.toast, m.toastAt = fmt.Sprintf("more than %d events since the last check; showing the newest", len(msg.log.Events)), m.frame
	}
	var fresh []Event
	m, fresh = m.freshEvents(msg.log.Events)
	slices.SortStableFunc(fresh, func(a, b Event) int { return b.At.Compare(a.At) })
	// The ticker carries deployments and alarms; the stash feed adds stats,
	// and the rest of the log is configuration.
	shown := slices.DeleteFunc(slices.Clone(fresh), func(ev Event) bool { return !changesTheMap(ev.Type) })
	m.events = append(shown, m.events...)
	m.events = m.events[:min(len(m.events), eventsKept)]
	m = m.recordEvents(shown)
	if msg.initial || m.replay.on {
		return m, poll
	}
	flashes := make(map[string]Flash, len(m.flashes)+len(shown))
	for id, f := range m.flashes {
		flashes[id] = f
	}
	for _, ev := range shown {
		if ev.EnvID != "" {
			flashes[ev.EnvID] = Flash{Label: EventLabel(ev), Emoji: EventEmoji(ev.Type)}
		}
	}
	m.flashes = flashes
	return m.readAfter(fresh, poll)
}

// changesTheView reports whether an event changes the status of something
// the map draws: a deployment or an alarm. The stash has its own feed.
func (m Model) changesTheView(ev Event) bool {
	return changesTheMap(ev.Type) && m.graph != nil && m.graph.Env(ev.EnvID) != nil
}

func changesTheMap(eventType string) bool {
	for _, prefix := range []string{"deployment.", "alarm"} {
		if strings.HasPrefix(eventType, prefix) {
			return true
		}
	}
	return false
}

func (m Model) firstSelection() string {
	if len(m.graph.Firing) > 0 {
		return m.graph.Firing[0].EnvID
	}
	if len(m.graph.Envs) > 0 {
		return m.graph.Envs[0].ID
	}
	return ""
}

func (m Model) handleKey(msg tea.KeyMsg) (Model, tea.Cmd) {
	if m.post != nil {
		return m.handlePostmortemKey(msg)
	}
	if m.tutorial.on {
		return m.handleTutorialKey(msg)
	}
	if m.peek != nil {
		return m.handlePeekKey(msg)
	}
	if m.confirm != nil {
		return m.handleConfirmKey(msg)
	}
	if len(m.watch.open) > 0 && m.cfg.Keys.action(ctxTabs, msg.String()) == actDismiss && !m.watch.acked && !m.searching && !m.replay.picking {
		m.watch.acked = true
		return m, nil
	}
	tab, selected := m.tab, m.selected
	next, cmd := m.handleViewKey(msg)
	if next.watch.back != nil && (next.tab != tab || next.selected != selected) {
		next.watch.touched = true
	}
	return next, cmd
}

// handleOverlayKey gives the logs being followed, then the Deployments tab,
// first claim on a key.
func (m Model) handleOverlayKey(key string) (Model, tea.Cmd, bool) {
	if m.logs.open && m.logsInView() {
		if next, ok := m.scrollLogs(key); ok {
			return next, nil, true
		}
	}
	if m.tab == TabDeployments && m.graph != nil {
		return m.handleDeskKey(key)
	}
	return m, nil, false
}

func (m Model) handleViewKey(msg tea.KeyMsg) (Model, tea.Cmd) {
	if m.searching {
		return m.handleSearchKey(msg)
	}
	key := msg.String()
	if m.replay.picking {
		return m.handlePickKey(key)
	}
	if next, cmd, ok := m.handleOverlayKey(key); ok {
		return next, cmd
	}
	act := m.cfg.Keys.action(ctxTabs, key)
	if tab, ok := m.cfg.Keys.tab(act); ok {
		return m.switchTab(tab)
	}
	switch act {
	case actQuit:
		return m.closeLogs(), tea.Quit
	case actSelect:
		if m.tab == TabConstellation && m.graph != nil && m.selected != m.focus {
			return m.refocus(refocusMsg{id: m.selected, seq: m.refocusSeq})
		}
		m = m.move(act)
	case actRight, actLeft, actUp, actDown, actNext, actPrev:
		m = m.move(act)
	case actReload:
		m.directory = nil
		return m.reload()
	case actOpen:
		return m, m.openSelection()
	case actWriteUp:
		return m.writeIncident()
	case actHelp:
		m.help = !m.help
	case actDismiss:
		if m.logs.open {
			return m.closeLogs(), nil
		}
		m.filter, m.help, m.picked = "", false, ""
	default:
		if a := m.cfg.Keys.action(ctxReplay, key); a != "" {
			if m.replay.on {
				m = m.handleReplayKey(a)
			}
			return m, nil
		}
		return m.handleTabKey(key)
	}
	return m, nil
}

func (m Model) handleTabKey(key string) (Model, tea.Cmd) {
	switch m.tab {
	case TabConstellation:
		return m.handleConstellationKey(key)
	case TabRuntimes:
		bumps := map[action]Bump{actBumpNone: BumpNone, actBumpPatch: BumpPatch, actBumpMinor: BumpMinor, actBumpMajor: BumpMajor}
		if b, ok := bumps[m.cfg.Keys.action(ctxRuntimes, key)]; ok {
			m.bump = b
		}
	case TabAlarms, TabUpgrades, TabDeployments:
	}
	return m, nil
}

func (m Model) handleConstellationKey(key string) (Model, tea.Cmd) {
	switch act := m.cfg.Keys.action(ctxMap, key); act {
	case actExport:
		return m, m.exportMap()
	case actReplay:
		m = m.toggleReplay()
	case actFollowLogs:
		if m.graph != nil {
			return m.toggleLogs()
		}
	case actToggleBlast, actToggleApps, actToggleCost, actToggleProjects, actToggleStack:
		return m.toggleView(act), nil
	case actTheme:
		m.cfg.Theme = NextTheme(m.cfg.Theme)
	case actPalette:
		_ = UsePalette(NextPalette(paletteName))
	case actFind:
		m.searching, m.filter, m.searchFrom = true, "", m.selected
	case actPickNext, actPickPrev:
		m = m.pickInstance(act)
	case actApprove:
		m = m.ask(actionApprove)
	case actDeploy:
		m = m.ask(actionDeploy)
	}
	return m, nil
}

func (m Model) searchFailed(msg directoryMsg) Model {
	if m.movedOn(msg) {
		return m
	}
	return m.cancelSearch()
}

func (m Model) movedOn(msg directoryMsg) bool {
	return m.searching || m.selected != msg.selected
}

// cancelSearch puts the selection back where it was before the search,
// unless --watch has since moved it to an incident.
func (m Model) cancelSearch() Model {
	m.searching, m.filter = false, ""
	if len(m.watch.open) == 0 {
		m.selected = m.searchFrom
	}
	return m
}

func (m Model) handleSearchKey(msg tea.KeyMsg) (Model, tea.Cmd) {
	if msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace {
		m.filter += string(msg.Runes)
		return m.selectFirstMatch(), nil
	}
	switch m.cfg.Keys.action(ctxSearch, msg.String()) {
	case actSubmit:
		if strings.TrimSpace(m.filter) == "" {
			return m.cancelSearch(), nil
		}
		m.searching = false
		query := m.filter
		next := m.selectFirstMatch()
		next.refocusSeq++
		if next.graph != nil && !(Scene{Filter: query}).Matches(next.graph.Env(next.selected)) {
			next.filter = ""
			return next.searchDirectory(query)
		}
		return next.refocus(refocusMsg{id: next.selected, seq: next.refocusSeq})
	case actCancel:
		return m.cancelSearch(), nil
	default:
		if r := []rune(m.filter); msg.Type == tea.KeyBackspace && len(r) > 0 {
			m.filter = string(r[:len(r)-1])
		}
	}
	return m, nil
}

func (m Model) selectFirstMatch() Model {
	if m.graph == nil {
		return m
	}
	s := Scene{Filter: m.filter}
	for _, env := range m.orderedEnvs() {
		if s.Matches(env) {
			m.selected = env.ID
			break
		}
	}
	return m
}

func (m Model) move(key action) Model {
	if m.graph == nil {
		return m
	}
	switch m.tab {
	case TabConstellation:
		return m.moveSelection(key)
	case TabRuntimes:
		m.runtimeIdx = step(m.runtimeIdx, len(m.snap.Runtimes), key)
	case TabAlarms:
		if key == actSelect && len(m.graph.Firing) > 0 {
			return m.showOnMap(m.graph.Firing[m.alarmIdx].EnvID)
		}
		m.alarmIdx = step(m.alarmIdx, len(m.graph.Firing), key)
	case TabUpgrades:
		ups := m.upgrades()
		if key == actSelect && len(ups) > 0 {
			return m.showOnMap(ups[m.upgradeIdx].EnvID)
		}
		m.upgradeIdx = step(m.upgradeIdx, len(ups), key)
	case TabDeployments:
		if d, ok := m.desk.selection(); ok && key == actSelect && m.envOf(d) != "" {
			return m.showOnMap(m.envOf(d))
		}
		if key != actSelect {
			m.desk = m.desk.step(key)
		}
	}
	return m
}

func (m Model) showOnMap(envID string) Model {
	m.tab, m.selected, m.blastOn = TabConstellation, envID, true
	return m
}

func step(idx, n int, key action) int {
	if n == 0 {
		return 0
	}
	switch key {
	case actDown, actNext, actRight:
		return (idx + 1) % n
	case actUp, actPrev, actLeft:
		return (idx - 1 + n) % n
	}
	return idx
}

func (m Model) orderedEnvs() []*EnvNode {
	envs := slices.Clone(m.graph.Envs)
	slices.SortStableFunc(envs, func(a, b *EnvNode) int {
		pa, pb := m.pos[a.ID], m.pos[b.ID]
		if math.Abs(pa.Y-pb.Y) > 4 {
			return int(math.Copysign(1, pa.Y-pb.Y))
		}
		return int(math.Copysign(1, pa.X-pb.X))
	})
	return envs
}

var directions = map[action]Point{
	actRight: {X: 1}, actLeft: {X: -1}, actUp: {Y: -1}, actDown: {Y: 1},
}

func (m Model) moveSelection(key action) Model {
	envs := m.orderedEnvs()
	if len(envs) == 0 {
		return m
	}
	if dir, ok := directions[key]; ok {
		if id := m.nearest(dir); id != "" {
			m.selected = id
		}
		return m
	}
	idx := slices.IndexFunc(envs, func(e *EnvNode) bool { return e.ID == m.selected })
	m.selected = envs[step(idx, len(envs), key)].ID
	return m
}

// nearest finds the closest environment in a direction, favoring ones that
// sit squarely along it over ones off to the side.
func (m Model) nearest(dir Point) string {
	from, ok := m.pos[m.selected]
	if !ok {
		return ""
	}
	best, bestScore := "", math.Inf(1)
	for id, p := range m.pos {
		dx, dy := p.X-from.X, p.Y-from.Y
		along := dx*dir.X + dy*dir.Y
		if id == m.selected || along <= 0 {
			continue
		}
		across := math.Abs(dx*dir.Y - dy*dir.X)
		if score := along + 2*across; score < bestScore || (score == bestScore && id < best) {
			best, bestScore = id, score
		}
	}
	return best
}

func (m Model) selectionURL() string {
	if m.cfg.Links == nil || m.graph == nil {
		return ""
	}
	switch m.tab {
	case TabRuntimes:
		if len(m.snap.Runtimes) > 0 {
			return m.cfg.Links.Runtime(m.snap.Runtimes[m.runtimeIdx].ID)
		}
	case TabAlarms:
		if len(m.graph.Firing) > 0 {
			return m.cfg.Links.Instance(m.graph.Firing[m.alarmIdx].InstanceID)
		}
	case TabUpgrades:
		if ups := m.upgrades(); len(ups) > 0 {
			return m.cfg.Links.Instance(ups[m.upgradeIdx].ID)
		}
	case TabDeployments:
		if d, ok := m.desk.selection(); ok && instanceOf(d) != "" {
			return m.cfg.Links.Instance(instanceOf(d))
		}
	case TabConstellation:
		if env := m.graph.Env(m.selected); env != nil && !env.Restricted {
			return m.cfg.Links.Environment(env.ID)
		}
	}
	return ""
}

func (m Model) openSelection() tea.Cmd {
	url, open := m.selectionURL(), m.cfg.Open
	if url == "" || open == nil {
		return nil
	}
	return func() tea.Msg { return openedMsg{url: url, err: open(url)} }
}

func (m Model) blast() *Blast {
	if !m.blastOn || m.graph == nil || m.selected == "" {
		return nil
	}
	env := m.graph.Env(m.selected)
	if env == nil {
		return nil
	}
	var sources []string
	for _, a := range env.Firing {
		sources = append(sources, a.InstanceID)
	}
	if len(sources) == 0 {
		sources = []string{env.ID}
	}
	return m.graph.BlastRadius(sources...)
}

func (m Model) upgrades() []*InstNode {
	if m.graph == nil {
		return nil
	}
	var out []*InstNode
	for _, env := range m.graph.Envs {
		for _, inst := range env.Instances {
			if inst.HasUpgrade() {
				out = append(out, inst)
			}
		}
	}
	slices.SortFunc(out, func(a, b *InstNode) int { return strings.Compare(a.ID, b.ID) })
	return out
}

func (m Model) intro() float64 {
	if !m.unfold.on {
		return 0
	}
	return m.progress(m.unfold, introFrames)
}

func (m Model) panelWidth() int {
	switch {
	case m.logs.open && m.logs.tab == TabConstellation && m.width >= 120:
		return max(46, m.width*55/100)
	case m.width >= 120:
		return 46
	case m.width >= 90:
		return 36
	default:
		return 0
	}
}

func (m Model) bodyHeight() int { return max(m.height-4, 3) }

func (m Model) canvasSize() (int, int) {
	w := m.width
	if pw := m.panelWidth(); pw > 0 {
		w -= pw + 3
	}
	return max(w, 10), m.bodyHeight()
}

// layoutKey is everything a layout depends on.
type layoutKey struct {
	w, h                int
	grouped, stacked    bool
	theme, focus, shape string
}

// withLayout places the map again when anything it depends on changes, and
// eases the nodes there from where they are on screen.
func (m Model) withLayout(w, h int) Model {
	key := layoutKey{w: w, h: h, grouped: m.grouped, stacked: m.stacked, theme: m.cfg.Theme, focus: m.focus, shape: m.shape}
	if key == m.layoutKey && m.pos != nil {
		return m
	}
	opts := LayoutOptions{GroupByProject: m.grouped, ProducersOnTop: m.stacked, Center: m.focus, Seed: m.settled}
	pos, settled := layoutTheme(m.cfg.Theme, m.graph, w, h, opts)
	// A resize changes the scale of the whole map, so gliding from the old
	// positions would sweep every node across the screen.
	switch {
	case key.w != m.layoutKey.w || key.h != m.layoutKey.h:
		m.pan = motion{}
	case m.pos != nil:
		m.pan = motion{on: true, frame: m.frame, from: m.animatedPos()}
	}
	m.pos, m.layoutKey = pos, key
	if settled != nil {
		m.settled = settled
	}
	return m
}

// Selected is the id of the selected environment.
func (m Model) Selected() string { return m.selected }

// SelectedDeployment is the id of the deployment selected on the
// Deployments tab.
func (m Model) SelectedDeployment() string { return m.desk.selected }

// ActiveTab is the tab on screen.
func (m Model) ActiveTab() Tab { return m.tab }

// Focus is the environment the view is centered on.
func (m Model) Focus() string { return m.focus }

// Theme is how the map is drawn.
func (m Model) Theme() string { return m.cfg.Theme }
