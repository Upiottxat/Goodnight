package main

import (
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed assets/*
var assets embed.FS

func main() {
	fmt.Println("🌙 Installing Goodnight...")

	var err error
	switch runtime.GOOS {
	case "windows":
		err = installWindows()
	case "linux":
		err = installLinux()
	case "darwin":
		err = installMacOS()
	default:
		err = fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}

	if err != nil {
		fmt.Printf("❌ Installation failed: %v\n", err)
		pauseOnWindows()
		os.Exit(1)
	}

	fmt.Println("✨ Installed successfully!")
	fmt.Println("👉 Press Start / Super / Spotlight, type 'Goodnight', and hit Enter (or run 'goodnight' in terminal).")
	pauseOnWindows()
}

func installWindows() error {
	localAppData := os.Getenv("LOCALAPPDATA")
	appData := os.Getenv("APPDATA")
	installDir := filepath.Join(localAppData, "Programs", "Goodnight")
	if err := os.MkdirAll(installDir, 0755); err != nil {
		return err
	}

	exeBytes, err := assets.ReadFile("assets/Goodnight.exe")
	if err != nil {
		return err
	}
	icoBytes, err := assets.ReadFile("assets/goodnight.ico")
	if err != nil {
		return err
	}

	exePath := filepath.Join(installDir, "Goodnight.exe")
	icoPath := filepath.Join(installDir, "goodnight.ico")
	if err := os.WriteFile(exePath, exeBytes, 0755); err != nil {
		return err
	}
	if err := os.WriteFile(icoPath, icoBytes, 0644); err != nil {
		return err
	}

	// 1. Add installDir to User PATH permanently + broadcast environment update
	// 2. Create Start Menu shortcut with custom icon
	startMenuLnk := filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", "Goodnight.lnk")
	psScript := fmt.Sprintf(`
$dir = '%s'
$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if ($userPath -notlike "*$dir*") {
    [Environment]::SetEnvironmentVariable('Path', "$userPath;$dir", 'User')
}
$ws = New-Object -ComObject WScript.Shell
$sc = $ws.CreateShortcut('%s')
$sc.TargetPath = '%s'
$sc.IconLocation = '%s,0'
$sc.Description = 'Goodnight Sleep & Shutdown TUI'
$sc.Save()
`, installDir, startMenuLnk, exePath, icoPath)

	return exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", psScript).Run()
}

func installLinux() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	binDir := filepath.Join(home, ".local", "bin")
	iconDir := filepath.Join(home, ".local", "share", "icons", "hicolor", "256x256", "apps")
	appDir := filepath.Join(home, ".local", "share", "applications")
	for _, d := range []string{binDir, iconDir, appDir} {
		if err := os.MkdirAll(d, 0755); err != nil {
			return err
		}
	}

	binBytes, err := assets.ReadFile("assets/goodnight-linux")
	if err != nil {
		return err
	}
	pngBytes, err := assets.ReadFile("assets/goodnight.png")
	if err != nil {
		return err
	}

	binPath := filepath.Join(binDir, "goodnight")
	iconPath := filepath.Join(iconDir, "goodnight.png")
	if err := os.WriteFile(binPath, binBytes, 0755); err != nil {
		return err
	}
	if err := os.WriteFile(iconPath, pngBytes, 0644); err != nil {
		return err
	}

	// Ensure ~/.local/bin is in shell RC files
	exportLine := `export PATH="$HOME/.local/bin:$PATH"`
	for _, rc := range []string{".bashrc", ".zshrc"} {
		rcPath := filepath.Join(home, rc)
		if data, err := os.ReadFile(rcPath); err == nil && !strings.Contains(string(data), ".local/bin") {
			f, err := os.OpenFile(rcPath, os.O_APPEND|os.O_WRONLY, 0644)
			if err == nil {
				_, _ = f.WriteString("\n" + exportLine + "\n")
				_ = f.Close()
			}
		}
	}

	// Desktop launcher entry (Super -> Goodnight -> Enter)
	desktop := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=Goodnight
Comment=Pastel terminal sleep & shutdown countdown
Exec=%s
Icon=%s
Terminal=true
Categories=Utility;System;
`, binPath, iconPath)

	return os.WriteFile(filepath.Join(appDir, "goodnight.desktop"), []byte(desktop), 0644)
}

func installMacOS() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	binDir := filepath.Join(home, ".local", "bin")
	_ = os.MkdirAll(binDir, 0755)

	binBytes, err := assets.ReadFile("assets/goodnight-darwin")
	if err != nil {
		return err
	}
	binPath := filepath.Join(binDir, "goodnight")
	if err := os.WriteFile(binPath, binBytes, 0755); err != nil {
		return err
	}

	// Create ~/Applications/Goodnight.app wrapper for Spotlight
	appContents := filepath.Join(home, "Applications", "Goodnight.app", "Contents")
	macOSDir := filepath.Join(appContents, "MacOS")
	_ = os.MkdirAll(macOSDir, 0755)

	launcher := fmt.Sprintf("#!/bin/bash\nosascript -e 'tell application \"Terminal\" to do script \"%s\"'\n", binPath)
	_ = os.WriteFile(filepath.Join(macOSDir, "Goodnight"), []byte(launcher), 0755)

	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleExecutable</key><string>Goodnight</string>
<key>CFBundleIdentifier</key><string>dev.upiottxat.goodnight</string>
<key>CFBundleName</key><string>Goodnight</string>
</dict></plist>`
	return os.WriteFile(filepath.Join(appContents, "Info.plist"), []byte(plist), 0644)
}

func pauseOnWindows() {
	if runtime.GOOS == "windows" {
		fmt.Print("Press Enter to close...")
		_, _ = fmt.Scanln()
	}
}