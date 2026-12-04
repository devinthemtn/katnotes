# Templates in KatNotes

Templates fill in a new note for you. There are two kinds:

| Kind | Used when | Lives in |
|---|---|---|
| **Page templates** | you create a page and pick a template | one `.md` file each, in `<config>/templates/` |
| **The journal template** | any new journal day is created | the `journal_template` option in `config.toml` |

`<config>` is the KatNotes config folder: usually `~/.config/katnotes` on Linux, `~/Library/Application Support/katnotes` on macOS, and `%AppData%\katnotes` on Windows (or whatever `KATNOTES_CONFIG_DIR` points to).

Both kinds use [Go templates](https://pkg.go.dev/text/template): plain text with fields like `{{.Title}}` that KatNotes replaces when the note is created.

## Page templates

### Making one

Each Markdown file in `<config>/templates/` is a template, named after the file: `meeting.md` is the template `meeting`. Names may use letters, digits, `_` and `-`.

### The built-in templates

When the TUI or GUI starts (or `katnotes new --template` runs), KatNotes writes these into the templates folder:

| Template | What it gives you |
|---|---|
| `daily` | a daily planner: Top 3, a schedule, tasks, notes and an end-of-day review. On Mondays it adds a line for the week's priorities. Tagged `daily`. |
| `weekly` | a weekly review: wins, what didn't go well, lessons, next week's focus. Tagged `weekly`, with `week_of` set. |
| `project` | goal, next steps and a log. Tagged `project`, with `status: active` and `started` set. |
| `meeting` | attendees, notes and actions. Tagged `meeting`. |
| `learning` | a learning plan: core question, ignorance log, source diet, build & recall loops, a reality check and a session log. Tagged `learning`, with `status: active` and `started` set. |

They're ordinary files, so edit them however you like. Each one is written **once**. KatNotes notes which ones it has written in `templates/.defaults`, so a template you delete stays deleted, and a file of your own with the same name is never overwritten. New built-in templates in later versions are added the same way. To get a deleted one back, remove its name from `.defaults`.

New and edited templates are picked up right away, with no reload needed.

### Using one

| Where | How |
|---|---|
| Command window (TUI `:`, GUI Ctrl+Shift+P) | `new from meeting Weekly sync` (Tab completes template names) |
| GUI | Ctrl+N, then choose it from the **Template** list in the new-page dialog |
| CLI | `katnotes new --template meeting "Weekly sync"` (add `-t a,b` for extra tags) |

To have journal days start from a page template, such as the daily planner, see [Using a page template for journal days](#using-a-page-template-for-journal-days).

### Fields

| Field | Value | Example |
|---|---|---|
| `{{.Title}}` | the title you gave the new page | `Weekly sync` |
| `{{.Date}}` | today, in your `date_format` | `2026-11-20`, or `Friday 20 November 2026` |
| `{{.ID}}` | today as `YYYY-MM-DD`, whatever your `date_format` | `2026-11-20` |
| `{{.Weekday}}` | today's day of the week, in English | `Friday` |
| `{{.Time}}` | the current time, 24-hour | `09:05` |

A misspelled field such as `{{.Titel}}` comes out empty.

### Frontmatter

A template can start with frontmatter. Everything in it is copied to the new page, with a few exceptions:

- **`tags`** are added to the page, along with any tags you typed when creating it.
- **`title`, `created` and `updated`** are ignored. The page always gets your title and the current time.
- **`contains_task`** is ignored. KatNotes sets it on save, based on whether the body has tasks.
- **Any other key** (`status`, `project`, `due`…) is copied as is.

Fields work in frontmatter too:

```markdown
---
tags: [meeting]
status: draft
meeting_date: "{{.ID}}"
---
```

**Quote dates in frontmatter.** An unquoted `meeting_date: {{.ID}}` is read as a timestamp and saved as `2026-11-20T00:00:00Z`. Writing `"{{.ID}}"` keeps it as `2026-11-20`.

### The body

The body is everything after the frontmatter. It's written to the new page exactly as rendered, so it's usually a good idea to start with `# {{.Title}}`. If the body is empty, for example in a template that only sets tags, the page gets `# <title>` as usual.

Tasks in a template work like tasks anywhere else, so a checklist template is just a list of tasks:

```markdown
- [ ] Book the room
- [ ] Send the agenda {due:fri}
```

## The journal template

Every new journal day starts from `journal_template`. This applies however the day gets created: `J` / Ctrl+J, `katnotes today`, `katnotes todo`, opening a day from a link, and so on. The default is just a heading:

```toml
journal_template = "# {{.Date}}\n\n"
```

### Fields

| Field | Value |
|---|---|
| `{{.Date}}` | the journal day, in your `date_format` |
| `{{.ID}}` | the journal day as `YYYY-MM-DD` |
| `{{.Weekday}}` | the journal day's day of the week, in English |
| `{{.Time}}` | the time the entry was created, 24-hour |

The date fields describe the **journal day**, not today. Opening next Monday's entry gives `Monday` and next Monday's date.

`{{.Title}}` is the day's title, which is its date: the same as `{{.Date}}`. A misspelled field comes out empty, as in page templates.

### Setting it

Pick whichever is easiest:

- **GUI:** Settings → **Journal template** (a multi-line box).
- **CLI:** `katnotes config set journal_template "# {{.Date}}\n\n## Today\n\n"`. Write `\n` for each new line.
- **By hand:** `katnotes config edit`. TOML's triple quotes let you write it over several lines:

  ```toml
  journal_template = """
  # {{.Weekday}} {{.Date}}

  ## Plan

  - [ ] 

  ## Log

  """
  ```

  A newline straight after the opening `"""` is dropped, so this starts with the heading. In the GUI, run `:reload` after editing the file.

### Using a page template for journal days

Set `journal_template` to `@` and a template's name to have every new day start from that page template instead:

```sh
katnotes config set journal_template @daily
```

In the GUI, pick it from the list under Settings → **Journal template**. The template is read each time a day is created, so edits to `templates/daily.md` apply to the next new day. It gets the journal fields above, so its `{{.Title}}` heading becomes the date. Its frontmatter is handled as described below.

### Frontmatter

A journal template can start with frontmatter, and it's handled the same way as in page templates. `tags` are added to the day, `title`, `created`, `updated` and `contains_task` are ignored, and any other key is copied. Quote dates here too:

```toml
journal_template = """
---
tags: [daily]
mood: ""
week_of: "{{.ID}}"
---
# {{.Weekday}} {{.Date}}

"""
```

Templates apply only when a note is **created**. Editing a template doesn't change notes made from it earlier.

## Going further with Go templates

The fields cover most uses, but Go templates can also make choices. These work in both kinds of template.

**Something only on certain days:**

```
# {{.Weekday}} {{.Date}}
{{if eq .Weekday "Monday"}}
## Plan for the week
{{end}}
{{- if or (eq .Weekday "Saturday") (eq .Weekday "Sunday")}}
Weekend — no standup.
{{end}}
```

**Trimming blank lines.** A `-` inside the braces removes the whitespace and newlines on that side: `{{- …}}` trims before, and `{{… -}}` trims after. Use it to stop `{{if}}` / `{{end}}` lines from leaving gaps in the note.

**Comments** that don't appear in the note:

```
{{/* Remember to fill in the attendees */}}
```

**Shortening and formatting** with `printf`:

```
{{printf "%.3s" .Weekday}}        → Fri
{{printf "Week of %s" .Date}}     → Week of 2026-11-20
```

**Literal braces.** To get `{{` into the note itself, write `{{"{{"}}`.

There's no date arithmetic (such as "next Friday"), and fields can't come from outside the template. For those, write a [Lua `:` command](lua-scripting.md) that creates the note.

## Troubleshooting

| Problem | Cause |
|---|---|
| `template: … unexpected …` when creating | a `{{` without a matching `}}`, or an `{{if}}` with no `{{end}}` |
| `no template "x" (have: …)` | the file isn't `<config>/templates/x.md`, or its name uses characters other than letters, digits, `_` and `-`. A `journal template:` prefix means `journal_template = "@x"` names it. |
| a date in frontmatter shows up as `…T00:00:00Z` | put the value in quotes: `"{{.ID}}"` |
| a field comes out empty | it's misspelled |
| `journal template: frontmatter: …` | the frontmatter at the top of `journal_template` isn't valid YAML |

## Examples

### Book notes

`templates/book.md`:

```markdown
---
tags: [book, reading]
author: ""
rating: ""
---
# {{.Title}}

Started {{.Weekday}} {{.Date}}.

## Summary

## Quotes

## Thoughts
```

### Daily journal with a weekly review

The built-in `daily` template (`journal_template = "@daily"`) covers most daily planning. To add a weekly review to it on Fridays, put this near the end of `templates/daily.md`:

```markdown
{{- if eq .Weekday "Friday"}}

## Weekly review

- What went well?
- What didn't?
- Next week's focus:
{{- end}}
```
