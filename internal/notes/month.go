package notes

import (
	"regexp"
	"strings"
	"time"
)

// The month view (:month in both apps): the journal as a calendar, with what
// each day holds and the tasks due on it.

// MonthIDLayout is the layout of a month's name, e.g. "2026-12".
const MonthIDLayout = "2006-01"

const (
	excerptLines = 4
	excerptWidth = 120 // runes per line
)

// Month is a calendar month of the journal.
type Month struct {
	Month string     `json:"month"` // YYYY-MM
	Today string     `json:"today"` // YYYY-MM-DD
	First int        `json:"first"` // weekday of the 1st, 0 = Sunday
	Days  []MonthDay `json:"days"`  // every day of the month, in order
}

// MonthDay is one day of a Month.
type MonthDay struct {
	Date    string    `json:"date"`    // YYYY-MM-DD, also the journal entry's id
	Note    *Note     `json:"note"`    // the day's entry, or nil
	Excerpt []string  `json:"excerpt"` // the entry's first lines, as plain text
	Empty   bool      `json:"empty"`   // the entry holds only what its template wrote
	Due     []TaskRef `json:"due"`     // tasks from any note due that day, done ones too
}

// Month returns the calendar of one month.
func (s *Store) Month(year int, month time.Month) (*Month, error) {
	now := s.now()
	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	m := &Month{
		Month: first.Format(MonthIDLayout),
		Today: now.Format(JournalIDLayout),
		First: int(first.Weekday()),
		Days:  []MonthDay{},
	}
	at := map[string]int{}
	for d := first; d.Month() == first.Month(); d = d.AddDate(0, 0, 1) {
		id := d.Format(JournalIDLayout)
		at[id] = len(m.Days)
		m.Days = append(m.Days, MonthDay{Date: id, Excerpt: []string{}, Due: []TaskRef{}})
	}

	ns, err := s.List("", ListOpts{})
	if err != nil {
		return nil, err
	}
	empty := s.emptyMatcher()
	for i := range ns {
		n := &ns[i]
		if n.Kind == KindJournal {
			if j, ok := at[n.ID]; ok {
				day := &m.Days[j]
				day.Note = n
				if day.Empty = empty.empty(n); !day.Empty {
					day.Excerpt = excerpt(n.Body)
				}
			}
		}
		for _, t := range n.tasks() {
			if j, ok := at[t.Meta[MetaDue]]; ok {
				m.Days[j].Due = append(m.Days[j].Due, TaskRef{Note: *n, Task: t})
			}
		}
	}
	for i := range m.Days {
		SortTasks(m.Days[i].Due)
	}
	return m, nil
}

var (
	headingLine = regexp.MustCompile(`^#{1,6}(\s|$)`)
	plainMarks  = strings.NewReplacer("**", "", "{{", "", "}}", "", "`", "")
)

// excerpt is the first lines of body worth showing in a small space: no
// headings, rules, fences or empty items, and without the Markdown marks.
func excerpt(body string) []string {
	out := []string{}
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if headingLine.MatchString(line) || strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~") ||
			strings.Trim(line, "-*_>[] ") == "" {
			continue
		}
		if t := taskLine.FindStringSubmatch(line); t != nil {
			text, _ := ParseMeta(strings.TrimSpace(t[3]))
			box := "☐ "
			if t[2] != " " {
				box = "☑ "
			}
			line = box + text
		}
		line = plainMarks.Replace(PlainLinks(line))
		if r := []rune(line); len(r) > excerptWidth {
			line = string(r[:excerptWidth-1]) + "…"
		}
		if out = append(out, line); len(out) == excerptLines {
			break
		}
	}
	return out
}
