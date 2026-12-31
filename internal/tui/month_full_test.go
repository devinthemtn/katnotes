package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/devinthemtn/katnotes/internal/commands"
	"github.com/devinthemtn/katnotes/internal/notes"
)

func sendKey(m *model, t tea.KeyType) {
	next, _ := m.Update(tea.KeyMsg{Type: t})
	*m = next.(model)
}

// checkFrame fails unless the view fills the window exactly and the
// calendar's lines are all as wide as it.
func checkFrame(t *testing.T, m *model) {
	t.Helper()
	lines := strings.Split(ansi.Strip(m.View()), "\n")
	if len(lines) != m.height {
		t.Errorf("%dx%d: %d lines", m.width, m.height, len(lines))
	}
	for _, l := range lines[:m.height-2] {
		if w := ansi.StringWidth(l); w != m.width {
			t.Errorf("%dx%d: line %d wide: %q", m.width, m.height, w, l)
		}
	}
}

func TestMonthFullToggle(t *testing.T) {
	m := monthModel(t, 120, 30)
	press(m, "l") // a day without an entry
	press(m, "g")
	press(m, "M")
	if !m.monthFull() || selDay(m) != "2026-11-17" {
		t.Fatalf("gM should keep the day: %v %s", m.monthFull(), selDay(m))
	}
	v := ansi.Strip(m.View())
	for _, s := range []string{"November 2026", "Sun", "wrote things", "•1", "Tue, Nov 17 · 1 due"} {
		if !strings.Contains(v, s) {
			t.Errorf("%q not on screen:\n%s", s, v)
		}
	}
	if strings.Contains(v, "1 Pages") {
		t.Error("the calendar should cover the tabs")
	}
	sendKey(m, tea.KeyTab)
	if m.focusPreview {
		t.Error("tab focused the hidden preview")
	}
	sendKey(m, tea.KeyPgDown)
	if selDay(m) != "2026-12-17" || !m.monthFull() {
		t.Errorf("pgdown: %s", selDay(m))
	}
	press(m, "z")
	if m.monthFull() || m.month == nil || selDay(m) != "2026-12-17" {
		t.Error("z should go back to the compact month on the same day")
	}
	tuiActions["month"](m, commands.Result{Args: []string{"2026-11", "full"}})
	if !m.monthFull() || selDay(m) != "2026-11-16" {
		t.Errorf(":month 2026-11 full: %s", selDay(m))
	}

	// Too small a window falls back, and growing it brings the view back.
	for _, s := range []struct {
		w, h int
		full bool
	}{{50, 30, false}, {120, 12, false}, {64, 17, true}, {120, 30, true}} {
		next, _ := m.Update(tea.WindowSizeMsg{Width: s.w, Height: s.h})
		*m = next.(model)
		if m.monthFull() != s.full {
			t.Errorf("%dx%d: full = %v", s.w, s.h, !s.full)
		}
	}
}

func TestMonthFullEnterAndEsc(t *testing.T) {
	m := monthModel(t, 120, 30)
	press(m, "z")
	sendKey(m, tea.KeyEnter)
	if _, err := m.app.Store.Get(notes.KindJournal, "2026-11-16"); err != nil {
		t.Fatalf("enter should create the entry: %v", err)
	}
	if !m.monthFull() || selDay(m) != "2026-11-16" {
		t.Error("the calendar should stay open")
	}
	sendKey(m, tea.KeyEsc)
	if n := m.selected(); m.month != nil || n == nil || n.ID != "2026-11-16" {
		t.Error("esc should go back to the list, on the same entry")
	}
}

// Every day is where a click finds it, in months of four to six weeks and
// with text of awkward widths.
func TestMonthFullMouseAndSize(t *testing.T) {
	for _, sz := range [][2]int{{200, 60}, {120, 30}, {80, 24}, {64, 17}} {
		m := monthModel(t, sz[0], sz[1])
		m.app.Store.Create(notes.KindJournal, "2026-08-31", nil, "日本語のメモを書いた日 🎉🎉\n\ttabbed\there \x1b[31mred\naverylongwordthatneedsbreaking\n")
		press(m, "z")
		for _, mon := range []string{"2026-08", "2026-02", "2026-11"} { // 6, 4 and 5 weeks
			tuiActions["month"](m, commands.Result{Args: []string{mon}})
			if !m.monthFull() {
				t.Fatalf("%v: not full screen", sz)
			}
			checkFrame(t, m)
			seen := map[int]bool{}
			for y := range m.height {
				for x := range m.width {
					if i, ok := m.monthFullDayAt(x, y); ok && !seen[i] {
						seen[i] = true
						m.lastClick = time.Time{}
						mouse(m, tea.MouseButtonLeft, x, y)
						if m.list.Index() != i {
							t.Fatalf("%v: click on day %d selected %d", sz, i+1, m.list.Index()+1)
						}
						// The first position found is the cell's corner.
						line := strings.Split(ansi.Strip(m.View()), "\n")[y]
						cell := strings.TrimSpace(ansi.Cut(line, x, x+2))
						if want := strings.TrimSpace(ansi.Strip(numOf(i))); cell != want {
							t.Fatalf("%v %s: %q drawn where day %s is", sz, mon, cell, want)
						}
					}
				}
			}
			if len(seen) != len(m.month.month.Days) {
				t.Errorf("%v %s: %d days clickable", sz, mon, len(seen))
			}
		}
		mouse(m, tea.MouseButtonWheelDown, 5, 5)
		if m.month.title() != "December 2026" {
			t.Errorf("wheel went to %s", m.month.title())
		}
		press(m, ":")
		if lines := strings.Count(m.View(), "\n") + 1; lines != m.height {
			t.Errorf("%v: %d lines with the command window open", sz, lines)
		}
	}
}

func numOf(i int) string { return time.Date(2026, 1, i+1, 0, 0, 0, 0, time.UTC).Format("_2") }

func TestWrapExcerpt(t *testing.T) {
	got := wrapExcerpt([]string{"one two three", "four"}, 8, 2)
	if len(got) != 2 || got[0] != "one two" || got[1] != "three…" {
		t.Errorf("wrapped: %q", got)
	}
	if got := wrapExcerpt([]string{"short"}, 8, 2); len(got) != 1 || got[0] != "short" {
		t.Errorf("fits: %q", got)
	}
}
