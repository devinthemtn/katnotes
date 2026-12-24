---
title: Welcome to KatNotes
tags: [demo]
pinned: true
---
# Welcome to KatNotes

This is a real note, and so are the three it links to. Edit them, try things out, and delete them when you're done.

> [!TIP]
> Press `?` for every key. Press `:` for the command window, which lists every command and completes as you type.

The box above is a callout. Callouts bring attention to the parts of a note that matter most, such as a tip, a warning or a decision.

> [!IMPORTANT] Add your own
> In the desktop app's editor, type `/cc` (short for `/callout`) and pick a type. In any other editor, start a quote with a line like `> [!WARNING]`.

## Take the tour

1. [Demo: Writing](../pages/demo-writing.md): formatting, callouts, highlights, images and templates
2. [Demo: Tasks](../pages/demo-tasks.md): checkboxes with due dates and priorities
3. [Demo: Links and search](../pages/demo-links-and-search.md): connecting notes and finding them again

In the desktop app, click a link to follow it. In the terminal app, press `tab` to focus this preview, `n` to step to a link, `enter` to open it and `b` to come back.

## First things to try

| To do this | Terminal app | Desktop app |
|---|---|---|
| New note | `n` | Ctrl+N |
| Edit this note | `e` | click in the editor |
| Today's journal | `J` | Ctrl+J |
| Search | `/` | Ctrl+K |
| Jump to a note | `ctrl+p` | Ctrl+P |
| Command window | `:` | Ctrl+Shift+P |

The desktop app also has edit, split and preview modes: Ctrl+E cycles through them.

## Pages and journal

**Pages** are notes with a title. The **Journal** has one entry per day: `:journal yesterday` or `:journal +1` opens another day, and `:todo call Sam {due:fri}` adds a task to today's entry from anywhere.

## Your files

Notes are plain Markdown files in your notes folder, under `pages/` and `journal/`, so any editor can open them. The `katnotes` command works on the same files: try `katnotes ls` or `katnotes today` in a terminal.

## Make it yours

- `:theme dark` or `:theme light` changes the colours, and `:config` opens every option
- `:config dir` opens the folder with your themes, page templates and Lua commands
- `:sync` commits your notes with git, then pulls and pushes, once the notes folder is a git repository

## Finished with the demo?

Delete these notes one at a time with `:delete`. They won't come back by themselves; `:welcome` adds them again if you want another look.
