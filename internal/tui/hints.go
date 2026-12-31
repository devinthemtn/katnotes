package tui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/devinthemtn/katnotes/internal/notes"
)

// What a newcomer needs on screen: a bottom hint line that only lists keys
// that work where they are (most useful first, trimmed to fit, "? help"
// and "q quit" always kept), the search in a box in the middle of the
// screen with a word on how each mode matches, and an offer to create the
// page a name search didn't find (as the GUI's "+ Create" button).

// welcomeStatus is the status line at start-up; the first key clears it.
const welcomeStatus = "welcome to KatNotes · n new note · / search · ? all keys"

// hint is one "key what-it-does" pair of the bottom line.
type hint struct{ key, desc string }

// hints are the keys worth showing for where the user is, most useful
// first. "? help" and "q quit" are added by hintLine.
func (m *model) hints() []hint {
	switch m.mode {
	case modeSearch, modeTagFilter, modeCommand:
		return nil // the box or the command line shows its own keys
	}
	if m.focusPreview {
		return []hint{{"n/N", "next/prev link"}, {"enter", "open link"}, {"tab/esc", "back to list"},
			{"b", "back"}, {"j/k", "scroll"}, {"e", "edit"}, {"space", "page"}}
	}
	switch {
	case m.graph != nil:
		return []hint{{"enter", "open"}, {"+/-", "depth"}, {"esc", "close graph"}, {"tab", "focus preview"}}
	case m.monthFull():
		return []hint{{"enter", "open day"}, {"←↓↑→", "move"}, {"< >", "month"}, {"z", "compact"}, {"esc", "close month"}}
	case m.month != nil:
		return []hint{{"enter", "open day"}, {"←↓↑→", "move"}, {"< >", "month"}, {"z", "full screen"}, {"esc", "close month"}, {"tab", "focus preview"}}
	case m.links != nil || m.pick != nil:
		return []hint{{"enter", "open"}, {"esc", "close list"}, {"tab", "focus preview"}}
	}
	var hs []hint
	if q := m.createOffer(); q != "" {
		hs = append(hs, hint{"n", fmt.Sprintf("create “%s”", q)})
	}
	switch m.tab {
	case tabTags:
		hs = append(hs, hint{"enter", "filter by tag"}, hint{"/", "narrow tags"})
		if m.tagListQuery != "" || m.tagFilter != "" {
			hs = append(hs, hint{"esc", "clear filter"})
		}
		return append(hs, hint{"1-4", "tabs"}, hint{":", "commands"})
	case tabTasks:
		if m.allTasks {
			return append(hs, hint{"x", "check"}, hint{"enter", "edit"}, hint{"@", "due date"},
				hint{"p", "priority"}, hint{"a", "open/done"}, hint{"w", "dates"}, hint{"v", "by note"}, hint{"1-4", "tabs"})
		}
		hs = append(hs, hint{"enter", "edit at task"}, hint{"v", "all tasks"}, hint{"/", "search"})
		if m.query != "" || m.tagFilter != "" {
			hs = append(hs, hint{"esc", "clear filter"})
		}
		return append(hs, hint{"1-4", "tabs"}, hint{":", "commands"})
	}
	newWhat := "new page"
	if m.tab == tabJournal {
		newWhat = "new entry"
	}
	hs = append(hs, hint{"enter", "edit"})
	if len(hs) == 1 || hs[0].key != "n" {
		hs = append(hs, hint{"n", newWhat})
	}
	hs = append(hs, hint{"/", "search"})
	if m.query != "" || m.tagFilter != "" {
		hs = append(hs, hint{"esc", "clear filter"})
	}
	return append(hs, hint{"J", "today"}, hint{"tab", "focus preview"}, hint{"1-4", "tabs"},
		hint{"r", "rename"}, hint{"T", "tags"}, hint{"dd", "delete"}, hint{"p", "open in previewer"}, hint{":", "commands"})
}

