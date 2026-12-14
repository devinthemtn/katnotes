package notes

import (
	"regexp"
	"strings"
	"time"
)

// Cleaning finds notes nobody wrote in: what's left of them is only what
// KatNotes put there when it created them. Frontmatter and blank lines don't
// count, and neither does the "# Title" heading or the text of the journal
// template (journal entries) or of a page template (pages).

// ParseCleanScope reads which notes to clean: "all" (or "") is every kind,
// otherwise a kind as ParseKind accepts it ("journal", "pages", …).
func ParseCleanScope(s string) (Kind, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "all":
		return "", nil
	}
	return ParseKind(s)
}

// clockMark stands in for .Time when a template is rendered for matching:
// the clock time a note was created at isn't known.
const clockMark = "KATNOTESCLOCKMARK"

// emptyMatcher decides whether notes are empty. It reads the page templates
// once for all the notes it checks.
type emptyMatcher struct {
	s     *Store
	pages []string // page template sources
}

func (s *Store) emptyMatcher() *emptyMatcher {
	m := &emptyMatcher{s: s}
	if s.TemplatesDir != "" {
		for _, name := range ListTemplates(s.TemplatesDir) {
			if src, err := ReadTemplate(s.TemplatesDir, name); err == nil {
				m.pages = append(m.pages, src)
			}
		}
	}
	return m
}

// IsEmptyNote reports whether n has nothing in it that a person wrote: its
// body, past the frontmatter and blank lines, is nothing, only the "# Title"
// heading, or still exactly what its template produced. A note whose
// frontmatter couldn't be read is never empty.
func (s *Store) IsEmptyNote(n *Note) bool { return s.emptyMatcher().empty(n) }

func (m *emptyMatcher) empty(n *Note) bool {
	if n.Problem != "" {
		return false
	}
	lines := contentLines(n.Body)
	if len(lines) == 0 || len(lines) == 1 && lines[0] == "# "+strings.TrimSpace(n.Title) {
		return true
	}
	switch n.Kind {
	case KindJournal:
		d, err := time.ParseInLocation(JournalIDLayout, n.ID, time.Local)
		if err != nil {
			return false
		}
		out, err := m.s.renderJournalAt(d, clockMark)
		return err == nil && matchesTemplate(lines, out)
	case KindPage:
		d := n.Created.Local()
		for _, src := range m.pages {
			out, err := m.s.renderTemplate(src, n.Title, d, clockMark)
			if err == nil && matchesTemplate(lines, out) {
				return true
			}
		}
	}
	return false
}

// contentLines returns body's lines with trailing space trimmed and blank
// lines left out.
func contentLines(body string) []string {
	var out []string
	for _, l := range strings.Split(body, "\n") {
		if l = strings.TrimRight(l, " \t\r"); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// matchesTemplate reports whether lines are the body of rendered (a
// template's output, frontmatter and all). A line holding clockMark matches
// any clock time in its place.
func matchesTemplate(lines []string, rendered string) bool {
	var t Note
	if err := parseNote([]byte(rendered), &t); err != nil {
		return false
	}
	want := contentLines(t.Body)
	if len(want) != len(lines) {
		return false
	}
	for i, w := range want {
		if !strings.Contains(w, clockMark) {
			if w != lines[i] {
				return false
			}
			continue
		}
		parts := strings.Split(w, clockMark)
		for j := range parts {
			parts[j] = regexp.QuoteMeta(parts[j])
		}
		re, err := regexp.Compile(`^` + strings.Join(parts, `\d{1,2}:\d{2}`) + `$`)
		if err != nil || !re.MatchString(lines[i]) {
			return false
		}
	}
	return true
}

// EmptyNotes lists the notes of kind ("" for every kind) that IsEmptyNote
// calls empty, in List's order. Today's journal entry is left out: it was
// most likely just opened to be written in.
func (s *Store) EmptyNotes(kind Kind) ([]Note, error) {
	list, err := s.List(kind, ListOpts{})
	if err != nil {
		return nil, err
	}
	m := s.emptyMatcher()
	today := s.now().Format(JournalIDLayout)
	out := []Note{}
	for i := range list {
		n := &list[i]
		if n.Kind == KindJournal && n.ID == today {
			continue
		}
		if m.empty(n) {
			out = append(out, *n)
		}
	}
	return out, nil
}
