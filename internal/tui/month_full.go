package tui

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/devinthemtn/katnotes/internal/notes"
)

// The full-screen month (gM, :month full, z in the month view): the same
// monthView as month.go, drawn over the tabs and both panes as a wall
// calendar whose days show the start of their entries. Only the status and
// key hint lines stay below it.

const (
	fullMinCell = 8 // columns a day needs to show any text
	fullMinRows = 2 // its number and one line of text
)

// monthFits reports whether the window has room for the full-screen month,
// taking six weeks so that it doesn't depend on the month shown.
func (m *model) monthFits() bool {
	w, h := m.monthFullSize()
	return w >= 7*fullMinCell+6 && h >= 1+6*fullMinRows
}

// monthFull reports whether the full-screen month is what's drawn. A window
// too small for it shows the compact one until it grows.
func (m *model) monthFull() bool {
	return m.month != nil && m.month.full && m.month.month != nil && m.monthFits()
}

// monthFullSize is the inner size of the calendar's box, which ends where
// the panes do.
func (m *model) monthFullSize() (w, h int) {
	return m.width - 2, bodyTop + m.bodyLines() - 2
}

// toggleMonthFull switches between the compact and full-screen month.
func (m *model) toggleMonthFull() {
	if !m.month.full && !m.monthFits() {
		m.setStatus("the window is too small for the full-screen month")
		return
	}
	m.month.full = !m.month.full
	m.setFocusPreview(false)
	if m.month.full {
		m.setStatus("full-screen month (z: compact, esc closes)")
	} else {
		m.setStatus("month view (z: full screen, esc closes)")
	}
}

// monthFullLayout is the width of each weekday's column, the height of each
// week, and whether a rule is drawn above each week: only when that leaves
// two lines of text a day. monthFullDayAt reads the same numbers.
func (m *model) monthFullLayout() (cols, rows []int, rules bool) {
	w, h := m.monthFullSize()
	weeks := m.monthWeeks()
	h-- // weekday names
	if (h-weeks)/weeks > fullMinRows {
		rules = true
		h -= weeks
	}
	return share(w-6, 7), share(h, weeks), rules
}

// share splits total into n parts, the first ones a unit larger when it
// doesn't divide evenly.
func share(total, n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = total / n
		if i < total%n {
			out[i]++
		}
	}
	return out
}

// monthFullView draws the calendar in its box.
func (m *model) monthFullView() string {
	mo := m.month.month
	w, h := m.monthFullSize()
	cols, rows, rules := m.monthFullLayout()
	bar := barOff.Render("│")

	var head, rule []string
	for col, cw := range cols {
		head = append(head, statusStyle.Render(fitCell(time.Weekday(col).String()[:3], cw)))
		rule = append(rule, strings.Repeat("─", cw))
	}
	lines := []string{strings.Join(head, bar)}
	for week, rh := range rows {
		if rules {
			lines = append(lines, barOff.Render(strings.Join(rule, "┼")))
		}
		cells := make([][]string, 7)
		for col, cw := range cols {
			if i := week*7 + col - mo.First; i >= 0 && i < len(mo.Days) {
				cells[col] = m.fullDayCell(i, cw, rh)
			}
		}
		for y := range rh {
			row := make([]string, 7)
			for col, cw := range cols {
				if y < len(cells[col]) {
					row[col] = cells[col][y]
				} else {
					row[col] = strings.Repeat(" ", cw)
				}
			}
			lines = append(lines, strings.Join(row, bar))
		}
	}
	return titledBox(strings.Join(lines, "\n"), w, h, accentColor, m.month.title(), m.monthFullFooter())
}

// monthFullFooter names the selected day and counts the month's entries.
func (m *model) monthFullFooter() string {
	entries := fmt.Sprintf("%d day(s) with an entry", m.monthEntries())
	it, ok := m.list.SelectedItem().(dayItem)
	if !ok {
		return entries
	}
	d, _ := time.Parse(notes.JournalIDLayout, it.d.Date)
	out := d.Format("Mon, Jan 2")
	if n := openDue(it.d); n > 0 {
		out += fmt.Sprintf(" · %d due", n)
	}
	return out + " · " + entries
}

// fullDayCell is day i of the month in at most h lines of w columns: its
// number with the count of open tasks due, then the start of its entry.
func (m *model) fullDayCell(i, w, h int) []string {
	d := m.month.month.Days[i]
	num, due := fmt.Sprintf("%2d", i+1), ""
	if n := openDue(d); n > 0 {
		due = fmt.Sprintf("•%d", n)
	}
	gap := strings.Repeat(" ", max(w-lipgloss.Width(num+due), 0))
	top := m.dayStyle(d).Render(num) + gap + filterStyle.Render(due)
	if i == m.list.Index() {
		top = cmdSelected.Render(num + gap + due)
	}
	out := []string{top}
	for _, l := range wrapExcerpt(d.Excerpt, w, h-1) {
		out = append(out, fitCell(l, w))
	}
	return out
}

// wrapExcerpt wraps lines to w columns and keeps the first h, ending in …
// when there was more.
func wrapExcerpt(lines []string, w, h int) []string {
	var out []string
	for _, l := range lines {
		// Tabs and stray control characters would break the grid.
		l = strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return ' '
			}
			return r
		}, ansi.Strip(l))
		for _, part := range strings.Split(ansi.Wrap(l, w, ""), "\n") {
			if part = strings.TrimSpace(part); part != "" {
				out = append(out, part)
			}
		}
	}
	if len(out) <= h {
		return out
	}
	if out = out[:max(h, 0)]; len(out) > 0 {
		last := &out[len(out)-1]
		*last = ansi.Truncate(*last, w-1, "") + "…"
	}
	return out
}

// fitCell cuts or pads s to exactly w columns.
func fitCell(s string, w int) string {
	s = ansi.Truncate(s, w, "")
	return s + strings.Repeat(" ", max(w-ansi.StringWidth(s), 0))
}

// monthFullDayAt is the day drawn at screen position (x, y), if any. The
// lines between days belong to none.
func (m *model) monthFullDayAt(x, y int) (int, bool) {
	cols, rows, rules := m.monthFullLayout()
	x-- // the box's border
	col := 0
	for col < 7 && x >= cols[col] {
		x -= cols[col] + 1
		col++
	}
	y -= 2 // the border and the weekday names
	week := 0
	for ; week < len(rows) && y >= 0; week++ {
		if rules {
			y--
		}
		if y < rows[week] {
			break
		}
		y -= rows[week]
	}
	if x < 0 || y < 0 || col == 7 || week == len(rows) {
		return 0, false
	}
	i := week*7 + col - m.month.month.First
	return i, i >= 0 && i < len(m.month.month.Days)
}
