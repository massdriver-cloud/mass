package dashboard

import (
	"cmp"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// EventLabel names an event in a few words, like "deployment completed".
func EventLabel(ev Event) string {
	return strings.ReplaceAll(strings.ReplaceAll(ev.Type, ".", " "), "_", " ")
}

func eventColor(ev Event) lipgloss.Color {
	switch {
	case strings.HasSuffix(ev.Type, ".failed"):
		return colorRed
	case strings.HasPrefix(ev.Type, "alarm"):
		return colorOrange
	case strings.HasPrefix(ev.Type, "deployment."):
		return colorBlue
	case strings.HasPrefix(ev.Type, "stash."):
		return colorYellow
	default:
		return colorTeal
	}
}

func (m Model) ticker() string {
	if m.replay.on || m.replay.loading || m.replay.picking || m.replay.err != nil {
		return m.replayTicker()
	}
	if m.cfg.EventPoll <= 0 {
		return ""
	}
	live := styleBoldRed.Render("●")
	if m.frame%16 >= 8 {
		live = styleFaint.Render("●")
	}
	head := live + styleMuted.Render(" LIVE")
	now := m.cfg.Now()
	var items []string
	prev := ""
	for _, ev := range m.events {
		if !onTicker(ev) {
			continue
		}
		ago := Ago(now, ev.At)
		items = append(items, m.tickerItem(ev, ago != prev, now))
		prev = ago
		if lipgloss.Width(head+"   "+strings.Join(items, tickerSep())) > m.width {
			break
		}
	}
	if len(items) == 0 {
		return head + "   " + styleFaint.Render("waiting for activity")
	}
	return head + "   " + strings.Join(items, tickerSep())
}

// onTicker reports whether the ticker carries an event: deployments, alarms,
// and the stats the stash feed lets through. The rest of the audit log is
// configuration, kept for incident write-ups but too noisy to scroll by.
func onTicker(ev Event) bool {
	return changesTheMap(ev.Type) || strings.HasPrefix(ev.Type, "stash.")
}

// tickerSep has to stand out from the " · " inside an item, so each event's
// end is plain to see.
func tickerSep() string { return styleMuted.Render("  │  ") }

// tickerItem leaves the age off an item as old as the one before it.
func (m Model) tickerItem(ev Event, showAge bool, now time.Time) string {
	text := EventLabel(ev)
	if m.cfg.Flashes != FlashWords {
		text = cmp.Or(ev.Emoji, EventEmoji(ev.Type))
	}
	label := lipgloss.NewStyle().Foreground(eventColor(ev)).Render(text)
	if f, ok := m.flashes[ev.EnvID]; ok && f.Age < FlashFrames/2 && f.Label == EventLabel(ev) {
		label = lipgloss.NewStyle().Bold(true).Foreground(colorHighlight).Render(text)
	}
	where := ev.EnvID
	if m.graph != nil && ev.EnvID != "" {
		where = envLabel(m.graph, ev.EnvID)
	}
	item := label
	if showAge {
		item = styleFaint.Render(Ago(now, ev.At)) + " " + label
	}
	if where != "" {
		item += styleMuted.Render(" " + where)
	}
	detail := ev.Detail
	// One emoji stands for several deployment events, so the words say which.
	if m.cfg.Flashes != FlashWords && strings.HasPrefix(ev.Type, "deployment.") {
		detail = strings.TrimSpace(detail + " " + EventLabel(ev))
	}
	switch {
	case ev.Widget != "":
		item += styleFaint.Render(" · ") + ev.Widget
	case detail != "":
		item += styleFaint.Render(" · " + detail)
	}
	if ev.Actor != "" {
		item += styleFaint.Render(" · " + ev.Actor)
	}
	return item
}
