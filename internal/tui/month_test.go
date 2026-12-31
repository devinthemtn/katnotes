package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/devinthemtn/katnotes/internal/commands"
	"github.com/devinthemtn/katnotes/internal/notes"
)

func monthModel(t *testing.T, w, h int) *model {
	t.Helper()
	m := chromeModel(t, w, h)
	st := m.app.Store
	st.Now = func() time.Time { return time.Date(2026, 11, 16, 9, 0, 0, 0, time.Local) }
	st.Create(notes.KindJournal, "2026-11-20", []string{"daily"}, "wrote things\n")
	st.Create(notes.KindPage, "Plan", nil, "- [ ] call Sam {due:2026-11-17}\n")
	m.reload()
	press(m, "g")
	press(m, "m")
	return m
}

func selDay(m *model) string {
	it, _ := m.list.SelectedItem().(dayItem)
	return it.d.Date
}

func TestMonthView(t *testing.T) {
	m := monthModel(t, 120, 30)
	if m.month == nil || m.tab != tabJournal || selDay(m) != "2026-11-16" {
		t.Fatalf("gm should open this month on today: %q", selDay(m))
	}
	v := ansi.Strip(m.View())
	for _, s := range []string{"November 2026", "Su", "17•", "No journal entry yet", "1 day(s) with an entry"} {
		if !strings.Contains(v, s) {
			t.Errorf("%q not on screen:\n%s", s, v)
		}
	}
	press(m, "l")
	if v := ansi.Strip(m.View()); selDay(m) != "2026-11-17" || !strings.Contains(v, "call Sam") {
		t.Errorf("l: %s\n%s", selDay(m), v)
	}
	for _, s := range []struct{ key, want string }{
		{"j", "2026-11-24"}, {"j", "2026-12-01"}, {"h", "2026-11-30"}, {">", "2026-12-30"},
		{">", "2027-01-30"}, {">", "2027-02-28"}, {"<", "2027-01-28"},
	} {
		if press(m, s.key); selDay(m) != s.want {
			t.Fatalf("%s: at %s, want %s", s.key, selDay(m), s.want)
		}
	}

	// The preview and the note keys work on a day with an entry.
	tuiActions["month"](m, commands.Result{Args: []string{"2026-11"}})
	if selDay(m) != "2026-11-16" {
		t.Errorf(":month 2026-11 at %s", selDay(m))
	}
	for range 4 {
		press(m, "l")
	}
	if n := m.selected(); n == nil || n.ID != "2026-11-20" || !strings.Contains(ansi.Strip(m.View()), "wrote things") {
		t.Errorf("entry not previewed: %v", n)
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	*m = next.(model)
	if n := m.selected(); m.month != nil || n == nil || n.ID != "2026-11-20" {
		t.Errorf("esc should go back to the list, on the same entry")
	}
}

func TestMonthEnterCreates(t *testing.T) {
	m := monthModel(t, 120, 30)
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	*m = next.(model)
	if _, err := m.app.Store.Get(notes.KindJournal, "2026-11-16"); err != nil {
		t.Fatalf("enter should create the entry: %v", err)
	}
	if m.month == nil || selDay(m) != "2026-11-16" || m.selected() == nil {
		t.Errorf("the month should stay open on the new entry: %s", selDay(m))
	}
}

func TestMonthLeavesForSearch(t *testing.T) {
	m := monthModel(t, 120, 30)
	press(m, "/")
	if m.month != nil || m.mode != modeSearch {
		t.Error("/ should search the journal list")
	}
}

// Every day drawn is where a click finds it, and the frame keeps its size,
// in roomy, narrow and very short windows.
func TestMonthMouseAndSize(t *testing.T) {
	for _, sz := range [][2]int{{120, 30}, {80, 24}, {50, 14}, {24, 12}, {80, 9}} {
		m := monthModel(t, sz[0], sz[1])
		lines := strings.Split(ansi.Strip(m.View()), "\n")
		if len(lines) != sz[1] {
			t.Errorf("%v: %d lines", sz, len(lines))
		}
		for _, l := range lines[bodyTop : bodyTop+m.bodyLines()] {
			if w := lipgloss.Width(l); strings.TrimRight(l, " ") != "" && lipgloss.Width(strings.TrimRight(l, " ")) > sz[0] {
				t.Errorf("%v: line %d wide: %q", sz, w, l)
			}
		}
		y := screenRow(t, m, "17•")
		line := lines[y]
		x := lipgloss.Width(line[:strings.Index(line, "17•")])
		mouse(m, tea.MouseButtonLeft, x, y)
		if selDay(m) != "2026-11-17" {
			t.Errorf("%v: click selected %s", sz, selDay(m))
		}
		mouse(m, tea.MouseButtonWheelDown, x, y)
		if selDay(m) != "2026-12-17" {
			t.Errorf("%v: wheel went to %s", sz, selDay(m))
		}
	}
}
