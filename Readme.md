# 🌙 Goodnight

> *“Let the stars guide your dreams, and peace fill your heart.”*

A minimal, pastel terminal UI built in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss) that plays a calming night-sky animation before gracefully shutting down your computer.

---

## ✨ Features

- **Pastel Night-Sky Canvas** — Crescent moon, twinkling stars, drifting clouds, pulsing heart, and a blush-to-lavender gradient title rendered centered in an alternate-screen TUI.
- **Safe Countdown & Controls** — Configurable countdown timer (`10s` by default) with instant abort (`Esc`, `q`, `Ctrl+C`) or immediate power-off (`Enter`).
- **Dry-Run Mode** — Preview the full animation and countdown safely without shutting down (`--dry-run`).
- **Auto-Fullscreen on Windows** — Automatically toggles fullscreen (`F11`) on launch for an immersive bedtime screen.
- **Cross-Platform Shutdown Fallback Chain** — Tries native shutdown commands in order until one succeeds:
  - **Windows:** `shutdown /s /t 0` → `shutdown /s /f /t 0`
  - **Linux:** `systemctl poweroff` → `loginctl poweroff` → `shutdown -h now` → `sudo -n shutdown -h now`
  - **macOS:** `osascript` (*System Events*) → `sudo -n shutdown -h now`
- **One-Click Installer** — Bundled cross-platform installer that sets up the binary, `PATH`, and Start Menu / `.desktop` / Spotlight launcher with a custom moon icon.

---

## 🚀 Installation

### Option 1: Prebuilt Installer (Recommended)

Download the installer for your OS from the [Releases](https://github.com/Upiottxat/Goodnight/releases) page and run it:

| OS | Installer Binary | What it sets up |
| :--- | :--- | :--- |
| **Windows** | `goodnight-installer.exe` | `%LOCALAPPDATA%\Programs\Goodnight\`, User `PATH`, Start Menu shortcut + icon |
| **Linux** | `goodnight-installer-linux` | `~/.local/bin/goodnight`, `.bashrc`/`.zshrc` `PATH`, `.desktop` app entry + icon |
| **macOS** | `goodnight-installer-darwin` | `~/.local/bin/goodnight`, `~/Applications/Goodnight.app` Spotlight wrapper |

On Linux/macOS, make the installer executable first:

```bash
chmod +x goodnight-installer-linux
./goodnight-installer-linux
```

After installation, launch **Goodnight** from Start / Super / Spotlight or run `goodnight` in your terminal.

Press Start and type Goodnight  and hit enter
---



## Screenshot

<img width="1917" height="1198" alt="image" src="https://github.com/user-attachments/assets/48a3f20f-74d0-4ebb-b988-300d7ac84a7a" />





### Option 2: Build from Source

Requires **Go 1.21+**.

```bash
git clone https://github.com/Upiottxat/Goodnight.git
cd Goodnight
go mod tidy
go build -o goodnight .
```

To also rebuild the icons and cross-platform installer assets:

```bash
go run tools/gen_icon.go
GOOS=windows GOARCH=amd64 go build -o installer/assets/Goodnight.exe .
GOOS=linux   GOARCH=amd64 go build -o installer/assets/goodnight-linux .
GOOS=darwin  GOARCH=arm64 go build -o installer/assets/goodnight-darwin .
go build -o goodnight-installer ./installer
```

---

## 🎮 Usage

```bash
# Default 10-second countdown before shutdown
goodnight

# Custom countdown (e.g. 30 seconds)
goodnight -t 30

# Preview without shutting down
goodnight --dry-run
```

### Controls

| Key | Action |
| :--- | :--- |
| `Enter` | Shut down immediately |
| `Esc` / `q` / `Ctrl+C` | Abort countdown & stay awake |

---

## 📄 License

Open-source under the MIT License (or repository license). Sweet dreams! 🌙
