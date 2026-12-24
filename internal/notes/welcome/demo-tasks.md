---
title: "Demo: Tasks"
tags: [demo, tasks]
---
# Demo: Tasks

A task is a list item with a box. The block in braces at the end holds its details:

- [ ] Check this box
- [ ] Water the plants {due:TODAY}
- [ ] Book the dentist {due:TOMORROW pri:high}
- [ ] Plan the weekend {due:NEXTWEEK pri:low note:"ask about the weather"}
- [ ] Return the library books {due:YESTERDAY}
- [x] Install KatNotes {done:TODAY}

The library books are overdue: the desktop preview and the all-tasks view mark them.

## Try it

- **Desktop app:** click a box in the preview. In the editor, Ctrl+Enter makes a line a task or checks it, and `{` on a task line suggests keys and dates.
- **Terminal app:** press `4` for the Tasks tab, then `v` to list every task. There, `x` checks one, `@` sets its due date and `p` its priority.

## Every task in one place

The all-tasks view collects tasks from all your notes. Open it with `:tasks`, or narrow it with `:tasks open overdue` or `:tasks open week`.

## The braces

| Key | Meaning |
|---|---|
| `due` | when it's due |
| `pri` | `high`, `med` or `low` |
| `start` | dimmed until this date |
| `done` | added for you when you check the task |

Any other `key:value` is kept too. If you use katTasks, tasks can also be linked to your todo.txt file; see `[todo_txt]` in the config.

---

Next: [Demo: Links and search](../pages/demo-links-and-search.md), or back to [Welcome to KatNotes](../pages/welcome-to-katnotes.md)
