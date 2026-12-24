package notes

import (
	"embed"
	"errors"
	"fmt"
	"strings"
)

// WelcomeID is the page the demo notes start from.
const WelcomeID = "welcome-to-katnotes"

// welcomeFS holds the demo notes, one Markdown file per page, named by id.
// The words TODAY, TOMORROW, YESTERDAY and NEXTWEEK after "due:" or "done:"
// become dates when the notes are written.
//
//go:embed welcome/*.md
var welcomeFS embed.FS

// WriteWelcome adds the demo notes that aren't there yet and returns how
// many it wrote. Pages that exist are left as they are.
func (s *Store) WriteWelcome() (int, error) {
	entries, err := welcomeFS.ReadDir("welcome")
	if err != nil {
		return 0, err
	}
	now := s.now()
	var pairs []string
	for word, days := range map[string]int{"TODAY": 0, "TOMORROW": 1, "YESTERDAY": -1, "NEXTWEEK": 7} {
		day := now.AddDate(0, 0, days).Format(JournalIDLayout)
		pairs = append(pairs, "due:"+word, "due:"+day, "done:"+word, "done:"+day)
	}
	dates := strings.NewReplacer(pairs...)
	wrote := 0
	for _, e := range entries {
		data, err := welcomeFS.ReadFile("welcome/" + e.Name())
		if err != nil {
			return wrote, err
		}
		id := strings.TrimSuffix(e.Name(), ".md")
		n := &Note{Kind: KindPage, ID: id, Path: s.Path(KindPage, id), Created: now, Updated: now}
		if err := parseNote([]byte(dates.Replace(string(data))), n); err != nil {
			return wrote, fmt.Errorf("demo note %s: %w", id, err)
		}
		err = s.writeSynced(n, true)
		if errors.Is(err, ErrExists) {
			continue
		}
		if err != nil {
			return wrote, err
		}
		wrote++
	}
	return wrote, nil
}
