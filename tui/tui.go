package tui

import (
	"os"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/axshb/equrv/daemon"
	"github.com/axshb/equrv/settings"
)

// screen is one of "" (the bands), "help", "presets" or "save"
type model struct {
	settings      settings.Settings
	daemonRunning bool
	palette       Palette
	noColor       bool
	width, height int
	selected      int // band
	cursor        int // row in the preset list
	screen        string
	input         textinput.Model
	hideDetails   bool
	err           string
	readErr       string // from the background re-read, cleared once a read works
}

type tickMsg struct{}

func Run(palette Palette) error {
	s, err := settings.Read()
	if err != nil {
		return err
	}
	input := textinput.New()
	input.CharLimit = 64
	input.Prompt = ""
	input.Width = 28
	_, noColor := os.LookupEnv("NO_COLOR")
	m := model{
		settings:      s,
		daemonRunning: daemon.Query().Ready,
		palette:       palette,
		noColor:       noColor,
		selected:      4,
		input:         input,
	}
	_, err = tea.NewProgram(m, tea.WithAltScreen()).Run()
	return err
}

func tick() tea.Cmd {
	return tea.Tick(400*time.Millisecond, func(time.Time) tea.Msg { return tickMsg{} })
}

func (m model) Init() tea.Cmd {
	return tick()
}

func (m *model) save(s settings.Settings) {
	if err := settings.Write(s); err != nil {
		m.err = err.Error()
		return
	}
	m.settings = s
	m.err = ""
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case tickMsg:
		// pick up changes made from the CLI or another TUI
		s, err := settings.Read()
		if err != nil {
			m.readErr = err.Error()
		} else {
			m.settings = s
			m.readErr = ""
		}
		m.daemonRunning = daemon.Query().Ready
		return m, tick()
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		switch m.screen {
		case "save":
			return m.updateSave(msg)
		case "presets":
			return m.updatePresets(msg.String())
		case "help":
			m.screen = ""
			return m, nil
		}
		return m.updateBands(msg.String())
	}
	if m.screen == "save" {
		return m.updateSave(msg)
	}
	return m, nil
}

func (m model) updateBands(key string) (tea.Model, tea.Cmd) {
	s := m.settings
	switch key {
	case "up", "k", "+":
		s.Adjust(m.selected, .5)
	case "down", "j", "-":
		s.Adjust(m.selected, -.5)
	case "K":
		s.Adjust(m.selected, .1)
	case "J":
		s.Adjust(m.selected, -.1)
	case "]":
		s.AdjustPreamp(.5)
	case "[":
		s.AdjustPreamp(-.5)
	case "0":
		s.Gains[m.selected] = 0
	case "b":
		s.Bypass = !s.Bypass
	case "r":
		s.Load(settings.Builtins[0])
	default:
		return m.navigate(key)
	}
	m.save(s)
	return m, nil
}

func (m model) navigate(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "q":
		return m, tea.Quit
	case "left", "h":
		m.selected = (m.selected + 9) % 10
	case "right", "l":
		m.selected = (m.selected + 1) % 10
	case "p":
		m.screen = "presets"
		m.cursor = 0
	case "s":
		m.screen = "save"
		m.input.SetValue("")
		return m, m.input.Focus()
	case "?":
		m.screen = "help"
	case " ":
		m.hideDetails = !m.hideDetails
	case "esc":
		m.err = ""
	}
	return m, nil
}

func (m model) updatePresets(key string) (tea.Model, tea.Cmd) {
	presets := m.settings.AllPresets()
	switch key {
	case "esc", "p", "q":
		m.screen = ""
	case "up", "k":
		m.cursor = (m.cursor + len(presets) - 1) % len(presets)
	case "down", "j":
		m.cursor = (m.cursor + 1) % len(presets)
	case "enter":
		s := m.settings
		s.Load(presets[m.cursor])
		m.save(s)
		m.screen = ""
	}
	return m, nil
}

func (m model) updateSave(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "esc":
			m.screen = ""
			m.input.Blur()
			return m, nil
		case "enter":
			s := m.settings
			if err := s.SavePreset(m.input.Value()); err != nil {
				m.err = err.Error()
				return m, nil
			}
			m.save(s)
			if m.err == "" {
				m.screen = ""
				m.input.Blur()
			}
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}
