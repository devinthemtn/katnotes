package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// The Tags tab's filter bar ("/" there), as the GUI's filter box: it
// narrows the tag list (and saved searches) by a case-insensitive
// substring, a leading "#" ignored, without touching the note search.

func tagNeedle(q string) string {
	return strings.ToLower(strings.TrimLeft(strings.TrimSpace(q), "#"))
}

// matchesTag reports whether any field contains the query; an empty query
// matches everything.
func matchesTag(q string, fields ...string) bool {
	n := tagNeedle(q)
	if n == "" {
		return true
	}
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), n) {
			return true
		}
	}
	return false
}

func newTagFilterInput() textinput.Model {
	ti := textinput.New()
	ti.Prompt = "filter tags: "
	ti.CharLimit = 200
	return ti
}

func (m *model) openTagFilter() tea.Cmd {
	m.mode = modeTagFilter
	m.tagInput.SetValue(m.tagListQuery)
	m.tagInput.Width = max(m.dialogWidth()-16, 10) // the centred box, after its prompt
	m.tagInput.CursorEnd()
	return m.tagInput.Focus()
}

// selectFirstTag highlights the first tag row (saved searches come first),
// so enter after typing picks the best match.
func (m *model) selectFirstTag() {
	for i, it := range m.list.Items() {
		if _, ok := it.(tagItem); ok {
			m.list.Select(i)
			return
		}
	}
	m.list.Select(0)
}

func (m model) updateTagFilter(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "ctrl+c":
		m.mode = modeNormal
		m.tagInput.Blur()
		m.tagListQuery = ""
		m.reload()
		m.list.Select(0)
		m.setStatus("tag filter cleared")
		return m, nil
	case "enter":
		m.mode = modeNormal
		m.tagInput.Blur()
		return m, m.enter(true)
	case "up", "down", "ctrl+n", "ctrl+p", "pgup", "pgdown":
		k := map[string]string{"ctrl+n": "down", "ctrl+p": "up"}[msg.String()]
		if k != "" {
			msg = tea.KeyMsg{Type: map[string]tea.KeyType{"down": tea.KeyDown, "up": tea.KeyUp}[k]}
		}
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		m.updatePreview()
		return m, cmd
	}
	before := m.tagInput.Value()
	var cmd tea.Cmd
	m.tagInput, cmd = m.tagInput.Update(msg)
	if v := m.tagInput.Value(); v != before {
		m.tagListQuery = v
		m.reload()
		m.selectFirstTag()
		m.preview = ""
		m.updatePreview()
	}
	return m, cmd
}

func (m model) tagFilterBarView() string {
	return m.tagInput.View() + "  " + cmdGhost.Render("↑↓ move · enter pick · esc clear")
}

// tagRows counts the tag rows shown.
func tagRows(items []list.Item) int {
	n := 0
	for _, it := range items {
		if _, ok := it.(tagItem); ok {
			n++
		}
	}
	return n
}

func (m *model) tagFilterText() string {
	return fmt.Sprintf("tags %q · %d of %d", m.tagListQuery, tagRows(m.list.Items()), m.total)
}
