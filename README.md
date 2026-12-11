# daylog

`daylog` (Daily Task Logger) is a minimalist, Go-based Terminal User Interface (TUI) for daily task logging and time tracking, featuring Vim-compliant ergonomics.

## 🚀 Features

- **Workspaces**: Organize tasks into project-level folders (e.g., `Work`, `Personal`).
- **Sealed Daily Logs**: Each day's tasks are stored in a dedicated Markdown file within the workspace folder.
- **Minimalist TUI**: Interactive interface built with `Bubbletea` and styled with `Lipgloss`.
- **Vim-like Ergonomics**: Navigation and actions designed for Vim users.
- **Flexible Time Tracking**: Log time per task with support for absolute (`1h 20m`), additive (`+15m`), or subtractive (`-10min`) inputs. A bare number means minutes (`45`); accepted units are `h`/`hr`/`hrs`/`hour`/`hours` and `m`/`min`/`mins`/`minute`/`minutes`.
- **Task Rollover**: Copy the selected unfinished task to the next day (`y`).
- **External Task Links**: Manage, fuzzy-search, and attach external links (like Notion docs or Jira tickets) directly to your tasks, complete with browser integration. Saved links live in a plain Markdown file you can edit in your own editor (`L`).

## ⌨️ Shortcuts

| Key | Action |
| --- | --- |
| `w` | Switch or create Workspace |
| `[` / `]` | Cycle through Workspaces |
| `j` / `↓` | Move cursor down |
| `k` / `↑` | Move cursor up |
| `J` / `Shift+↓` | Move task down |
| `K` / `Shift+↑` | Move task up |
| `h` / `←` | Navigate to previous day |
| `l` / `→` | Navigate to next day |
| `o` | Add a new task (Vim "open") |
| `i` | Edit selected task description (Vim "insert") |
| `d` | Delete selected task |
| `Enter` | Toggle task completion status |
| `y` | Copy the selected unfinished task to the next day |
| `t` | Edit logged time |
| `a` | Add a new external link to workspace store |
| `L` | Open the workspace's saved links (`links.md`) in your editor |
| `s` | Fuzzy search links and attach to selected task |
| `S` | Fuzzy search links and create new task from link |
| `v` | Open attached link (http/https/mailto) of selected task in the default browser (Windows, macOS, Linux) |
| `g` | Jump to top of list |
| `G` | Jump to bottom of list |
| `q` | Quit application (not while searching links, where it is typed into the filter) |
| `Ctrl+C` | Quit application from anywhere |

*(When fuzzy-searching links, typing filters immediately; use `↑`/`↓` or `Ctrl+P`/`Ctrl+N` to move the selection without leaving the filter input, `Enter` to select and `Esc` to cancel. Links added with `a` must be `http`, `https` or `mailto`; a URL without a scheme such as `example.com` is saved as `https://example.com`).*

## 🛠️ Build & Installation

### Prerequisites
- **Go** (1.25 or higher)
- **Make** (optional, recommended)

### Install
Install the `daylog` command globally with Go:
```bash
go install github.com/wiztral/daily-task-logger/cmd/daylog@latest
```
or, from a clone of this repo, `make install` (same as `go install ./cmd/daylog`). The binary goes to `$(go env GOPATH)/bin` (`%USERPROFILE%\go\bin` on Windows); make sure that directory is on your `PATH`. Then run `daylog`.

### Build
Using the provided Makefile:
```bash
make build
```
This will compile the binary to `dist/daylog` (`dist/daylog.exe` on Windows).

### Development
Run the app directly with Go:
```bash
go run ./cmd/daylog
```

## 📁 Storage
All data is stored in the user's home directory under workspace subdirectories:
- **Windows**: `%USERPROFILE%\.daily_task_logger\<workspace>\`
- **Linux/macOS**: `~/.daily_task_logger/<workspace>/`

Daily logs are named by date (e.g., `2024-01-19.md`) and follow standard Markdown task list syntax. Links attached to tasks are saved natively in the Markdown (e.g. `- [ ] [Task Title](URL)`). 

Existing unorganized tasks are automatically migrated to a `default` workspace on first run.

### Saved links (`links.md`)
A workspace's saved links are kept in `links.md` inside the workspace directory, one link per line:
```markdown
# Anything that is not a link line is ignored, so headings and notes are fine
- [Fix login timeout](https://dev.azure.com/org/Project/_workitems/edit/1234)
- [Design doc](https://notion.so/design)
```
- A link line is `- [Title](URL)`, optionally indented. `[`, `]` and `\` in a title are escaped with a backslash (`\[`, `\]`, `\\`).
- A line that starts with `- [` but is not a valid link is skipped, and a warning such as `links.md:7: not a link` is shown.
- Duplicate URLs are allowed and all shown.
- `a` appends one line and never rewrites the file, so your headings, notes and order are kept. `L` opens the file in `$VISUAL`, else `$EDITOR`, else `notepad` (Windows) / `vi`; the links are re-read when the editor closes. A command with arguments works (`EDITOR="code --wait"`); quote a path with spaces.
- Tasks keep their own copy of a link's title and URL, so editing or removing a saved link never changes recorded days.
- Other tools may read and write this file (for example `azdsync`, which syncs Azure DevOps work items into it).

An older `links.json` is converted to `links.md` the first time its workspace is opened and renamed to `links.json.bak`. If both exist, `links.md` wins and `links.json` is left alone.

The last-used workspace is remembered in `.last_workspace` in the data directory and reopened on the next start. Workspace names must be a single folder name that works on every OS: no path separators, no leading or trailing `.` or whitespace, and no reserved Windows device names (`CON`, `NUL`, `COM1`, ...).

If a day's log file exists but cannot be read, that day opens read-only so the file is never overwritten.
