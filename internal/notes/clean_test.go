package notes

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func noteKeys(ns []Note) []string {
	out := []string{}
	for i := range ns {
		out = append(out, ns[i].Key())
	}
	return out
}

func appendBody(t *testing.T, s *Store, n *Note, text string) {
	t.Helper()
	got, err := s.Get(n.Kind, n.ID)
	if err != nil {
		t.Fatal(err)
	}
	got.Body += text
	if err := s.Save(got); err != nil {
		t.Fatal(err)
	}
}

func TestEmptyNotes(t *testing.T) {
	s := newStore(t)
	s.TemplatesDir = t.TempDir()
	if err := WriteDefaultTemplates(s.TemplatesDir); err != nil {
		t.Fatal(err)
	}
	// Journals use a template with a clock time and placeholders.
	s.JournalTemplate = "# {{.Date}}\n\n{{.Weekday}} · {{.Time}}\n\n## Tasks\n\n- [ ] \n"

	page := func(title, body string) *Note {
		n, err := s.Create(KindPage, title, nil, body)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	page("Blank", "")                        // "# Blank" only
	page("Nothing", "\n\n")                  // whitespace
	page("Written", "# Written\n\nhello\n")  // user text
	page("Headed", "# Headed\n\n## Ideas\n") // a heading the user added
	pinned := page("Pinned", "")             // frontmatter doesn't count
	if _, err := s.CreateFromTemplate("Standup", mustTemplate(t, s, "meeting"), nil); err != nil {
		t.Fatal(err)
	}
	filled, err := s.CreateFromTemplate("Retro", mustTemplate(t, s, "meeting"), nil)
	if err != nil {
		t.Fatal(err)
	}
	appendBody(t, s, filled, "- Sam\n")
	got, _ := s.Get(KindPage, pinned.ID)
	got.Tags = []string{"x"}
	got.extra()[PinnedKey] = true
	if err := s.Save(got); err != nil {
		t.Fatal(err)
	}

	// Created at another clock time than the one cleaning runs at.
	s.Now = func() time.Time { return fixed.Add(-3 * 24 * time.Hour).Add(-77 * time.Minute) }
	old, _, err := s.Journal(fixed.AddDate(0, 0, -3))
	if err != nil {
		t.Fatal(err)
	}
	used, _, err := s.Journal(fixed.AddDate(0, 0, -2))
	if err != nil {
		t.Fatal(err)
	}
	used.Body = strings.Replace(used.Body, "- [ ] ", "- [ ] call Sam", 1)
	if err := s.Save(used); err != nil {
		t.Fatal(err)
	}
	s.Now = func() time.Time { return fixed }
	if _, _, err := s.Today(); err != nil { // kept: about to be written in
		t.Fatal(err)
	}

	// Broken frontmatter is never empty.
	if err := os.WriteFile(s.Path(KindPage, "broken"), []byte("---\ntitle: [\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	all, err := s.EmptyNotes("")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"page/blank", "page/nothing", "page/pinned", "page/standup", "journal/" + old.ID}
	slices.Sort(want)
	gotKeys := noteKeys(all)
	slices.Sort(gotKeys)
	if !slices.Equal(gotKeys, want) {
		t.Errorf("EmptyNotes(all) = %v, want %v", gotKeys, want)
	}

	js, _ := s.EmptyNotes(KindJournal)
	if k := noteKeys(js); !slices.Equal(k, []string{"journal/" + old.ID}) {
		t.Errorf("EmptyNotes(journal) = %v", k)
	}
	ps, _ := s.EmptyNotes(KindPage)
	if len(ps) != 4 {
		t.Errorf("EmptyNotes(page) = %v", noteKeys(ps))
	}
}

func mustTemplate(t *testing.T, s *Store, name string) string {
	t.Helper()
	src, err := ReadTemplate(s.TemplatesDir, name)
	if err != nil {
		t.Fatal(err)
	}
	return src
}

func TestEmptyNotesJournalTemplateRef(t *testing.T) {
	s := newStore(t)
	s.TemplatesDir = t.TempDir()
	if err := WriteDefaultTemplates(s.TemplatesDir); err != nil {
		t.Fatal(err)
	}
	s.JournalTemplate = "@daily"
	n, _, err := s.Journal(fixed.AddDate(0, 0, -8)) // a Monday: the template adds a line
	if err != nil {
		t.Fatal(err)
	}
	if !s.IsEmptyNote(n) {
		t.Errorf("untouched @daily journal not empty:\n%s", n.Body)
	}
	appendBody(t, s, n, "went for a walk\n")
	n, _ = s.Get(KindJournal, n.ID)
	if s.IsEmptyNote(n) {
		t.Error("written-in journal counted as empty")
	}
}

func TestParseCleanScope(t *testing.T) {
	for in, want := range map[string]Kind{"all": "", "": "", "journal": KindJournal, "pages": KindPage, "Page": KindPage} {
		if got, err := ParseCleanScope(in); err != nil || got != want {
			t.Errorf("ParseCleanScope(%q) = %q, %v", in, got, err)
		}
	}
	if _, err := ParseCleanScope("tags"); err == nil {
		t.Error("ParseCleanScope(tags) gave no error")
	}
}
