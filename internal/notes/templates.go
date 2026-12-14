package notes

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"text/template"
	"time"
)

// Page templates are Markdown files, <dir>/<name>.md, used by "new from
// <name> <title>". They are Go text/templates with .Title, .Date (in the
// store's DateFormat), .ID (today as YYYY-MM-DD), .Weekday and .Time, and may
// start with frontmatter: its tags and other fields are copied to the new
// page (title, created and updated are always the new page's own).

// TemplatesDirName is the templates folder inside the config directory.
const TemplatesDirName = "templates"

var validTemplate = regexp.MustCompile(`^[\pL\pN_-]+$`)

// DefaultTemplate is a page template KatNotes ships.
type DefaultTemplate struct {
	Name string
	Src  string
}

// DefaultTemplates are written to the templates folder on startup by
// WriteDefaultTemplates. Append new ones at the end: each is written once.
var DefaultTemplates = []DefaultTemplate{
	{"meeting", `---
tags: [meeting]
---
# {{.Title}}

{{.Weekday}} {{.Date}} · {{.Time}}

## Attendees

## Notes

## Actions

`},
	{"daily", `---
tags: [daily]
---
# {{.Title}}

{{.Weekday}} {{.Date}}
{{- if eq .Weekday "Monday"}}

**This week's priorities:** 
{{- end}}

## Top 3

- [ ] 
- [ ] 
- [ ] 

## Schedule

- 08:00 
- 10:00 
- 12:00 
- 14:00 
- 16:00 
- 18:00 

## Tasks

- [ ] 

## Notes

## End of day

- Went well: 
- Carry over: 
- Tomorrow: 
`},
	{"weekly", `---
tags: [weekly]
week_of: "{{.ID}}"
---
# {{.Title}}

Week of {{.Date}}

## Wins

## Didn't go well

## Lessons

## Next week's focus

- [ ] 

## Notes
`},
	{"project", `---
tags: [project]
status: active
started: "{{.ID}}"
---
# {{.Title}}

## Goal

## Next steps

- [ ] 

## Log

- {{.Date}}: started
`},
	{"learning", `---
tags: [learning]
status: active
started: "{{.ID}}"
---
# {{.Title}}

Started {{.Date}} · Status: active

## 1. Core question & why it matters

- **Central question:** 
- **Real-world hook:** 
- **Scope boundary (leaving out for now):** 

## 2. Ignorance log

- [ ] 
- [ ] 
- [ ] 

## 3. Source diet

- **Primary sources (1–2):** 
- **Stop rule:** drop a source after 20 min if it doesn't answer a live question

## 4. Build & recall loops

- **After each session:** close notes, write a 150-word summary or diagram from memory
- **Concrete artifact:** 

## 5. Reality check

- **How I'll test it works:** 

## 6. Session log

- {{.Date}} — question: — clicked/broke: — next step: 
`},
}

// defaultsMarker, in the templates folder, lists the defaults already
// written once, so a default the user deletes isn't written again.
const defaultsMarker = ".defaults"

// WriteDefaultTemplates writes each of DefaultTemplates to dir that hasn't
// been written there before. A file already in the way is left alone.
func WriteDefaultTemplates(dir string) error {
	if dir == "" {
		return errors.New("no templates folder")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	marker := filepath.Join(dir, defaultsMarker)
	done := map[string]bool{}
	if data, err := os.ReadFile(marker); err == nil {
		for _, l := range strings.Split(string(data), "\n") {
			if l = strings.TrimSpace(l); l != "" {
				done[l] = true
			}
		}
	}
	var added []string
	for _, t := range DefaultTemplates {
		if done[t.Name] {
			continue
		}
		p := filepath.Join(dir, t.Name+".md")
		if _, err := os.Stat(p); errors.Is(err, os.ErrNotExist) {
			if err := os.WriteFile(p, []byte(t.Src), 0o644); err != nil {
				return err
			}
		}
		added = append(added, t.Name)
	}
	if len(added) == 0 {
		return nil
	}
	f, err := os.OpenFile(marker, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(strings.Join(added, "\n") + "\n")
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// TemplateRef reports whether a journal_template value is a reference to a
// page template, "@name", and returns the name.
func TemplateRef(src string) (string, bool) {
	s := strings.TrimSpace(src)
	if !strings.HasPrefix(s, "@") || !validTemplate.MatchString(s[1:]) {
		return "", false
	}
	return s[1:], true
}

// ListTemplates returns the template names in dir, sorted. A missing dir
// has none.
func ListTemplates(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []string{}
	}
	out := []string{}
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".md")
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") && validTemplate.MatchString(name) {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// ReadTemplate returns the source of template name in dir.
func ReadTemplate(dir, name string) (string, error) {
	if !validTemplate.MatchString(name) {
		return "", fmt.Errorf("template %q: invalid name", name)
	}
	data, err := os.ReadFile(filepath.Join(dir, name+".md"))
	if errors.Is(err, os.ErrNotExist) {
		have := ListTemplates(dir)
		if len(have) == 0 {
			return "", fmt.Errorf("no template %q: add Markdown files to %s", name, dir)
		}
		return "", fmt.Errorf("no template %q (have: %s)", name, strings.Join(have, ", "))
	}
	return string(data), err
}

// renderTemplate executes a page or journal template source: .Title is
// title, .Date (in the store's DateFormat), .ID and .Weekday are day d, and
// .Time is clock. missingkey=zero: a misspelled field renders empty.
func (s *Store) renderTemplate(src, title string, d time.Time, clock string) (string, error) {
	tmpl, err := template.New("note").Option("missingkey=zero").Parse(src)
	if err != nil {
		return "", err
	}
	layout := s.dateLayout()
	var buf bytes.Buffer
	err = tmpl.Execute(&buf, map[string]string{
		"Title":   title,
		"Date":    d.Format(layout),
		"ID":      d.Format(JournalIDLayout),
		"Weekday": d.Weekday().String(),
		"Time":    clock,
	})
	return buf.String(), err
}

// CreateFromTemplate creates a page titled title from template source src.
func (s *Store) CreateFromTemplate(title, src string, tags []string) (*Note, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, fmt.Errorf("%w: a page needs a title", ErrInvalidID)
	}
	now := s.now()
	out, err := s.renderTemplate(src, title, now, now.Format("15:04"))
	if err != nil {
		return nil, fmt.Errorf("template: %w", err)
	}
	var t Note
	if err := parseNote([]byte(out), &t); err != nil {
		return nil, fmt.Errorf("template: %w", err)
	}
	body := t.Body
	if strings.TrimSpace(body) == "" {
		body = "# " + title + "\n\n"
	}
	n, err := s.Create(KindPage, title, append(t.Tags, tags...), body)
	if err != nil {
		return nil, err
	}
	delete(t.Extra, TaskKey) // these follow the body, set on save
	delete(t.Extra, TodoLinkKey)
	if len(t.Extra) > 0 {
		for k, v := range t.Extra {
			n.extra()[k] = v
		}
		if err := s.Save(n); err != nil {
			return nil, err
		}
	}
	return n, nil
}
