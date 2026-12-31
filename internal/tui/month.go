package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/devinthemtn/katnotes/internal/commands"
	"github.com/devinthemtn/katnotes/internal/notes"
)

// The month view (:month, gm): the journal as a calendar. The list holds
// one item per day, so the selection, the preview and the note keys work as
// elsewhere; monthGrid draws the days as weeks in place of the list.

type monthView struct {
	first time.Time    // the 1st, in UTC
	month *notes.Month // as last loaded
	full  bool         // drawn full screen (month_full.go) if it fits
}

func (v *monthView) title() string { return v.first.Format("January 2006") }

// dayItem is one day of the month view, with or without a journal entry.
type dayItem struct{ d notes.MonthDay }

func (i dayItem) Title() string       { return i.d.Date }
func (i dayItem) Description() string { return "" }
func (i dayItem) FilterValue() string { return i.d.Date }

func monthStart(d time.Time) time.Time {
	return time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC)
}

// openMonth shows the month of day d with d selected, full screen or
// beside the preview.
func (m *model) openMonth(d time.Time, full bool) {
	m.clearViews()
	m.setFocusPreview(false)
	m.tab = tabJournal
	m.month = &monthView{full: full}
	m.gotoDay(d)
	switch {
	case full && !m.monthFits():
		m.setStatus("the window is too small for the full-screen month (esc closes)")
	case full:
		m.setStatus("full-screen month (z: compact, esc closes)")
	default:
		m.setStatus("month view (z: full screen, esc closes)")
	}
}

// openMonthHere shows the month of the selected day or journal entry, else
// today's.
func (m *model) openMonthHere(full bool) {
	if it, ok := m.list.SelectedItem().(dayItem); ok {
		if d, err := time.Parse(notes.JournalIDLayout, it.d.Date); err == nil {
			m.openMonth(d, full)
			return
		}
	}
	if n := m.selected(); n != nil && n.Kind == notes.KindJournal {
		if d, err := time.Parse(notes.JournalIDLayout, n.ID); err == nil {
			m.openMonth(d, full)
			return
		}
	}
	m.openMonth(m.today(), full)
}

func (m *model) today() time.Time {
	if m.app.Store.Now != nil {
		return m.app.Store.Now()
	}
	return time.Now()
}

func monthAction(m *model, r commands.Result) tea.Cmd {
	// Already full screen, it stays so: ":month 2026-11" only moves.
	full := len(r.Args) > 1 || m.month != nil && m.month.full
	if len(r.Args) > 0 {
		if d, err := time.Parse(notes.MonthIDLayout, r.Args[0]); err == nil {
			if t := m.today(); monthStart(t).Equal(d) {
				d = t
			}
			m.openMonth(d, full)
			return nil
		}
	}
	m.openMonthHere(full)
	return nil
}

// gotoDay selects day d, loading its month if another one is shown.
func (m *model) gotoDay(d time.Time) {
	if first := monthStart(d); m.month == nil || !m.month.first.Equal(first) {
		m.month = &monthView{first: first, full: m.month != nil && m.month.full}
		m.reload()
	}
	m.list.Select(d.Day() - 1)
	m.updatePreview()
}

// shiftMonth moves by n months, keeping the day of the month if it exists.
func (m *model) shiftMonth(n int) {
	first := m.month.first.AddDate(0, n, 0)
	last := first.AddDate(0, 1, -1).Day()
	m.gotoDay(first.AddDate(0, 0, min(m.list.Index()+1, last)-1))
}

// monthItems lists the shown month's days.
func (m *model) monthItems() ([]list.Item, error) {
	mo, err := m.app.Store.Month(m.month.first.Year(), m.month.first.Month())
	if err != nil {
		return nil, err
	}
	m.month.month = mo
	items := make([]list.Item, len(mo.Days))
	for i, d := range mo.Days {
		items[i] = dayItem{d}
	}
	return items, nil
}

// monthKey handles the month view's own keys; false leaves k to the rest.
func (m *model) monthKey(k string) bool {
	if m.monthFull() {
		switch k {
		case "pgup":
			k = "<"
		case "pgdown":
			k = ">"
		case "tab":
			m.setStatus("z brings back the preview")
			return true
		}
	}
	days := 0
	switch k {
	case "z":
		m.toggleMonthFull()
		return true
	case "left", "h":
		days = -1
	case "right", "l":
		days = 1
	case "up", "k":
		days = -7
	case "down", "j":
		days = 7
	case "<", "ctrl+b", "ctrl+u":
		m.shiftMonth(-1)
		return true
	case ">", "ctrl+f", "ctrl+d":
		m.shiftMonth(1)
		return true
	case "/", "t", "s":
		// Search, tag filter and sort act on the list: go back to it.
		m.clearViews()
		m.list.Select(0)
		m.reload()
		return false
	default:
		return false
	}
	m.gotoDay(m.month.first.AddDate(0, 0, m.list.Index()+days))
	return true
}

// openDay edits the selected day's entry, creating it first if needed.
func (m *model) openDay(it dayItem) tea.Cmd {
	n, created, err := m.app.Store.Ensure(notes.KindJournal, it.d.Date, "")
	if err != nil {
		m.setErr(err)
		return nil
	}
	if created {
		m.setStatus("created " + n.Key())
		m.reload()
	}
	return m.editCmd(n)
}

