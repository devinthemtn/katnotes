package tui

import (
	"strings"
	"testing"
)

func tagNames(m *model) []string {
	var out []string
	for _, it := range m.list.Items() {
		if t, ok := it.(tagItem); ok {
			out = append(out, t.t.Tag)
		}
	}
	return out
}

func TestMatchesTag(t *testing.T) {
	for _, c := range []struct {
		q, f string
		want bool
	}{
		{"", "x", true}, {"#", "x", true}, {"ork", "work", true},
		{"  #WO ", "work", true}, {"home", "work", false},
	} {
		if got := matchesTag(c.q, c.f); got != c.want {
			t.Errorf("matchesTag(%q, %q) = %v", c.q, c.f, got)
		}
	}
}

func TestTagsTabFilter(t *testing.T) {
	m, _ := searchModel(t) // tags: home, money, work
	keys(m, "3")
	if got := tagNames(m); len(got) != 3 {
		t.Fatalf("all tags: %v", got)
	}
	keys(m, "/")
	if m.mode != modeTagFilter {
		t.Fatalf("/ on Tags tab: mode %v", m.mode)
	}
	keys(m, "#O")
	if got := tagNames(m); len(got) != 3 { // hOme, mOney, wOrk
		t.Fatalf("o: %v", got)
	}
	keys(m, "r")
	if got := tagNames(m); len(got) != 1 || got[0] != "work" {
		t.Fatalf("or: %v", got)
	}
	if m.query != "" {
		t.Fatalf("note search touched: %q", m.query)
	}
	if v := m.View(); !strings.Contains(v, `tags "#Or" · 1 of 3`) {
		t.Fatalf("filter line missing:\n%s", v)
	}
	keys(m, "enter")
	if m.tab != tabPages || m.tagFilter != "work" || m.tagListQuery != "" || m.mode != modeNormal {
		t.Fatalf("picked: tab %v tag %q q %q mode %v", m.tab, m.tagFilter, m.tagListQuery, m.mode)
	}
}

func TestTagsTabFilterEsc(t *testing.T) {
	m, _ := searchModel(t)
	keys(m, "3", "/", "zzz")
	if got := tagNames(m); len(got) != 0 {
		t.Fatalf("zzz: %v", got)
	}
	keys(m, "esc")
	if m.mode != modeNormal || m.tagListQuery != "" || len(tagNames(m)) != 3 {
		t.Fatalf("esc in bar: mode %v q %q tags %v", m.mode, m.tagListQuery, tagNames(m))
	}
	// Leaving the bar keeps the filter; esc in the list then clears it.
	keys(m, "/", "mon")
	m.mode = modeNormal
	m.tagInput.Blur()
	if got := tagNames(m); len(got) != 1 || got[0] != "money" {
		t.Fatalf("mon: %v", got)
	}
	keys(m, "esc")
	if m.tagListQuery != "" || len(tagNames(m)) != 3 {
		t.Fatalf("esc in list: q %q tags %v", m.tagListQuery, tagNames(m))
	}
}
