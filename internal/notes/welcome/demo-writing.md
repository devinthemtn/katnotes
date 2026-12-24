---
title: "Demo: Writing"
tags: [demo, writing]
status: example
---
# Demo: Writing

Notes are Markdown: **bold**, *italic*, ~~struck out~~, `code` and [web links](https://commonmark.org/help/). Look at this note in the editor to see how each part is typed.

## Highlights and @tags

Put double braces around text to {{make it stand out}}. A word starting with @, like @home or @errands, is a small inline tag; in the desktop app, click one to search for it.

## Callouts

> [!NOTE]
> A quote whose first line is `[!NOTE]` becomes a callout.

> [!WARNING] Your own title
> Text after the marker replaces the title. The types are NOTE, TIP, IMPORTANT, WARNING and CAUTION, and you can add your own in the config.

## Lists, code and tables

- Lists can be
  - nested

```go
fmt.Println("code blocks work too")
```

| Tables | work |
|---|---|
| as | well |

## Quicker typing in the desktop app

- `/` opens a menu: `/todo`, `/today`, `/callout`, `/image` and more
- Right-click selected text to format it
- Paste a screenshot, or drop an image file, straight into the editor

In the terminal app, `:image` adds a picture to the selected note.

## Templates

`:new from meeting Weekly sync` starts a page from the `meeting` template. There are also `daily`, `weekly`, `project` and `learning`, and any Markdown file you put in the templates folder becomes one.

## Frontmatter

The block between the `---` lines at the top of a note's file holds its title, tags and any fields you like. This note has `status: example`; `:set status done` changes it.

---

Next: [Demo: Tasks](../pages/demo-tasks.md), or back to [Welcome to KatNotes](../pages/welcome-to-katnotes.md)