// monthLayout is how the grid fits the list pane: the width of a day, the
// rows from one week to the next, and the first week drawn (a very short
// window can't show them all). monthDayAt reads the same numbers.
func (m *model) monthLayout() (cell, step, from, shown int) {
	w, h := m.list.Width(), m.list.Height()
	cell = min(max(w/7, 3), 6)
	weeks := m.monthWeeks()
	step = 1
	if h >= 1+2*weeks {
		step = 2
	}
	shown = min(max((h-1)/step, 1), weeks)
	if sel := (m.month.month.First + m.list.Index()) / 7; sel >= shown {
		from = sel - shown + 1
	}
	return cell, step, from, shown
}

func (m *model) monthWeeks() int {
	mo := m.month.month
	return (mo.First + len(mo.Days) + 6) / 7
}

// monthGrid draws the calendar, then the selected day's tasks if they fit.
func (m *model) monthGrid() string {
	mo := m.month.month
	w, h := m.list.Width(), m.list.Height()
	if mo == nil {
		return ""
	}
	cell, step, from, shown := m.monthLayout()
	var lines []string
	head := ""
	for _, d := range []string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"} {
		head += d + strings.Repeat(" ", cell-2)
	}
	lines = append(lines, statusStyle.Render(head))
	for week := from; week < from+shown; week++ {
		row := ""
		for col := range 7 {
			i := week*7 + col - mo.First
			if i < 0 || i >= len(mo.Days) {
				row += strings.Repeat(" ", cell)
				continue
			}
			row += m.dayCell(i) + strings.Repeat(" ", cell-3)
		}
		lines = append(lines, row)
		if step == 2 {
			lines = append(lines, "")
		}
	}
	if it, ok := m.list.SelectedItem().(dayItem); ok && h-len(lines) >= 3 {
		if step == 1 {
			lines = append(lines, "")
		}
		lines = append(lines, dayTasks(it.d)...)
		if len(lines) > h {
			lines = append(lines[:h-1], statusStyle.Render("…"))
		}
	}
	for i := range lines {
		lines[i] = ansi.Truncate(lines[i], w, "…")
	}
	return strings.Join(lines[:min(len(lines), h)], "\n")
}

// dayCell is day i of the month in three columns: its number and • when
// open tasks are due.
func (m *model) dayCell(i int) string {
	d := m.month.month.Days[i]
	mark := " "
	if openDue(d) > 0 {
		mark = "•"
	}
	num := fmt.Sprintf("%2d", i+1)
	if i == m.list.Index() {
		return cmdSelected.Render(num + mark)
	}
	return m.dayStyle(d).Render(num) + filterStyle.Render(mark)
}

// dayStyle is how a day's number is drawn: by what its entry holds, and
// underlined for today.
func (m *model) dayStyle(d notes.MonthDay) lipgloss.Style {
	st := statusStyle // nothing written
	if d.Note != nil && d.Empty {
		st = lipgloss.NewStyle()
	} else if d.Note != nil {
		st = keyStyle
	}
	if d.Date == m.month.month.Today {
		st = st.Underline(true)
	}
	return st
}

// openDue counts the open tasks due on a day.
func openDue(d notes.MonthDay) int {
	n := 0
	for _, r := range d.Due {
		if !r.Task.Done {
			n++
		}
	}
	return n
}

// dayTasks names a day and the tasks due on it, a line each.
func dayTasks(d notes.MonthDay) []string {
	t, _ := time.Parse(notes.JournalIDLayout, d.Date)
	out := []string{groupHd.Render(t.Format("Mon, Jan 2"))}
	if len(d.Due) == 0 {
		return append(out, statusStyle.Render("nothing due"))
	}
	for _, r := range d.Due {
		text := notes.PlainLinks(r.Task.Text)
		if r.Task.Done {
			out = append(out, doneStyle.Render("☑ "+text))
			continue
		}
		out = append(out, "☐ "+priMark(r.Task)+text+statusStyle.Render(" · "+r.Note.Title))
	}
	return out
}

// dayPreview fills the preview for a day without an entry.
func dayPreview(d notes.MonthDay) string {
	return "\n  " + statusStyle.Render("No journal entry yet.") + "\n\n  " + strings.Join(dayTasks(d), "\n  ") +
		"\n\n  " + keyHints("enter", "create the entry and open it in your editor")
}

// monthDayAt is the day drawn at screen position (x, y), if any.
func (m *model) monthDayAt(x, y int) (int, bool) {
	if m.month.month == nil {
		return 0, false
	}
	cell, step, from, shown := m.monthLayout()
	x -= 2               // the box's border and left margin
	y -= bodyTop + 1 + 1 // the box's border and the weekday names
	if x < 0 || y < 0 || x/cell >= 7 || y/step >= shown {
		return 0, false
	}
	i := (from+y/step)*7 + x/cell - m.month.month.First
	return i, i >= 0 && i < len(m.month.month.Days)
}

// monthEntries counts the days with an entry.
func (m *model) monthEntries() int {
	n := 0
	for _, it := range m.list.Items() {
		if noteOf(it) != nil {
			n++
		}
	}
	return n
}
