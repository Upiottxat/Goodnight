# 🌙 goodnight

A minimal, pastel terminal UI built in Go using [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss) that displays a calming night-sky animation before gracefully powering off your machine.

---

## ✨ Features

- **Borderless Night-Sky Canvas:** Floating crescent moon, twinkling star cycles, drifting clouds, and a pastel blush-to-lavender gradient title.
- **Safe Countdown & Abort:** Configurable countdown timer with instant abort (`Esc`, `q`, or `Ctrl+C`) or immediate sleep (`Enter`).
- **Dry-Run Mode:** Test the full TUI animation and countdown without shutting down your system (`--dry-run`).
- **Cross-Platform Fallback Chain:** Automatically tries native shutdown commands in order until one succeeds:
  - **Linux:** `systemctl poweroff` → `loginctl poweroff` → `shutdown -h now` → `sudo -n shutdown -h now`
  - **Windows:** `shutdown /s /t 0` → `shutdown /s /f /t 0`
  - **macOS:** `osascript` → `sudo -n shutdown -h now`

---

## 🚀 Installation

### Build from Source

```bash
git clone [https://github.com/upiottxat/goodnight.git](https://github.com/upiottxat/goodnight.git)
cd goodnight
go mod tidy
go build -o goodnight .