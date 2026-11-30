package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var bandLabels = [10]string{"31", "63", "125", "250", "500", "1k", "2k", "4k", "8k", "16k"}

const helpText = `h / l   ← / →     choose band
j / k   ↓ / ↑     adjust · 0.5 dB
J / K             fine · 0.1 dB
[ / ]             preamp
0                 reset band
r                 flat preset
p / s             presets / save
b                 bypass
space             hide controls
q                 quit`

func (m model) View() string {
	if m.width == 0 {
		return ""
	}
	if m.width < 46 || m.height < 19 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, "equrv\n\nterminal too small\n46 × 19 minimum\n\nq to quit")
	}

	var body string
	switch m.screen {
	case "help":
		body = m.accent("help") + "\n\n" + helpText + "\n\n" + m.muted("any key to return")
	case "save":
		body = m.accent("save preset") + "\n\n" + m.input.View() + "\n\n" + m.muted("enter to save · esc to return")
	case "presets":
		body = m.presetList()
	default:
		body = m.bands()
	}
	for _, err := range []string{m.err, m.readErr} {
		if err != "" {
			body += "\n\n" + m.muted(truncate(err, m.width-8))
		}
	}
	if m.screen != "" {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, body)
	}

	footer := ""
	if !m.hideDetails {
		hints := "←→ band  ↑↓ gain  p presets  s save  b bypass  ? help  q quit"
		if m.width < 64 {
			hints = "←→ band  ↑↓ gain  p presets  ? help"
		}
		footer = lipgloss.PlaceHorizontal(m.width, lipgloss.Center, m.muted(hints))
	}
	return lipgloss.Place(m.width, m.height-2, lipgloss.Center, lipgloss.Center, body) + "\n" + footer + "\n"
}

func (m model) presetList() string {
	lines := []string{m.accent("presets"), ""}
	presets := m.settings.AllPresets()
	// scroll so long lists stay within the terminal
	limit := min(9, m.height-10)
	start := max(0, m.cursor-limit+1)
	end := min(len(presets), start+limit)
	for i := start; i < end; i++ {
		name := truncate(presets[i].Name, 30)
		if i == m.cursor {
			lines = append(lines, m.accent("›  "+name))
		} else {
			lines = append(lines, m.muted("   "+name))
		}
	}
	lines = append(lines, "", m.muted("↑ ↓ choose · enter to apply · esc"))
	return strings.Join(lines, "\n")
}

func (m model) bands() string {
	s := m.settings
	cell := 6
	if m.width < 68 {
		cell = 4
	}
	width := cell * 10
	center := func(s string) string { return lipgloss.PlaceHorizontal(width, lipgloss.Center, s) }

	title := s.Preset
	if m.settings.Modified() {
		title += " ·"
	}
	if s.Bypass {
		title += " / bypass"
	}
	if !m.daemonRunning {
		title += " / daemon off"
	}
	lines := []string{center(m.accent("e q u r v")), "", center(m.muted(truncate(title, width))), ""}

	rows := 13
	if m.height < 25 {
		rows = 9
	}
	for row := rows - 1; row >= 0; row-- {
		var line strings.Builder
		for i, gain := range s.Gains {
			symbol := barCell(gain, row, rows)
			switch {
			case s.Bypass:
				symbol = m.track(symbol)
			case i == m.selected && !m.hideDetails:
				symbol = m.accent(symbol)
			default:
				symbol = m.muted(symbol)
			}
			line.WriteString(lipgloss.PlaceHorizontal(cell, lipgloss.Center, symbol))
		}
		lines = append(lines, line.String())
	}

	var labels strings.Builder
	for i, label := range bandLabels {
		if i == m.selected && !m.hideDetails {
			label = m.accent(label)
		} else {
			label = m.muted(label)
		}
		labels.WriteString(lipgloss.PlaceHorizontal(cell, lipgloss.Center, label))
	}
	lines = append(lines, "", labels.String(), "")

	detail := " "
	if !m.hideDetails {
		freq := bandLabels[m.selected] + " Hz"
		if strings.HasSuffix(freq, "k Hz") {
			freq = strings.TrimSuffix(freq, "k Hz") + " kHz"
		}
		detail = m.accent(fmt.Sprintf("%s  %+.1f", freq, s.Gains[m.selected])) + m.muted(fmt.Sprintf("   /   pre %+.1f dB", s.Preamp))
	}
	lines = append(lines, center(detail))
	return strings.Join(lines, "\n")
}

// barCell draws one row of a bar covering -12..+12 dB bottom-up, in eighths of a cell.
func barCell(gain float64, row, rows int) string {
	units := int(math.Round((gain + 12) / 24 * float64(rows*8)))
	fill := max(0, min(8, units-row*8))
	return strings.Repeat(string([]rune(" ▁▂▃▄▅▆▇█")[fill]), 2)
}

func truncate(s string, width int) string {
	return lipgloss.NewStyle().MaxWidth(width).Render(s)
}
