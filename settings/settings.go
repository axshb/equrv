package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

// Settings is everything in state.json.
type Settings struct {
	Gains   [10]float64 `json:"gains_db"`
	Preamp  float64     `json:"preamp_db"`
	Bypass  bool        `json:"bypass"`
	Preset  string      `json:"preset"`
	Presets []Preset    `json:"presets"`
}

type Preset struct {
	Name   string      `json:"name"`
	Gains  [10]float64 `json:"gains_db"`
	Preamp float64     `json:"preamp_db"`
}

// gentle starting points, not device corrections or clipping protection
var Builtins = []Preset{
	{Name: "flat"},
	{Name: "warm", Gains: [10]float64{2, 2.5, 1.5, .5, 0, 0, -.5, -1, -1, -.5}, Preamp: -4},
	{Name: "gentle bass", Gains: [10]float64{3, 3, 2, 1, 0, 0, 0, 0, 0, 0}, Preamp: -5},
	{Name: "vocal", Gains: [10]float64{-1, -1, -.5, 0, 1, 2, 2, 1, 0, -.5}, Preamp: -4},
	{Name: "soft treble", Gains: [10]float64{0, 0, 0, 0, 0, -.5, -1, -2, -3, -3}},
}

func Default() Settings {
	return Settings{Preset: "flat"}
}

func Path() string {
	base := os.Getenv("XDG_STATE_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(base, "equrv", "state.json")
}

func Read() (Settings, error) {
	b, err := os.ReadFile(Path())
	if errors.Is(err, os.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return Settings{}, err
	}
	var s Settings
	if err := json.Unmarshal(b, &s); err != nil {
		return Settings{}, fmt.Errorf("read %s: %w", Path(), err)
	}
	return s, s.check()
}

func Write(s Settings) error {
	if err := s.check(); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	path := Path()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return replaceFile(path, append(b, '\n'))
}

// replaceFile writes a new copy next to path and swaps it in, so readers never see half a file
func replaceFile(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".state-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func (s Settings) check() error {
	for _, gain := range s.Gains {
		if !inRange(gain, -12, 12) {
			return fmt.Errorf("band gain must be between -12 and 12 dB")
		}
	}
	if !inRange(s.Preamp, -24, 0) {
		return fmt.Errorf("preamp must be between -24 and 0 dB")
	}
	return nil
}

// NaN fails both comparisons, so it's rejected too
func inRange(v, low, high float64) bool {
	return v >= low && v <= high
}

func (s *Settings) Adjust(band int, delta float64) {
	gain := clamp(s.Gains[band]+delta, -12, 12)
	s.Gains[band] = math.Round(gain*10) / 10 // repeated 0.1 steps drift without this
}

func (s *Settings) AdjustPreamp(delta float64) {
	s.Preamp = math.Round(clamp(s.Preamp+delta, -24, 0)*10) / 10
}

func clamp(v, low, high float64) float64 {
	return math.Max(low, math.Min(high, v))
}

func (s *Settings) Load(p Preset) {
	s.Gains = p.Gains
	s.Preamp = p.Preamp
	s.Preset = p.Name
}

// Modified reports whether the gains no longer match the preset they were loaded from.
func (s Settings) Modified() bool {
	p, ok := s.FindPreset(s.Preset)
	return !ok || p.Gains != s.Gains || p.Preamp != s.Preamp
}

func (s Settings) AllPresets() []Preset {
	return append(append([]Preset{}, Builtins...), s.Presets...)
}

func (s Settings) FindPreset(name string) (Preset, bool) {
	for _, p := range s.AllPresets() {
		if strings.EqualFold(p.Name, name) {
			return p, true
		}
	}
	return Preset{}, false
}

// a user preset with the same name is replaced
func (s *Settings) SavePreset(name string) error {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 64 {
		return fmt.Errorf("preset name must be 1–64 characters")
	}
	for _, p := range Builtins {
		if strings.EqualFold(p.Name, name) {
			return fmt.Errorf("%q is a built-in preset; choose a new name", name)
		}
	}
	p := Preset{Name: name, Gains: s.Gains, Preamp: s.Preamp}
	s.Preset = name
	for i, old := range s.Presets {
		if strings.EqualFold(old.Name, name) {
			s.Presets[i] = p
			return nil
		}
	}
	s.Presets = append(s.Presets, p)
	return nil
}
