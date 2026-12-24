---
title: "Demo: Links and search"
tags: [demo, links]
---
# Demo: Links and search

## Links

Links between notes are ordinary Markdown links, like this one to [Demo: Writing](../pages/demo-writing.md). They keep working when you rename a page, because KatNotes updates them.

- Press `L` to link this note to another one
- In the desktop app's editor, type `[[` to pick a note; `[[today` links to today's journal
- A link can point to a note that doesn't exist yet: opening [A page to create](../pages/a-page-to-create.md) makes it

Below this note, **Linked from** lists the notes that link here.

## Graph

`:graph` draws your notes and the links between them. In the terminal app, `gn` shows the notes around the selected one.

## Search

Press `/` to search, and Tab to switch between the three modes:

| Mode | Finds | Try |
|---|---|---|
| Name | titles, roughly typed | `dmtsk` |
| Tags | notes with all the tags | `demo -tasks` |
| Text | words anywhere | `"library books"` |

`:search save <name>` keeps the current search at the top of the Tags tab.

## Tags and pins

Press `T` to edit a note's tags. The Tags tab lists every tag, and these notes all have `demo`. `:pin` keeps a note at the top of its list, as with the Welcome page.

---

Back to [Welcome to KatNotes](../pages/welcome-to-katnotes.md)
