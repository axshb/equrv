package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/axshb/equrv/settings"
)

func TestLayoutsFit(t *testing.T) {
	for _, size := range [][2]int{{46, 19}, {64, 24}, {80, 30}, {120, 40}} {
		for _, overlay := range []string{"", "help", "presets"} {
			m := model{width: size[0], height: size[1], settings: settings.Default(), noColor: true, screen: overlay}
			view := m.View()
			if lipgloss.Width(view) > size[0] || lipgloss.Height(view) > size[1] {
				t.Fatalf("overflow %v %s: %d x %d", size, overlay, lipgloss.Width(view), lipgloss.Height(view))
			}
			if strings.Contains(view, "\x1b[") {
				t.Fatal("color in NO_COLOR view")
			}
		}
	}
}

func TestEveryNormalTickMovesBar(t *testing.T) {
	for _, rows := range []int{9, 13} {
		previous := ""
		for tick := 0; tick <= 48; tick++ {
			gain := -12 + float64(tick)*.5
			bar := ""
			for row := rows - 1; row >= 0; row-- {
				bar += barCell(gain, row, rows)
			}
			if tick > 0 && bar == previous {
				t.Fatalf("bar did not move at %.1f dB (%d rows)", gain, rows)
			}
			previous = bar
		}
	}
}

func TestBarEndpoints(t *testing.T) {
	for _, rows := range []int{9, 13} {
		for row := 0; row < rows; row++ {
			if barCell(-12, row, rows) != "  " {
				t.Fatal("minimum not empty")
			}
			if barCell(12, row, rows) != "██" {
				t.Fatal("maximum not full")
			}
		}
	}
}

func TestFooter(t *testing.T) {
	m := model{width: 80, height: 30, noColor: true, settings: settings.Default()}
	view := m.View()
	lines := strings.Split(view, "\n")
	if !strings.Contains(lines[len(lines)-2], "p presets") || !strings.Contains(lines[len(lines)-2], "? help") {
		t.Fatal("hotkeys missing from bottom footer")
	}
	if strings.Contains(view, "visual preview") || strings.Contains(view, "no audio processing") {
		t.Fatal("development disclaimer in TUI")
	}
	m.hideDetails = true
	if strings.Contains(m.View(), "? help") {
		t.Fatal("display mode should hide hotkeys")
	}
}
