package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/devinthemtn/katnotes/internal/notes"
)

func lastLine(m *model) string {
	ls := strings.Split(ansi.Strip(m.View()), "\n")
	return ls[len(ls)-1]
}

func hasHint(hs []hint, key, desc string) bool {
	for _, h := range hs {
		if h.key == key && strings.HasPrefix(h.desc, desc) {
			return true
		}
	}
	return false
}

func TestHintLineFits(t *testing.T) {
	for _, w := range []int{80, 100, 120} {
		m := chromeModel(t, w, 30)
		l := lastLine(m)
		if !strings.HasSuffix(strings.TrimRight(l, " "), "? help  ·  q quit") {
			t.Errorf("%d columns: help/quit not kept: %q", w, l)
		}
		if strings.Contains(l, "…") || lipgloss.Width(l) > w {
			t.Errorf("%d columns: hint cut or too wide: %q", w, l)
		}
	}
	m := chromeModel(t, 240, 30)
	if l := lastLine(m); !strings.Contains(l, ": commands") || !strings.Contains(l, "p open in previewer") {
		t.Errorf("wide: every hint should show: %q", l)
	}
}

func TestHintsPerMode(t *testing.T) {
	m := chromeModel(t, 120, 30)
	if hs := m.hints(); !hasHint(hs, "enter", "edit") || !hasHint(hs, "n", "new page") {
		t.Errorf("pages: %v", hs)
	}
	press(m, "3")
	if hs := m.hints(); !hasHint(hs, "enter", "filter by tag") || hasHint(hs, "r", "rename") || hasHint(hs, "dd", "delete") {
		t.Errorf("tags: %v", hs)
	}
	press(m, "4")
	press(m, "v")
	if hs := m.hints(); !hasHint(hs, "x", "check") || !hasHint(hs, "v", "by note") {
		t.Errorf("all tasks: %v", hs)
	}
	press(m, "1")
	press(m, "g")
	press(m, "n")
	if m.graph == nil {
		t.Fatal("gn should open the graph")
	}
	if hs := m.hints(); !hasHint(hs, "esc", "close graph") || hasHint(hs, "n", "new page") {
		t.Errorf("graph: %v", hs)
	}
	press(m, "/")
	if hs := m.hints(); hs != nil {
		t.Errorf("searching: the box has the keys, got %v", hs)
	}
}

func TestSearchCreatesMissingPage(t *testing.T) {
	m, st := searchModel(t)
	// An existing page, whatever the case and punctuation: no offer.
	keys(m, "/", "groceries!")
	if q := m.createOffer(); q != "" {
		t.Fatalf("groceries exists, offered %q", q)
	}
	keys(m, "esc", "/", "Garden plan")
	if noteIDs(m) != "" || m.createOffer() != "Garden plan" {
		t.Fatalf("results %q, offer %q", noteIDs(m), m.createOffer())
	}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "enter create page “Garden plan”") {
		t.Fatalf("box should offer to create:\n%s", v)
	}
	keys(m, "enter")
	if m.mode != modeInput || m.input.Value() != "Garden plan" {
		t.Fatalf("enter on no match: mode %v, input %q", m.mode, m.input.Value())
	}
	keys(m, "enter")
	if _, err := st.Get(notes.KindPage, "garden-plan"); err != nil {
		t.Fatalf("page not created: %v", err)
	}
	if n := m.selected(); n == nil || n.ID != "garden-plan" || m.query != "Garden plan" {
		t.Fatalf("new page should be selected with the search kept: %v %q", n, m.query)
	}

	// Results but no page by that name: enter keeps, then n creates.
	keys(m, "esc", "/", "budg", "enter")
	if m.mode != modeNormal || noteIDs(m) != "budget" {
		t.Fatalf("enter should keep the search: %v %s", m.mode, noteIDs(m))
	}
	if !hasHint(m.hints(), "n", "create “budg”") {
		t.Errorf("hint line should offer n: %v", m.hints())
	}
	keys(m, "n")
	if m.mode != modeInput || m.input.Value() != "budg" {
		t.Fatalf("n: mode %v, input %q", m.mode, m.input.Value())
	}
	keys(m, "esc", "esc")

	// Only a name search on Pages offers.
	keys(m, "/", "Garden shed", "tab")
	if m.createOffer() != "" {
		t.Error("tags mode should not offer")
	}
	keys(m, "esc", "2", "/", "Garden shed")
	if m.createOffer() != "" {
		t.Error("journal tab should not offer")
	}
}

func TestWelcomeStatus(t *testing.T) {
	m := chromeModel(t, 120, 30)
	if m.status != welcomeStatus {
		t.Fatalf("status %q", m.status)
	}
	press(m, "j")
	if m.status == welcomeStatus {
		t.Error("the first key should clear the welcome")
	}
}

func TestSearchBoxFallsBackWhenShort(t *testing.T) {
	m := chromeModel(t, 120, 12)
	press(m, "/")
	if _, _, _, ok := m.searchBoxAt(); ok {
		t.Fatal("box should not fit in 12 rows")
	}
	ls := strings.Split(ansi.Strip(m.View()), "\n")
	if bar := ls[m.height-2]; !strings.Contains(bar, "Name") || !strings.Contains(bar, "Text") {
		t.Errorf("bottom search bar expected: %q", bar)
	}
}
