package notes

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestMonth(t *testing.T) {
	s := newStore(t)
	s.JournalTemplate = "# {{.Date}}\n\n## Tasks\n\n- [ ] \n"
	s.Create(KindJournal, "2026-11-01", []string{"daily"}, "# Day\n\nwrote [Plan](../pages/plan.md)\n- [ ] call {due:2026-11-30 pri:high}\n")
	s.Create(KindJournal, "2026-10-31", nil, "other month\n")
	if _, _, err := s.Journal(fixed); err != nil { // untouched template
		t.Fatal(err)
	}
	s.Create(KindPage, "Plan", nil, "- [x] low {due:2026-11-30}\n- [ ] later {due:2026-12-01}\n- [ ] undated\n")

	m, err := s.Month(2026, time.November)
	if err != nil {
		t.Fatal(err)
	}
	if m.Month != "2026-11" || m.Today != "2026-11-16" || m.First != 0 || len(m.Days) != 30 {
		t.Fatalf("month = %s %s %d %d", m.Month, m.Today, m.First, len(m.Days))
	}
	d := m.Days[0]
	if d.Date != "2026-11-01" || d.Note == nil || d.Empty || !reflect.DeepEqual(d.Excerpt, []string{"wrote Plan", "☐ call"}) {
		t.Errorf("day 1 = %+v", d)
	}
	if d := m.Days[15]; d.Note == nil || !d.Empty || len(d.Excerpt) != 0 {
		t.Errorf("template-only day = %+v", d)
	}
	due := m.Days[29].Due
	if len(due) != 2 || due[0].Task.Text != "call" || due[1].Task.Text != "low" || m.Days[29].Note != nil {
		t.Errorf("due on the 30th = %+v", due)
	}
	for i, d := range m.Days {
		if (d.Note != nil) != (i == 0 || i == 15) {
			t.Errorf("entry on %s: %v", d.Date, d.Note)
		}
	}

	if m, _ := s.Month(2028, time.February); len(m.Days) != 29 || m.First != 2 {
		t.Errorf("leap February: %d days from %d", len(m.Days), m.First)
	}
}

func TestExcerpt(t *testing.T) {
	got := excerpt("# T\n\n---\n- [ ]\n```\ncode\n```\n**b** {{h}}\n" + strings.Repeat("x", 200) + "\n#tag\nfifth\n")
	want := []string{"code", "b h", strings.Repeat("x", 119) + "…", "#tag"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("excerpt = %q", got)
	}
}
