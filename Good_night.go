package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tickMsg time.Time

type model struct {
	tick   int
	width  int
	height int
}

var (
	// Pastel night palette
	cLavender = lipgloss.Color("#C4B5FD")
	cViolet   = lipgloss.Color("#A78BFA")
	cRose     = lipgloss.Color("#F472B6")
	cBlush    = lipgloss.Color("#FBCFE8")
	cMoonGold = lipgloss.Color("#FDE68A")
	cCloud    = lipgloss.Color("#4C1D95")
	cDim      = lipgloss.Color("#6B7280")
	cSoftGray = lipgloss.Color("#9CA3AF")
)

func doTick() tea.Cmd {
	return tea.Tick(220*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) Init() tea.Cmd {
	return doTick()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tickMsg:
		m.tick++
		return m, doTick()
	case tea.KeyMsg:
		return m, tea.Quit
	}
	return m, nil
}

// Smooth character-by-character gradient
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
	// Subtle 4-beat twinkle cycle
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

	// Gently drifting cloud offset
	drift := strings.Repeat(" ", (m.tick/4)%4)

	// Progressive smooth reveal on startup
	step := m.tick

	var lines []string

	// 1. Night Sky & Crescent Moon (appears immediately)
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

	lines = append(lines, skyTop, skyMid, "")
	for _, ml := range moonLines {
		lines = append(lines, sMoon.Render(ml))
	}
	lines = append(lines, cloudLine, "")

	// 2. Gradient Title (fades in at step >= 3)
	if step >= 3 {
		title := gradientText("G  O  O  D     N  I  G  H  T", []string{
			"#FBCFE8", "#F9A8D4", "#F472B6", "#E879F9", "#C084FC", "#A78BFA", "#93C5FD",
		})
		divider := lipgloss.NewStyle().Foreground(cViolet).Render("──────────  ✦  ──────────")
		lines = append(lines, "", title, "", divider, "")
	}

	// 3. Sweet Dreams & Quote (fades in at step >= 6)
	if step >= 6 {
		sub := lipgloss.NewStyle().Foreground(cBlush).Bold(true).Render("✧   S W E E T   D R E A M S   ✧")
		q1 := lipgloss.NewStyle().Foreground(cSoftGray).Italic(true).Render("“Let the stars guide your dreams,")
		q2 := lipgloss.NewStyle().Foreground(cSoftGray).Italic(true).Render("and peace fill your heart.”")
		lines = append(lines, sub, "", q1, q2, "")
	}

	// 4. Rest Well & Soft Prompt (fades in at step >= 9)
	if step >= 9 {
		heart := "♥"
		if (m.tick/3)%2 == 1 {
			heart = "♡" // gentle heartbeat pulse
		}
		rest := fmt.Sprintf("%s   %s   %s",
			sRose.Render(heart),
			lipgloss.NewStyle().Foreground(cLavender).Bold(true).Render("R E S T   W E L L"),
			sRose.Render(heart),
		)
		hint := sDim.Render("close your eyes  ·  press any key")
		lines = append(lines, "", rest, "", "", hint)
	}

	canvas := lipgloss.JoinVertical(lipgloss.Center, lines...)

	if m.width > 0 && m.height > 0 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, canvas)
	}
	return canvas
}

func main() {
	p := tea.NewProgram(model{}, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}