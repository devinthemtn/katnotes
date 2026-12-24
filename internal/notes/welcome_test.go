package notes

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestWriteWelcome(t *testing.T) {
	s := New(t.TempDir())
	s.Now = func() time.Time { return time.Date(2026, 12, 31, 9, 0, 0, 0, time.Local) }
	wrote, err := s.WriteWelcome()
	if err != nil || wrote != 4 {
		t.Fatalf("wrote %d: %v", wrote, err)
	}
	list, err := s.List(KindPage, ListOpts{})
	if err != nil || len(list) != 4 {
		t.Fatalf("%d notes: %v", len(list), err)
	}
	if list[0].ID != WelcomeID || !list[0].Pinned() {
		t.Errorf("first note is %s", list[0].ID)
	}
	for _, n := range list {
		if n.Problem != "" || !n.HasTag("demo") {
			t.Errorf("%s: problem %q, tags %v", n.ID, n.Problem, n.Tags)
		}
		// Renaming and links rely on a page's id being its title's slug.
		if Slugify(n.Title) != n.ID || !strings.HasPrefix(n.Body, "# "+n.Title+"\n") {
			t.Errorf("%s: title %q doesn't fit its id or heading", n.ID, n.Title)
		}
		links, err := s.Links(n.Kind, n.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range links {
			if !l.Exists && l.ID != "a-page-to-create" {
				t.Errorf("%s links to missing %s", n.ID, l.ID)
			}
		}
	}

	n, err := s.Get(KindPage, "demo-tasks")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"{due:2026-12-31}", "{due:2027-01-01 pri:high}", "{due:2026-12-30}", "{due:2027-01-07 ", "{done:2026-12-31}"} {
		if !strings.Contains(n.Body, want) {
			t.Errorf("demo-tasks lacks %s", want)
		}
	}
	if n.Extra[TaskKey] != true {
		t.Error("contains_task not set")
	}

	// Again: an edited note is kept, only the deleted one comes back.
	n.Body = "mine\n"
	if err := s.Save(n); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(s.Path(KindPage, "demo-writing")); err != nil {
		t.Fatal(err)
	}
	if wrote, err := s.WriteWelcome(); err != nil || wrote != 1 {
		t.Fatalf("second run wrote %d: %v", wrote, err)
	}
	if n, _ := s.Get(KindPage, "demo-tasks"); n.Body != "mine\n" {
		t.Errorf("edited note overwritten: %q", n.Body)
	}
}
