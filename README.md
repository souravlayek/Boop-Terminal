# Boop — A Tiny Terminal

![Boop Logo](./assets/boop.jpg)

## Overview
- **Purpose**: A personal learning project to explore Go by building a minimal terminal emulator UI using Fyne and a PTY backend. It is not production‑ready.
- **Focus**: Practicing Go fundamentals, GUI programming, concurrency, and low‑level terminal I/O.

## Why I Built This
- **Learn Go basics(For real world use)**: packages, modules, interfaces, error handling.
- **Work with GUI in Go**: windows, widgets, themes with Fyne.
- **Understand terminals**: PTY creation, reading/writing bytes, key handling, New concepts like CSI and Escape character handing.
- **Practice concurrency**: goroutines, timers, and updating UI safely.

### What It Does
- Launches a windowed terminal powered by the system shell (bash).
- Renders output in a `TextGrid` with a scroll container.
- Handles basic keys: Enter/Return, Backspace, and Ctrl+C.
- Maintains a rolling buffer of output to limit memory.
- Applies a simple custom theme and tries to load a local font.

### What It Doesn’t Do (Yet)
- Full ANSI/VT100 support (colors, cursor movement, etc.) is minimal.
- Proper in‑line editing, history, selection, and copy/paste are limited.
- Cross‑platform packaging is not polished; Mac packaging only.

### Architecture (High Level)
- internal/application: App bootstrap, window creation, main menu, theme setup, and keystroke routing.
  - File: `internal/application/application.go`
  - File: `internal/application/menu.go`
- internal/pty: Starts the shell, reads from the PTY, and maintains a simple rune buffer. Very light ANSI/CSI awareness to avoid breaking rendering.
  - File: `internal/pty/pty.go`
- internal/ui: Periodically pulls from the PTY buffer and updates the `TextGrid`, auto‑scrolling to bottom.
  - File: `internal/ui/ui.go`
- cmd/terminal: The CLI entry point for running the app during development.
  - File: `cmd/terminal/main.go`

Key Learnings
- PTY I/O: Using `github.com/creack/pty` to spawn `/bin/bash`, writing bytes for keys, reading runes safely.
- Concurrency + UI: Updating Fyne UI from a ticker via `fyne.Do` to stay on the main thread.
- Keyboard handling: Mapping Fyne key events to control bytes (e.g., Enter -> `\r`, Backspace -> `\b` or `0x7f`, Ctrl+C -> `\x03`).
- Rendering text: Using `widget.TextGrid` inside a `container.Scroll` for simple, fast output.
- Theming: Implementing a basic theme and attempting to load a local font if present.
- Buffering: Keeping only the latest N lines to avoid unbounded memory growth.

Getting Started
Prerequisites
- Go 1.22+
- macOS for the included packaging step (Linux/Windows can run via `go run` but packaging script is mac‑focused you can just change the os in `Makefile`)

Run (Development)
- `make start`
  - Runs `go run ./cmd/terminal` and opens the terminal window.

Package (macOS)
- `make package`
  - Uses `fyne package` to produce a `.app` bundle in `release/`.

Project Structure (Selected)
- `cmd/terminal/main.go`: Dev entry point to launch the app.
- `internal/application`: App lifecycle, menus, and keystroke wiring.
- `internal/pty/pty.go`: PTY reader, buffer management, basic escape handling.
- `internal/ui/ui.go`: UI writer loop and auto‑scrolling.
- `internal/theme/theme.go`: Simple theme and font loader.
- `assets/boop.jpg`: Icon used for packaging.

Notes and Tips
- Backspace behavior: Terminals sometimes expect `DEL (0x7f)` or `BS (\b)`. This project can send either depending on context; if backspace doesn’t work for your shell, try the other.
- ANSI sequences: Only basic awareness; complex cursor control and colors are not fully implemented.


Acknowledgements
- Fyne: `fyne.io/fyne/v2` for the GUI toolkit.
- PTY: `github.com/creack/pty` for pseudoterminal support.

Disclaimer
- This repository exists for learning Go. Expect rough edges, limited features, and frequent changes.
