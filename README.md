# ddev-mngr

A CLI tool to manage DDEV projects with interactive and command-line modes.

## Installation

### Homebrew (macOS/Linux)

```bash
brew tap dkd-dobberkau/tap
brew install ddev-mngr
```

### Go Install

```bash
go install github.com/dkd-dobberkau/ddev-mngr@latest
```

### Build from Source

```bash
git clone https://github.com/dkd-dobberkau/ddev-mngr.git
cd ddev-mngr
go build -o ddev-mngr
```

## Features

- Interactive TUI for managing DDEV projects
- Start/stop projects with a single keypress
- View project URLs for running projects
- CLI mode for scripting and automation

## Usage

### Interactive Mode

```bash
ddev-mngr
```

Use arrow keys to navigate, Enter to start/stop projects. Running projects display their URL:

```
● my-project               running     https://my-project.ddev.site
○ another-project          stopped
```

### CLI Mode

```bash
ddev-mngr list              # List all projects
ddev-mngr start <name>      # Start a project
ddev-mngr stop <name>       # Stop a project
ddev-mngr status [name]     # Show status
ddev-mngr cd <name>         # Show project directory and open it in a new terminal tab
ddev-mngr cd -p <name>      # Only print the directory: cd "$(ddev-mngr cd -p <name>)"
ddev-mngr --version         # Show version
```

## Keybindings (Interactive Mode)

| Key | Action |
|-----|--------|
| ↑/k | Move up |
| ↓/j | Move down |
| Enter | Toggle start/stop |
| o | Open project URL in browser |
| c | Open project directory in a new terminal tab |
| p | Poweroff all projects (press twice) |
| r | Refresh list |
| q/Esc | Quit |

## Opening a project in a new terminal tab

`c` (TUI) and `ddev-mngr cd <name>` open a new tab in the project's directory. The selected project's path is shown below the list.
The terminal is detected from `$TERM_PROGRAM`. Supported: iTerm2, Terminal.app, Ghostty, WezTerm, kitty (needs `allow_remote_control`), GNOME Terminal, Konsole and Windows Terminal.
Terminal.app needs Accessibility permission (System Settings → Privacy & Security → Accessibility), because it has no AppleScript command for new tabs.

## License

Apache 2.0
