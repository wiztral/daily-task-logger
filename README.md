# Daily Task Logger

A minimalist, Go-based Terminal User Interface (TUI) for daily task logging and time tracking, featuring Vim-compliant ergonomics.

## 🚀 Features

- **Workspaces**: Organize tasks into project-level folders (e.g., `Work`, `Personal`).
- **Sealed Daily Logs**: Each day's tasks are stored in a dedicated Markdown file within the workspace folder.
- **Minimalist TUI**: Interactive interface built with `Bubbletea` and styled with `Lipgloss`.
- **Vim-like Ergonomics**: Navigation and actions designed for Vim users.
- **Flexible Time Tracking**: Log time per task with support for absolute (`1h 20m`), additive (`+15m`), or subtractive (`-10min`) inputs. A bare number means minutes (`45`); accepted units are `h`/`hr`/`hrs`/`hour`/`hours` and `m`/`min`/`mins`/`minute`/`minutes`.
- **Task Rollover**: Copy the selected unfinished task to the next day (`y`).
- **External Task Links**: Manage, fuzzy-search, and attach external links (like Notion docs or Jira tickets) directly to your tasks, complete with browser integration.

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

### Build
Using the provided Makefile:
```bash
make build
```
This will compile the binary to `dist/task-logger` (`dist/task-logger.exe` on Windows).

### Development
Run the app directly with Go:
```bash
go run main.go
```

## 📁 Storage
All data is stored in the user's home directory under workspace subdirectories:
- **Windows**: `%USERPROFILE%\.daily_task_logger\<workspace>\`
- **Linux/macOS**: `~/.daily_task_logger/<workspace>/`

Daily logs are named by date (e.g., `2024-01-19.md`) and follow standard Markdown task list syntax. Links attached to tasks are saved natively in the Markdown (e.g. `- [ ] [Task Title](URL)`). 

External links for the workspace are saved in a standard `links.json` file inside the workspace directory. Existing unorganized tasks are automatically migrated to a `default` workspace on first run.

The last-used workspace is remembered in `.last_workspace` in the data directory and reopened on the next start. Workspace names must be a single folder name that works on every OS: no path separators, no leading or trailing `.` or whitespace, and no reserved Windows device names (`CON`, `NUL`, `COM1`, ...).

If a day's log file exists but cannot be read, that day opens read-only so the file is never overwritten.