// hintLine is the bottom line: as many hints as fit in w columns, whole,
// then "? help · q quit".
func (m *model) hintLine(w int) string {
	tail := []string{"?", "help", "q", "quit"}
	var pairs []string
	for _, h := range m.hints() {
		try := append(append(append([]string{}, pairs...), h.key, h.desc), tail...)
		if lipgloss.Width(keyHints(try...)) > w {
			break
		}
		pairs = append(pairs, h.key, h.desc)
	}
	return ansi.Truncate(keyHints(append(pairs, tail...)...), w, "…")
}

// createOffer is the title "n" would create a page with: the query of a
// name search on Pages when no page has that name (its file, by Slugify),
// else "". Mirrors newPageTitle in the GUI's links.ts.
func (m *model) createOffer() string {
	if m.tab != tabPages || m.searchMode != notes.SearchName || m.pick != nil || m.links != nil || m.graph != nil {
		return ""
	}
	q := strings.TrimSpace(m.query)
	if q == "" {
		return ""
	}
	if _, err := os.Stat(m.app.Store.Path(notes.KindPage, notes.Slugify(q))); err == nil {
		return ""
	}
	return q
}

// searchExamples shows how each search mode reads what's typed.
var searchExamples = map[notes.SearchMode]string{
	notes.SearchName: "e.g. stdup finds “Weekly Standup”",
	notes.SearchTags: "e.g. work -done: tagged work, not done",
	notes.SearchText: `e.g. budget "next week"`,
}

// The search box's layout inside modal(): border, title, blank, then the
// body, whose first row is the mode chips; the border and padding put the
// text two columns in.
const (
	boxChipRow = 3
	boxIndent  = 2
)

// searchBox is the centred box for the live search ("/"), or for the Tags
// tab's tag filter: input, live count, and a word on how it matches.
func (m *model) searchBox() string {
	w := m.dialogWidth()
	muted := statusStyle.Width(w - 2)
	if m.mode == modeTagFilter {
		count := fmt.Sprintf("%d of %d tags", tagRows(m.list.Items()), m.total)
		body := strings.Join([]string{
			m.tagInput.View(),
			statusStyle.Render(count),
			"",
			muted.Render("part of a tag name (a leading # is fine); saved 🔎 searches too"),
			keyHints("↑↓", "move", "enter", "pick", "esc", "clear"),
		}, "\n")
		return modal("Filter tags", body, "", w, accentColor)
	}
	var chips []string
	for _, md := range notes.SearchModes {
		chips = append(chips, m.searchChip(md))
	}
	n := len(m.noteItems())
	of := func(s string) string { return statusStyle.Render(s) }
	var count string
	switch q := m.createOffer(); {
	case m.query == "":
		count = of(fmt.Sprintf("%d notes", m.total))
	case n == 0 && q != "":
		count = of("no match · ") + keyHints("enter", fmt.Sprintf("create page “%s”", q))
	case n == 0:
		count = of("no match")
	case q != "":
		count = of(fmt.Sprintf("%d of %d · ", n, m.total)) + keyHints("enter", "keep, then", "n", "create “"+q+"”")
	default:
		count = of(fmt.Sprintf("%d of %d", n, m.total))
	}
	body := strings.Join([]string{
		strings.Join(chips, ""),
		m.searchInput.View(),
		ansi.Truncate(count, w-2, "…"),
		"",
		muted.Render(searchHints[m.searchMode] + " · " + searchExamples[m.searchMode]),
		keyHints("tab", "mode", "↑↓", "move", "enter", "keep", "esc", "clear"),
	}, "\n")
	return modal("Search "+tabNames[m.tab], body, "", w, accentColor)
}

// searchBoxAt is where searchBox sits on screen (its top-left corner),
// and whether it fits over the body at all; a window too short for it
// keeps the one-line bar at the bottom instead.
func (m *model) searchBoxAt() (box string, x, y int, ok bool) {
	box = m.searchBox()
	bodyH := m.list.Height() + 2 // the boxed panes
	bw, bh := lipgloss.Width(box), lipgloss.Height(box)
	if bh >= bodyH {
		return box, 0, 0, false
	}
	x, y = centerOrigin(m.width, bodyH, bw, bh)
	return box, x, y + bodyTop, true
}
