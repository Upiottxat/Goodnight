package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tickMsg time.Time

type model struct {
	tick      int
	width     int
	height    int
	seconds   int
	dryRun    bool
	cancelled bool
	triggered bool
	err       error
}

var (
	cLavender = lipgloss.Color("#C4B5FD")
	cViolet   = lipgloss.Color("#A78BFA")
	cRose     = lipgloss.Color("#F472B6")
	cBlush    = lipgloss.Color("#FBCFE8")
	cMoonGold = lipgloss.Color("#FDE68A")
	cCloud    = lipgloss.Color("#4C1D95")
	cDim      = lipgloss.Color("#6B7280")
	cSoftGray = lipgloss.Color("#9CA3AF")
	cWarn     = lipgloss.Color("#FCA5A5")
)

func doTick() tea.Cmd {
	return tea.Tick(250*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) Init() tea.Cmd {
	return doTick()
}

func triggerShutdown(dryRun bool) error {
	if dryRun {
		return nil
	}

	var candidates [][]string
	switch runtime.GOOS {
	case "windows":
		candidates = [][]string{
			{"shutdown", "/s", "/t", "0"},
			{"shutdown", "/s", "/f", "/t", "0"},
		}
	case "linux":
		candidates = [][]string{
			{"systemctl", "poweroff"},
			{"loginctl", "poweroff"},
			{"shutdown", "-h", "now"},
			{"sudo", "-n", "shutdown", "-h", "now"},
		}
	case "darwin":
		candidates = [][]string{
			{"osascript", "-e", `tell app "System Events" to shut down`},
			{"sudo", "-n", "shutdown", "-h", "now"},
		}
	default:
		return fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}

	var errs []string
	for _, args := range candidates {
		path, err := exec.LookPath(args[0])
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: not found", args[0]))
			continue
		}
		if out, err := exec.Command(path, args[1:]...).CombinedOutput(); err != nil {
			msg := strings.TrimSpace(string(out))
			if msg == "" {
				msg = err.Error()
			}
			errs = append(errs, fmt.Sprintf("%s: %s", strings.Join(args, " "), msg))
			continue
		}
		return nil
	}

	return fmt.Errorf("all shutdown fallbacks failed:\n  - %s", strings.Join(errs, "\n  - "))
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height

	case tickMsg:
		m.tick++
		if m.tick%4 == 0 && m.seconds > 0 {
			m.seconds--
		}

		if m.seconds == 0 && !m.triggered {
			m.triggered = true
			m.err = triggerShutdown(m.dryRun)
			return m, tea.Quit
		}
		return m, doTick()

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc", "q":
			m.cancelled = true
			return m, tea.Quit
		case "enter":
			m.seconds = 0
			m.triggered = true
			m.err = triggerShutdown(m.dryRun)
			return m, tea.Quit
		}
	}
	return m, nil
}

func gradientText(text string, colors []string) string {
	runes := []rune(text)
	var out strings.Builder
	for i, r := range runes {
		c := colors[i%len(colors)]
		out.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(c)).Bold(true).Render(string(r)))
	}
	return out.String()
}

func (m model) View() string {
	phase := (m.tick / 3) % 4
	stars := [][]string{
		{"✦", "·", "✧", "."},
		{"✧", ".", "✦", "·"},
		{"·", "✦", ".", "✧"},
		{".", "✧", "·", "✦"},
	}[phase]

	sLav := lipgloss.NewStyle().Foreground(cLavender)
	sRose := lipgloss.NewStyle().Foreground(cRose)
	sDim := lipgloss.NewStyle().Foreground(cDim)
	sMoon := lipgloss.NewStyle().Foreground(cMoonGold).Bold(true)
	sCloud := lipgloss.NewStyle().Foreground(cCloud)

	drift := strings.Repeat(" ", (m.tick/4)%4)

	skyTop := fmt.Sprintf("      %s          .          %s", sLav.Render(stars[0]), sRose.Render(stars[1]))
	skyMid := fmt.Sprintf("  %s                                  %s", sDim.Render(stars[2]), sLav.Render(stars[3]))

	moonLines := []string{
		"       _.._       ",
		"     .' .-'`      ",
		"    /  /          ",
		"    |  |          ",
		"    \\  \\          ",
		"     '._'-._      ",
		"        ```       ",
	}
	cloudLine := sCloud.Render(drift + "☁  ·  .  .  ·  ☁")

	title := gradientText("G  O  O  D     N  I  G  H  T", []string{
		"#FBCFE8", "#F9A8D4", "#F472B6", "#E879F9", "#C084FC", "#A78BFA", "#93C5FD",
	})
	divider := lipgloss.NewStyle().Foreground(cViolet).Render("──────────  ✦  ──────────")
	sub := lipgloss.NewStyle().Foreground(cBlush).Bold(true).Render("✧   S W E E T   D R E A M S   ✧")
	q1 := lipgloss.NewStyle().Foreground(cSoftGray).Italic(true).Render("“Let the stars guide your dreams,")
	q2 := lipgloss.NewStyle().Foreground(cSoftGray).Italic(true).Render("and peace fill your heart.”")

	heart := "♥"
	if (m.tick/3)%2 == 1 {
		heart = "♡"
	}
	rest := fmt.Sprintf("%s   %s   %s",
		sRose.Render(heart),
		lipgloss.NewStyle().Foreground(cLavender).Bold(true).Render("R E S T   W E L L"),
		sRose.Render(heart),
	)

	modeTag := ""
	if m.dryRun {
		modeTag = " [DRY-RUN]"
	}
	countdown := lipgloss.NewStyle().Foreground(cWarn).Bold(true).Render(
		fmt.Sprintf("shutting down in %ds%s", m.seconds, modeTag),
	)
	hint := sDim.Render("enter: sleep now  ·  esc / q: abort")

	var lines []string
	lines = append(lines, skyTop, skyMid, "")
	for _, ml := range moonLines {
		lines = append(lines, sMoon.Render(ml))
	}
	lines = append(lines,
		cloudLine, "",
		title, "", divider, "",
		sub, "", q1, q2, "",
		rest, "", "",
		countdown,
		hint,
	)

	canvas := lipgloss.JoinVertical(lipgloss.Center, lines...)
	if m.width > 0 && m.height > 0 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, canvas)
	}
	return canvas
}

func main() {
	sec := flag.Int("t", 10, "countdown seconds before shutdown")
	dry := flag.Bool("dry-run", false, "simulate shutdown without powering off")
	flag.Parse()

	m := model{
		seconds: *sec,
		dryRun:  *dry,
	}

	enterFullscreen()

	p := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	res := finalModel.(model)
	if res.cancelled {
		fmt.Println("Shutdown aborted. Still awake!")
		return
	}
	if res.err != nil {
		fmt.Printf("Shutdown failed (%s):\n%v\n", runtime.GOOS, res.err)
		os.Exit(1)
	}
	if res.dryRun {
		fmt.Println("[dry-run] Good night! System would power off now.")
	}
}