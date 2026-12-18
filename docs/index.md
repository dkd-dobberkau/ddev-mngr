---
layout: default
title: ddev-mngr
description: A CLI tool to manage DDEV projects with interactive TUI
---

# ddev-mngr

A fast, interactive CLI tool to manage your [DDEV](https://ddev.com) projects.

## Features

- **Interactive TUI** - Navigate with arrow keys, start/stop with Enter
- **CLI Mode** - Script-friendly commands for automation
- **Fast** - Built with Go, instant startup
- **Cross-platform** - macOS and Linux support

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

## Usage

### Interactive Mode

Simply run without arguments to launch the interactive TUI:

```bash
ddev-mngr
```

```
DDEV Project Manager

  ● my-project           running
  ○ another-project      stopped
> ● active-project       running

[Up/Down] Navigate  [Enter] Start/Stop  [r] Refresh  [q] Quit
```

### CLI Mode

```bash
ddev-mngr list              # List all projects
ddev-mngr start <name>      # Start a project
ddev-mngr stop <name>       # Stop a project
ddev-mngr status [name]     # Show status
ddev-mngr cd <name>         # Show project directory and open it in a new terminal tab
ddev-mngr cd -p <name>      # Only print the directory: cd "$(ddev-mngr cd -p <name>)"
```

## Keybindings

| Key | Action |
|-----|--------|
| Up/k | Move up |
| Down/j | Move down |
| Enter | Toggle start/stop |
| o | Open project URL in browser |
| c | Open project directory in a new terminal tab |
| p | Poweroff all projects (press twice) |
| r | Refresh list |
| q/Esc | Quit |

## Links

- [DDEV](https://ddev.com) - Local development environment
- [GitHub Repository](https://github.com/dkd-dobberkau/ddev-mngr)
- [Releases](https://github.com/dkd-dobberkau/ddev-mngr/releases)
- [Issues](https://github.com/dkd-dobberkau/ddev-mngr/issues)

## License

[Apache 2.0](https://github.com/dkd-dobberkau/ddev-mngr/blob/main/LICENSE)
