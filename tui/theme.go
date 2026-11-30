package tui

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"

	"github.com/charmbracelet/lipgloss"
)

type Palette struct {
	Accent string `json:"accent"`
	Muted  string `json:"muted"`
	Track  string `json:"track"`
}

var palettes = map[string]Palette{
	"terminal":    {"5", "8", "8"},
	"catppuccin":  {"#cba6f7", "#9399b2", "#45475a"},
	"gruvbox":     {"#d8a657", "#a89984", "#504945"},
	"nord":        {"#88c0d0", "#81a1c1", "#4c566a"},
	"tokyo-night": {"#bb9af7", "#9aa5ce", "#414868"},
	"dracula":     {"#bd93f9", "#a3a6bf", "#44475a"},
}

func LoadTheme(name, path string) (Palette, error) {
	p, ok := palettes[name]
	if !ok {
		return p, fmt.Errorf("unknown theme %q", name)
	}
	if path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return p, err
		}
		if err := json.Unmarshal(b, &p); err != nil {
			return p, err
		}
	}
	valid := regexp.MustCompile(`^(#[0-9a-fA-F]{6}|[0-9]{1,3})$`)
	for _, c := range []string{p.Accent, p.Muted, p.Track} {
		if !valid.MatchString(c) {
			return p, fmt.Errorf("theme colors must be ANSI indexes or #rrggbb")
		}
		if c[0] != '#' {
			n, _ := strconv.Atoi(c)
			if n > 255 {
				return p, fmt.Errorf("ANSI color index must be between 0 and 255")
			}
		}
	}
	return p, nil
}

func (m model) accent(s string) string { return m.paint(s, m.palette.Accent) }
func (m model) muted(s string) string  { return m.paint(s, m.palette.Muted) }
func (m model) track(s string) string  { return m.paint(s, m.palette.Track) }
func (m model) paint(s, color string) string {
	if m.noColor {
		return s
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(s)
}
