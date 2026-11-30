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

// from Hapibits' 10-band presets (CC BY 4.0):
// https://hapibits.com/echo/learn/best-10-band-equalizer-presets
// each curve averages to about 0 dB, so they change tone without changing volume
var Builtins = []Preset{
	{Name: "flat"},
	{Name: "normal", Gains: [10]float64{1.38, 1.03, -0.12, -0.68, -0.92, -0.92, -0.92, -0.71, 0.43, 1.42}},
	{Name: "classical", Gains: [10]float64{1.33, 1.61, 0.79, -0.35, -0.91, -1.27, -1.65, -2.27, 0.85, 1.85}},
	{Name: "dance", Gains: [10]float64{1.41, 3.15, 1.48, -0.79, -2.29, -2.79, -1.79, 0.21, 1.21, 0.21}},
	{Name: "heavy metal", Gains: [10]float64{0.93, 2.69, 1.57, -1.27, -3.82, -2.85, -0.02, 2.3, 0.73, -0.27}},
	{Name: "hip hop", Gains: [10]float64{2.31, 2.98, 1.12, -1.01, -2.15, -2.65, -1.65, -0.15, 0.85, 0.35}},
	{Name: "jazz", Gains: [10]float64{0.24, 1.77, 2.15, 1.47, 0.33, -0.95, -2.25, -1.75, -0.25, -0.75}},
	{Name: "pop", Gains: [10]float64{-0.4, 1.51, 0.98, -0.91, -2.41, -1.58, 0.59, 1.84, 0.81, -0.41}},
	{Name: "rock", Gains: [10]float64{0.73, 2.49, 1.4, -0.87, -2.94, -2.96, -0.96, 1.54, 1.54, 0.04}},
	{Name: "acoustic", Gains: [10]float64{-1.55, 0.9, 1.75, -0.14, -3.07, -2.31, -0.14, 1.86, 1.86, 0.86}},
	{Name: "vocal boost", Gains: [10]float64{-3.55, -2.92, -2.15, -1.21, 0.15, 2.55, 3.55, 2.49, 1.05, 0.05}},
	{Name: "bass boost", Gains: [10]float64{2.54, 4.45, 3.12, -0.01, -1.46, -1.73, -1.73, -1.73, -1.73, -1.73}},
	{Name: "treble boost", Gains: [10]float64{-1.45, -1.45, -1.45, -1.45, -1.45, -0.95, 0.05, 2.05, 4.05, 2.05}},
	{Name: "deep house", Gains: [10]float64{2.92, 3.6, 1.73, -0.52, -2.04, -2.54, -1.54, -0.04, -0.04, -1.54}},
	{Name: "edm", Gains: [10]float64{2.08, 3.2, 1.24, -1.72, -2.72, -2.22, -0.72, 0.28, 0.78, -0.22}},
	{Name: "r&b", Gains: [10]float64{1.46, 2.64, 1.26, -0.63, -2.33, -2.79, -1.23, 0.37, 0.87, 0.37}},
	{Name: "dream", Gains: [10]float64{4.74, 5.27, 3.74, 2.04, 0.48, -0.66, -2.16, -3.66, -4.66, -5.16}},
	{Name: "podcast", Gains: [10]float64{-4.51, -2.69, -0.8, -0.63, -0.32, 1.75, 3.45, 3.68, 0.54, -0.46}},
	{Name: "reggae", Gains: [10]float64{2.02, 3.45, 1.87, -0.78, -2.38, -2.65, -1.09, 0.52, 0.02, -0.98}},
	{Name: "country", Gains: [10]float64{-2.11, 0.05, 1.2, 0.29, -1.53, -1.51, 0.74, 2, 0.87, 0}},
	{Name: "k-pop", Gains: [10]float64{0.78, 2.21, 0.67, -1.22, -2.62, -2.89, -0.28, 1.78, 1.28, 0.28}},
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
