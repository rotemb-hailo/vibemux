# VibeMux

<div align="center">

![VibeMux](https://img.shields.io/badge/VibeMux-AI%20Terminal%20Orchestrator-7C3AED?style=for-the-badge)
[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat-square&logo=go)](https://go.dev)
[![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)](LICENSE)

**A TUI-based AI Agent Orchestration Terminal for Vibe Coding**

[Overview](#overview) | [Features](#features) | [Installation](#installation) | [Quick Start](#quick-start)

</div>

---

## Overview

**VibeMux** is a Terminal User Interface (TUI) application designed for orchestrating and managing multiple AI coding agents. Think of it as `lazydocker` or `k9s`, but for **Claude Code** and **Codex** instances.

VibeMux enables developers to:
- Run multiple AI agent sessions in parallel
- Monitor and interact with agents through a unified interface
- Manage different configurations (Profiles) for different projects
- Switch seamlessly between agent sessions

![VibeMux Demo](demo.gif)

## Features

- **Multi-Pane Layout**: View and manage up to 9 agent sessions simultaneously (3x3 grid)
- **Profile Management**: Create and switch between different configurations
- **Multi-Driver Support**: Run `claude`, `codex`, or `ccr` with per-profile commands
- **PTY Integration**: Full terminal emulation with ANSI support
- **Non-Intrusive**: Uses environment variable injection, no modification to global configs
- **IME Support**: Chinese input method (Pinyin) compatibility
- **Smart Notifications**: Desktop notifications, webhooks, and Telegram bot integration
- **Auto-Approve**: Configurable auto-approval for common prompts

## Requirements

- Go 1.25 or higher (for building from source)
- Claude Code CLI (`claude`) or Codex CLI (`codex`) installed
  - Claude Code: `npm install -g @anthropic-ai/claude-code`
- macOS / Linux (Windows supported via WSL; native Windows is experimental)

## Installation

### Quick Install (macOS / Linux / WSL)

```bash
curl -fsSL https://raw.githubusercontent.com/UgOrange/vibemux/refs/heads/main/scripts/install.sh | bash
```

Installs to `~/.local/bin` by default. Override with `INSTALL_DIR=/path`.

### Go Install (macOS / Linux / WSL)

```bash
go install github.com/lazyvibe/vibemux@latest
```

### From Source

```bash
# Clone the repository
git clone https://github.com/lazyvibe/vibemux.git
cd vibemux

# Build
go build -o bin/vibemux

# Run
./bin/vibemux
```

## Quick Start

1. **First Run Setup**

   On first launch, VibeMux will guide you through initial setup:
   - Configure the path to Claude Code CLI
   - Create a default profile

2. **Add a Project**

   Press `a` to add a new project:
   - Enter project name
   - Enter project path (supports `~` expansion and tab completion)
   - Select a profile (optional)

3. **Start a Session**

   Press `Enter` on a project to start an AI agent session.

4. **Interact with Agent**

   Press `F12` to toggle between **Control Mode** and **Terminal Mode**:
   - **Control Mode** (`CTRL`): Navigate between panes and projects
   - **Terminal Mode** (`TERM`): Type directly into the agent session

## Keyboard Shortcuts

| Key | Mode | Action |
|-----|------|--------|
| `Tab` / `Shift+Tab` | Control | Cycle focus between panes |
| `h/j/k/l` or Arrow Keys | Control | Navigate within panes |
| `PgUp` / `PgDn` | Control | Scroll terminal page |
| `Enter` | Control | Start session / Enter terminal mode |
| `F12` | Any | Toggle Control/Terminal mode |
| `a` | Control | Add new project |
| `d` | Control | Delete selected project |
| `p` | Control | Open Profile Manager |
| `s` | Control | Suspend current session |
| `t` | Control | Toggle Telegram notifications for project |
| `w` | Control | Add git worktree |
| `x` | Control | Close current session |
| `q` | Control | Quit VibeMux |

## Configuration

VibeMux stores configuration in `~/.config/vibemux/`:

```
~/.config/vibemux/
├── config.json      # Main configuration
├── projects.json    # Project definitions
└── profiles.json    # Profile definitions
```

### Grid Layout

Configure the terminal grid size in `config.json`:

```json
{
  "grid_rows": 2,
  "grid_cols": 2
}
```

Supported layouts: 2x2, 2x3, 3x3

### Telegram Notifications

VibeMux can send notifications to your phone via Telegram when an agent completes a task or encounters an error.

**Setup:**

1. Create a Telegram bot via [@BotFather](https://t.me/BotFather) and copy the bot token
2. Get your chat ID (send a message to your bot, then visit `https://api.telegram.org/bot<TOKEN>/getUpdates`)
3. In VibeMux, press `p` to open Profile Manager, then `c` for System Settings
4. Enter your bot token and chat ID in the Telegram fields
5. Select a project and press `t` to enable Telegram notifications for that project

**Configuration in `config.json`:**

```json
{
  "grid_rows": 2,
  "grid_cols": 2,
  "telegram_token": "123456:ABC-DEF1234ghIkl-zyx57W2v1u123ew11",
  "telegram_chat_id": "-100123456789"
}
```

Telegram is configured globally (one bot token + chat ID) but enabled **per project** with the `t` key. Projects with Telegram enabled show a `T` badge in the project list.

**Triggers:** Task completed, errors only (not input-required or generic notifications).

### Profile Fields (Advanced)

Profiles are stored in `profiles.json` and can be edited directly:

```json
{
  "id": "default",
  "name": "Default",
  "command": "claude",
  "env_vars": {
    "CLAUDE_CONFIG_DIR": "~/.config/vibemux/claude/default"
  },
  "auto_approve": "vibe",
  "notification": {
    "desktop": true,
    "webhook_url": ""
  }
}
```

`auto_approve` supports: `none`, `safe`, `vibe`, `yolo`.
Note: auto-replies are currently enabled for `vibe` and `yolo` only.

## Architecture

VibeMux is built with:

- **[Bubble Tea](https://github.com/charmbracelet/bubbletea)** - Elm-architecture TUI framework
- **[Lip Gloss](https://github.com/charmbracelet/lipgloss)** - Declarative styling
- **[Bubbles](https://github.com/charmbracelet/bubbles)** - TUI components
- **[creack/pty](https://github.com/creack/pty)** - PTY wrapper for terminal emulation

---

## License

MIT License - see [LICENSE](LICENSE) for details.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Acknowledgments

- [Charm](https://charm.sh/) for the amazing TUI libraries
- [Anthropic](https://www.anthropic.com/) for Claude Code
- [OpenAI](https://openai.com/) for Codex
