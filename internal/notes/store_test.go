package notes

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

var fixed = time.Date(2026, 11, 16, 9, 30, 0, 0, time.Local)

func newStore(t *testing.T) *Store {
	t.Helper()
	s := New(t.TempDir())
	s.Now = func() time.Time { return fixed }
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Hello World":          "hello-world",
		"  Go: TUI & Wails!! ": "go-tui-wails",
		"Café notes":           "café-notes",
		"***":                  "untitled",
		"a/b\\c..d":            "a-b-c-d",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFrontmatterRoundTrip(t *testing.T) {
	src := "---\ntitle: My Note\ntags: [Go, '#ideas', go]\ncreated: 2026-01-02T03:04:05Z\nupdated: 2026-01-03\nmood: happy\nrefs:\n  - a\n  - b\n---\n# My Note\n\nbody text\n"
	var n Note
	if err := parseNote([]byte(src), &n); err != nil {
		t.Fatal(err)
	}
	if n.Title != "My Note" {
		t.Errorf("title %q", n.Title)
	}
	if strings.Join(n.Tags, ",") != "go,ideas" {
		t.Errorf("tags %v", n.Tags)
	}
	if n.Created.IsZero() || n.Updated.IsZero() {
		t.Errorf("times not parsed: %v %v", n.Created, n.Updated)
	}
	if n.Extra["mood"] != "happy" {
		t.Errorf("extra %v", n.Extra)
	}
	if n.Body != "# My Note\n\nbody text\n" {
		t.Errorf("body %q", n.Body)
	}

	out, err := encodeNote(&n)
	if err != nil {
		t.Fatal(err)
	}
	var back Note
	if err := parseNote(out, &back); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if back.Title != n.Title || back.Body != n.Body || back.Extra["mood"] != "happy" || len(back.Extra["refs"].([]any)) != 2 {
		t.Errorf("round trip mismatch:\n%s", out)
	}
	if !strings.HasPrefix(string(out), "---\ntitle: My Note\ntags: [go, ideas]\n") {
		t.Errorf("unexpected header order:\n%s", out)
	}
}

func TestNoFrontmatter(t *testing.T) {
	s := newStore(t)
	p := filepath.Join(s.Root, "pages", "plain.md")
	os.WriteFile(p, []byte("# Plain Title\n\nsome text\n"), 0o644)
	n, err := s.Get(KindPage, "plain")
	if err != nil {
		t.Fatal(err)
	}
	if n.Title != "Plain Title" || n.Snippet != "some text" {
		t.Errorf("got %+v", n)
	}
}

func TestCRUD(t *testing.T) {
	s := newStore(t)
	n, err := s.Create(KindPage, "Hello World", []string{"Idea"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if n.ID != "hello-world" || n.Path != filepath.Join(s.Root, "pages", "hello-world.md") {
		t.Errorf("got %+v", n)
	}
	if _, err := s.Create(KindPage, "hello world", nil, ""); !errors.Is(err, ErrExists) {
		t.Errorf("want ErrExists, got %v", err)
	}

	got, err := s.Get(KindPage, "hello-world")
	if err != nil {
		t.Fatal(err)
	}
	if !got.HasTag("idea") || got.Body != "# Hello World\n\n" {
		t.Errorf("got %+v", got)
	}

	got.Body += "more\n"
	s.Now = func() time.Time { return fixed.Add(time.Hour) }
	if err := s.Save(got); err != nil {
		t.Fatal(err)
	}
	again, _ := s.Get(KindPage, "hello-world")
	if !again.Updated.Equal(fixed.Add(time.Hour)) || !again.Created.Equal(fixed) {
		t.Errorf("times: created %v updated %v", again.Created, again.Updated)
	}

	r, _, err := s.Rename(KindPage, "hello-world", "Goodbye World")
	if err != nil {
		t.Fatal(err)
	}
	if r.ID != "goodbye-world" || !strings.HasPrefix(r.Body, "# Goodbye World\n") {
		t.Errorf("rename: %q %q", r.ID, r.Body)
	}
	if _, err := s.Get(KindPage, "hello-world"); !errors.Is(err, ErrNotFound) {
		t.Errorf("old file still there: %v", err)
	}

	if err := s.Delete(KindPage, "goodbye-world"); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(KindPage, "goodbye-world"); !errors.Is(err, ErrNotFound) {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}

func TestInvalidIDs(t *testing.T) {
	s := newStore(t)
	for _, id := range []string{"", "..", "../x", "a/b", ".hidden"} {
		if _, err := s.Get(KindPage, id); !errors.Is(err, ErrInvalidID) {
			t.Errorf("Get(%q): want ErrInvalidID, got %v", id, err)
		}
	}
	if _, err := s.Get(KindJournal, "not-a-date"); !errors.Is(err, ErrInvalidID) {
		t.Errorf("journal id: %v", err)
	}
}

func TestToday(t *testing.T) {
	s := newStore(t)
	s.JournalTemplate = "# {{.Weekday}} {{.Date}}\n\n"
	n, created, err := s.Today()
	if err != nil || !created {
		t.Fatal(err, created)
	}
	if n.ID != "2026-11-16" || n.Body != "# Monday 2026-11-16\n\n" {
		t.Errorf("got %+v", n)
	}
	n2, created, err := s.Today()
	if err != nil || created || n2.ID != n.ID {
		t.Errorf("second Today: %v %v %+v", err, created, n2)
	}
}

func TestJournalTemplateFrontmatter(t *testing.T) {
	s := newStore(t)
	s.JournalTemplate = "---\ntitle: ignored\ntags: [daily]\nmood: \"\"\nday: \"{{.ID}}\"\ncontains_task: false\n---\n# {{.Date}}\n\n- [ ] plan\n"
	n, err := s.Create(KindJournal, "2026-11-20", []string{"work"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if n.Title != "2026-11-20" || n.Body != "# 2026-11-20\n\n- [ ] plan\n" {
		t.Errorf("title %q body %q", n.Title, n.Body)
	}
	if strings.Join(n.Tags, ",") != "work,daily" {
		t.Errorf("tags %v", n.Tags)
	}
	got, err := s.Get(KindJournal, "2026-11-20")
	if err != nil {
		t.Fatal(err)
	}
	if got.Extra["mood"] != "" || got.Extra["day"] != "2026-11-20" || got.Extra[TaskKey] != true {
		t.Errorf("extra %v", got.Extra)
	}
	if !got.Created.Equal(fixed) {
		t.Errorf("created %v", got.Created)
	}
}

func TestJournalTemplateMissingField(t *testing.T) {
	s := newStore(t)
	s.JournalTemplate = "# {{.Date}}{{.Titel}}\n{{.Title}}\n"
	n, _, err := s.Today()
	if err != nil {
		t.Fatal(err)
	}
	if n.Body != "# 2026-11-16\n2026-11-16\n" {
		t.Errorf("body %q", n.Body)
	}
}

func TestJournalTemplateBadFrontmatter(t *testing.T) {
	s := newStore(t)
	s.JournalTemplate = "---\ntags: [unclosed\n---\n# {{.Date}}\n"
	if _, _, err := s.Today(); err == nil || !strings.Contains(err.Error(), "journal template") {
		t.Errorf("want a journal template error, got %v", err)
	}
}

func TestListSearchTags(t *testing.T) {
	s := newStore(t)
	s.Create(KindPage, "Alpha", []string{"go", "tui"}, "# Alpha\n\nBubbletea is great\n")
	s.Now = func() time.Time { return fixed.Add(time.Minute) }
	s.Create(KindPage, "Beta", []string{"go"}, "# Beta\n\nwails stuff\n")
	s.Create(KindJournal, "2026-11-01", []string{"daily"}, "met about bubbletea\n")
	s.Create(KindJournal, "2026-11-10", nil, "")

	pages, _ := s.List(KindPage, ListOpts{})
	if len(pages) != 2 || pages[0].ID != "beta" {
		t.Errorf("pages order: %v", ids(pages))
	}
	j, _ := s.List(KindJournal, ListOpts{})
	if len(j) != 2 || j[0].ID != "2026-11-10" {
		t.Errorf("journal order: %v", ids(j))
	}
	tui, _ := s.List("", ListOpts{Tag: "TUI"})
	if len(tui) != 1 || tui[0].ID != "alpha" {
		t.Errorf("tag filter: %v", ids(tui))
	}

	res, err := s.Find(FindQuery{Mode: SearchText, Text: "BUBBLETEA"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 2 || len(res[0].Lines) == 0 {
		t.Errorf("search: %+v", res)
	}
	res, _ = s.Find(FindQuery{Mode: SearchText, Text: "tui", Kind: KindPage})
	if len(res) != 1 || res[0].Note.ID != "alpha" {
		t.Errorf("tag search: %+v", res)
	}

	tags, _ := s.Tags()
	if tags["go"] != 2 || tags["daily"] != 1 || tags["tui"] != 1 {
		t.Errorf("tags %v", tags)
	}
}

func ids(ns []Note) []string {
	var out []string
	for _, n := range ns {
		out = append(out, n.ID)
	}
	return out
}

func TestHasTask(t *testing.T) {
	for body, want := range map[string]bool{
		"- [ ] a\n":                  true,
		"* [x] done\n":               true,
		"1. [X] n\n":                 true,
		"[ ] bare\n":                 true,
		"> - [ ] quoted\n":           true,
		"plain [ ] text\n":           false,
		"- [link](x)\n":              false,
		"```\n- [ ] in code\n```\n":  false,
		"~~~\n[ ] x\n~~~\n- [ ] y\n": true,
		"":                           false,
	} {
		if got := HasTask(body); got != want {
			t.Errorf("HasTask(%q) = %v, want %v", body, got, want)
		}
	}
}

func TestContainsTaskFrontmatter(t *testing.T) {
	s := newStore(t)
	n, err := s.Create(KindPage, "Shopping", nil, "- [ ] milk\n")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(n.Path)
	if !strings.Contains(string(raw), "contains_task: true\n") {
		t.Fatalf("created file missing flag:\n%s", raw)
	}

	n.Extra["mood"] = "ok" // unrelated keys must survive
	n.Body = "no tasks now\n"
	if err := s.Save(n); err != nil {
		t.Fatal(err)
	}
	raw, _ = os.ReadFile(n.Path)
	if strings.Contains(string(raw), TaskKey) || !strings.Contains(string(raw), "mood: ok") {
		t.Fatalf("after removing tasks:\n%s", raw)
	}

	got, _ := s.Get(KindPage, n.ID)
	got.Body = "- [x] milk\n"
	if err := s.Save(got); err != nil {
		t.Fatal(err)
	}
	if again, _ := s.Get(KindPage, n.ID); again.Extra[TaskKey] != true {
		t.Errorf("Extra = %v", again.Extra)
	}
}

func TestParseTasks(t *testing.T) {
	body := "intro\n- [ ] one\n  - [x] nested $5\n```\n- [ ] code\n```\n> 1. [X] quoted\n[ ] \n- [ ]\n- [link](x)\n"
	got := ParseTasks(body)
	want := []Task{
		{Line: 1, Text: "one"},
		{Line: 2, Done: true, Text: "nested $5", Indent: 2},
		{Line: 6, Done: true, Text: "quoted"},
		{Line: 7, Text: ""}, // "[ ] " with a trailing space is an empty task; "- [ ]" is not
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if !reflect.DeepEqual(got[i], want[i]) {
			t.Errorf("task %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestStoreTasksAndSetTask(t *testing.T) {
	s := newStore(t)
	a, _ := s.Create(KindPage, "A", nil, "- [x] done\n")
	b, _ := s.Create(KindPage, "B", nil, "- [ ] x\n- [ ] y\n- [x] z\n")
	if _, err := s.Create(KindPage, "None", nil, "nothing\n"); err != nil {
		t.Fatal(err)
	}
	// A file written by another tool, without the contains_task flag.
	if err := os.WriteFile(s.Path(KindPage, "old"), []byte("* [ ] legacy $1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	all, err := s.Tasks("")
	if err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, nt := range all {
		order = append(order, nt.Note.ID)
	}
	if strings.Join(order, ",") != b.ID+",old,"+a.ID {
		t.Errorf("order = %v", order)
	}
	if all[0].Open != 2 || all[0].Done != 1 {
		t.Errorf("counts = %d/%d", all[0].Open, all[0].Done)
	}

	s.NoDoneDate = true
	n, err := s.SetTask(KindPage, b.ID, 1, true)
	if err != nil {
		t.Fatal(err)
	}
	if n.Body != "- [ ] x\n- [x] y\n- [x] z\n" {
		t.Errorf("body = %q", n.Body)
	}
	n, err = s.SetTask(KindPage, "old", 0, true)
	if err != nil || n.Body != "* [x] legacy $1\n" || n.Extra[TaskKey] != true {
		t.Errorf("old = %q %v %v", n.Body, n.Extra, err)
	}
	if _, err := s.SetTask(KindPage, b.ID, 3, true); !errors.Is(err, ErrTaskMoved) {
		t.Errorf("non-task line err = %v", err)
	}
}

func TestFileLine(t *testing.T) {
	s := newStore(t)
	n, _ := s.Create(KindPage, "FL", nil, "a\n- [ ] b\n")
	raw, _ := os.ReadFile(n.Path)
	lines := strings.Split(string(raw), "\n")
	got := s.FileLine(KindPage, n.ID, 1)
	if lines[got-1] != "- [ ] b" {
		t.Errorf("FileLine = %d -> %q", got, lines[got-1])
	}
	if err := os.WriteFile(s.Path(KindPage, "plain"), []byte("x\n- [ ] y\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := s.FileLine(KindPage, "plain", 1); got != 2 {
		t.Errorf("plain FileLine = %d", got)
	}
}

func TestSyncTaskFlags(t *testing.T) {
	s := newStore(t)
	ok, _ := s.Create(KindPage, "Ok", nil, "- [ ] fine\n") // already flagged
	// Written by another tool: has a task but no flag, and no frontmatter.
	os.WriteFile(s.Path(KindPage, "legacy"), []byte("- [ ] old\n"), 0o644)
	// Stale flag: no tasks any more.
	os.WriteFile(s.Path(KindPage, "stale"), []byte("---\ntitle: Stale\nupdated: 2025-01-02T03:04:05Z\ncontains_task: true\n---\nno tasks\n"), 0o644)
	okBefore, _ := os.ReadFile(ok.Path)

	dry, err := s.SyncTaskFlags(true)
	if err != nil || len(dry) != 2 {
		t.Fatalf("dry run = %+v, %v", dry, err)
	}
	if raw, _ := os.ReadFile(s.Path(KindPage, "legacy")); string(raw) != "- [ ] old\n" {
		t.Fatal("dry run wrote a file")
	}

	got, err := s.SyncTaskFlags(false)
	if err != nil || len(got) != 2 {
		t.Fatalf("sync = %+v, %v", got, err)
	}
	if n, _ := s.Get(KindPage, "legacy"); n.Extra[TaskKey] != true {
		t.Errorf("legacy extra = %v", n.Extra)
	}
	stale, _ := s.Get(KindPage, "stale")
	if _, has := stale.Extra[TaskKey]; has {
		t.Errorf("stale still flagged: %v", stale.Extra)
	}
	if stale.Updated.Format(time.RFC3339) != "2025-01-02T03:04:05Z" {
		t.Errorf("updated changed to %v", stale.Updated)
	}
	if after, _ := os.ReadFile(ok.Path); string(after) != string(okBefore) {
		t.Error("an up-to-date note was rewritten")
	}
	if again, _ := s.SyncTaskFlags(false); len(again) != 0 {
		t.Errorf("second sync = %+v", again)
	}
}

// An edit by another program that leaves the updated: field alone still
// changes the stamp, so the GUI can see it.
func TestStampTracksFileNotUpdated(t *testing.T) {
	s := newStore(t)
	n, err := s.Create(KindPage, "Stamped", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if n.Stamp == "" || n.Stamp != s.Stamp(KindPage, n.ID) {
		t.Fatalf("create stamp %q, file %q", n.Stamp, s.Stamp(KindPage, n.ID))
	}
	body := "---\ntitle: Stamped\nupdated: 2026-01-02T03:04:05Z\n---\nfirst\n"
	if err := os.WriteFile(n.Path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := s.Get(KindPage, n.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(n.Path, []byte(strings.Replace(body, "first", "second, longer", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := s.Get(KindPage, n.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Updated.Equal(b.Updated) {
		t.Fatalf("updated: field should pin Updated: %v vs %v", a.Updated, b.Updated)
	}
	if a.Stamp == b.Stamp {
		t.Fatalf("stamp unchanged after an outside edit: %q", a.Stamp)
	}
	b.Body = "third\n"
	if err := s.Save(b); err != nil {
		t.Fatal(err)
	}
	if b.Stamp == a.Stamp || b.Stamp != s.Stamp(KindPage, n.ID) {
		t.Fatalf("save stamp %q, file %q", b.Stamp, s.Stamp(KindPage, n.ID))
	}
}

func TestNullFrontmatterValues(t *testing.T) {
	s := newStore(t)
	src := "---\ntitle:\ntags: [a, ~, b]\n---\n# From Heading\n"
	if err := os.WriteFile(s.Path(KindPage, "x"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	n, err := s.Get(KindPage, "x")
	if err != nil {
		t.Fatal(err)
	}
	if n.Title != "From Heading" {
		t.Errorf("title = %q, want the heading", n.Title)
	}
	if !reflect.DeepEqual(n.Tags, []string{"a", "b"}) {
		t.Errorf("tags = %q, want [a b]", n.Tags)
	}
}

func TestHasTagTrims(t *testing.T) {
	n := &Note{Tags: []string{"work"}}
	for _, q := range []string{"work", " #Work ", "WORK"} {
		if !n.HasTag(q) {
			t.Errorf("HasTag(%q) = false", q)
		}
	}
	if n.HasTag("") || n.HasTag("#") {
		t.Error("an empty tag matched")
	}
}

func TestPlaceNewNeverOverwrites(t *testing.T) {
	// A file that appears after write's early check (another app creating
	// the same note) must survive the final move.
	dir := t.TempDir()
	path := filepath.Join(dir, "race.md")
	tmp := filepath.Join(dir, ".katnotes-1.tmp")
	os.WriteFile(path, []byte("theirs\n"), 0o644)
	os.WriteFile(tmp, []byte("mine\n"), 0o644)
	if err := placeNew(tmp, path); !errors.Is(err, os.ErrExist) {
		t.Fatalf("err = %v, want ErrExist", err)
	}
	if b, _ := os.ReadFile(path); string(b) != "theirs\n" {
		t.Errorf("file was overwritten: %q", b)
	}
	os.Remove(path)
	if err := placeNew(tmp, path); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path); string(b) != "mine\n" {
		t.Errorf("new file = %q", b)
	}
}

// An unreadable created: or updated: must not be written twice on save
// (once from the field, once from Extra), which yaml then rejects with
// "mapping key already defined".
func TestSaveUnreadableDatesNoDuplicateKeys(t *testing.T) {
	s := newStore(t)
	n, err := s.Create(KindPage, "Dates", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	src := "---\ntitle: Dates\ncreated: sometime last spring\nupdated: [2026]\n---\nbody\n"
	if err := os.WriteFile(n.Path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	n, err = s.Get(KindPage, n.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Save(n); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(KindPage, n.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Problem != "" {
		t.Fatalf("saved note doesn't parse: %s", got.Problem)
	}
	data, _ := os.ReadFile(n.Path)
	for _, k := range []string{"created:", "updated:"} {
		if c := strings.Count(string(data), "\n"+k); c != 1 {
			t.Errorf("%s written %d times:\n%s", k, c, data)
		}
	}
}

func TestToTimeNoZone(t *testing.T) {
	var n Note
	if err := parseNote([]byte("---\ncreated: 2026-01-02T03:04:05\nupdated: 2026-01-02T03:04:05.5\n---\n"), &n); err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 1, 2, 3, 4, 5, 0, time.Local)
	if !n.Created.Equal(want) {
		t.Errorf("created %v, want %v", n.Created, want)
	}
	if n.Updated.IsZero() || len(n.Extra) != 0 {
		t.Errorf("updated %v, extra %v", n.Updated, n.Extra)
	}
}
