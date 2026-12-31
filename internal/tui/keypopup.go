package tui

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// The key popup: pausing after the first key of a two-key sequence (g, d,
// Z) lists the keys that can follow. Typed without a pause, it never shows.

// keyPopupDelay is how long a pause brings up the popup.
const keyPopupDelay = 500 * time.Millisecond

// seqKeys are the keys that start a two-key sequence, vim style, and what
// can follow each. updateSeq runs them.
var seqKeys = map[string][]hint{
	"g": {{"g", "top"}, {"t", "next tab"}, {"T", "previous tab"},
		{"x", "open in previewer"}, {"f", "links from note"}, {"b", "links to note"},
		{"n", "graph"}, {"m", "month"}, {"M", "month, full screen"}},
	"d": {{"d", "delete note"}},
	"Z": {{"Z", "quit"}, {"Q", "quit"}},
}

// keyPopupMsg ends the pause after the seq'th first key.
type keyPopupMsg struct{ seq int }

// startSeq waits for the second key of a sequence starting with k.
func (m *model) startSeq(k string) tea.Cmd {
	m.pending = k
	m.pendingSeq++
	m.setStatus(k + "…")
	seq := m.pendingSeq
	return tea.Tick(keyPopupDelay, func(time.Time) tea.Msg { return keyPopupMsg{seq} })
}

// showKeyPopup opens the popup if the key msg was sent for is still waiting
// for its second one (and not a later key, whose own pause isn't over).
func (m *model) showKeyPopup(msg keyPopupMsg) {
	m.popup = m.pending != "" && msg.seq == m.pendingSeq
}

// cancelSeq drops a half-typed sequence and reports whether its popup was
// showing.
func (m *model) cancelSeq() bool {
	if m.pending == "" {
		return false
	}
	if m.status == m.pending+"…" {
		m.setStatus("")
	}
	open := m.popup
	m.pending, m.popup = "", false
	return open
}

// keyPopup is the popup's box, as wide as the window, with the keys in as
// many columns as fit, read downwards.
func (m *model) keyPopup() string {
	const gap = 3
	keys := seqKeys[m.pending]
	cells := make([]string, len(keys))
	cellW := 0
	for i, h := range keys {
		cells[i] = keyStyle.Render(h.key) + "  " + statusStyle.Render(h.desc)
		cellW = max(cellW, lipgloss.Width(cells[i]))
	}
	w := m.width - 2
	cols := min(max((w-2+gap)/(cellW+gap), 1), max(len(cells), 1))
	rows := (len(cells) + cols - 1) / cols
	lines := make([]string, rows)
	for i, c := range cells {
		if i < rows {
			lines[i] = " " + c
		} else {
			lines[i%rows] += strings.Repeat(" ", gap) + c
		}
		lines[i%rows] += strings.Repeat(" ", cellW-lipgloss.Width(c))
	}
	return titledBox(strings.Join(lines, "\n"), w, rows, accentColor, m.pending+"…", "esc cancels")
}
