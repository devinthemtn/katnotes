package tui

import (
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/devinthemtn/katnotes/internal/cli"
	"github.com/devinthemtn/katnotes/internal/notes"
)

func popupModel(t *testing.T) (*model, func(tea.Msg)) {
	t.Helper()
	st := notes.New(t.TempDir())
	if err := st.Init(); err != nil {
		t.Fatal(err)
	}
	for _, title := range []string{"A", "B", "C"} {
		if _, err := st.Create(notes.KindPage, title, nil, "x\n"); err != nil {
			t.Fatal(err)
		}
	}
	m := newModel(&cli.App{Store: st, Out: io.Discard}, "dark")
	send := func(msg tea.Msg) {
		next, _ := m.Update(msg)
		m = next.(model)
	}
	send(tea.WindowSizeMsg{Width: 100, Height: 30})
	return &m, send
}

func runeKey(k string) tea.Msg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)} }

func popupShown(m *model) bool { return strings.Contains(m.View(), "esc cancels") }

func TestKeyPopupAfterPause(t *testing.T) {
	m, send := popupModel(t)
	next, cmd := m.Update(runeKey("g"))
	*m = next.(model)
	if cmd == nil {
		t.Fatal("g starts no timer")
	}
	if popupShown(m) {
		t.Fatal("popup before the pause")
	}
	send(keyPopupMsg{m.pendingSeq})
	if v := m.View(); !popupShown(m) || !strings.Contains(v, "m  month ") || !strings.Contains(v, "M  month, full screen") {
		t.Fatalf("no popup after the pause:\n%s", v)
	}
	send(runeKey("m"))
	if m.month == nil || popupShown(m) {
		t.Errorf("m after the popup: month=%v popup=%v", m.month != nil, popupShown(m))
	}
}

func TestKeyPopupNotWhenFast(t *testing.T) {
	m, send := popupModel(t)
	send(runeKey("g"))
	send(runeKey("m"))
	send(keyPopupMsg{m.pendingSeq})
	if m.month == nil || popupShown(m) {
		t.Errorf("gm: month=%v popup=%v", m.month != nil, popupShown(m))
	}
	// The timer of a finished sequence mustn't open the next one's popup.
	send(runeKey("g"))
	first := m.pendingSeq
	send(runeKey("t"))
	send(runeKey("g"))
	send(keyPopupMsg{first})
	if popupShown(m) {
		t.Error("an old timer opened the popup")
	}
	send(keyPopupMsg{m.pendingSeq})
	if !popupShown(m) {
		t.Error("its own timer didn't open the popup")
	}
}

func TestKeyPopupCloses(t *testing.T) {
	m, send := popupModel(t)
	at := m.list.Index()
	for name, msg := range map[string]tea.Msg{
		"esc":   tea.KeyMsg{Type: tea.KeyEsc},
		"click": tea.MouseMsg{X: 5, Y: bodyTop + 5, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress},
		"wheel": tea.MouseMsg{X: 5, Y: bodyTop + 5, Button: tea.MouseButtonWheelDown, Action: tea.MouseActionPress},
	} {
		send(runeKey("g"))
		send(keyPopupMsg{m.pendingSeq})
		send(msg)
		if popupShown(m) || m.pending != "" || m.status != "" || m.list.Index() != at || m.tab != tabPages {
			t.Errorf("%s: pending=%q status=%q index=%d tab=%d", name, m.pending, m.status, m.list.Index(), m.tab)
		}
	}
}

func TestKeyPopupFits(t *testing.T) {
	for _, full := range []bool{false, true} {
		m, send := popupModel(t)
		if full {
			send(runeKey("g"))
			send(runeKey("M"))
		}
		for _, size := range [][2]int{{160, 40}, {100, 30}, {64, 17}, {40, 20}, {40, 8}, {20, 24}} {
			send(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			for k := range seqKeys {
				send(runeKey(k))
				before := m.View()
				send(keyPopupMsg{m.pendingSeq})
				after := m.View()
				if lipgloss.Height(after) != lipgloss.Height(before) || lipgloss.Width(after) > max(size[0], lipgloss.Width(before)) {
					t.Errorf("full=%v %v %s: %d×%d, was %d×%d", full, size, k, lipgloss.Width(after), lipgloss.Height(after),
						lipgloss.Width(before), lipgloss.Height(before))
				}
				send(tea.KeyMsg{Type: tea.KeyEsc})
				if full && m.month == nil {
					t.Fatal("esc closed the month too")
				}
			}
		}
	}
}

// The popup lists every sequence updateSeq knows, and the docs have them.
func TestSeqKeysListed(t *testing.T) {
	var got []string
	for p, hs := range seqKeys {
		for _, h := range hs {
			got = append(got, p+h.key)
		}
	}
	slices.Sort(got)
	want := []string{"ZQ", "ZZ", "dd", "gM", "gT", "gb", "gf", "gg", "gm", "gn", "gt", "gx"}
	if !slices.Equal(got, want) {
		t.Errorf("sequences = %v, want %v", got, want)
	}
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range got {
		if !strings.Contains(string(readme), "`"+s+"`") {
			t.Errorf("README doesn't list %s", s)
		}
	}
}
