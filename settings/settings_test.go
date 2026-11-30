package settings

import (
	"math"
	"os"
	"testing"
)

func TestBuiltinPresetsAreValid(t *testing.T) {
	for _, p := range Builtins {
		s := Default()
		s.Load(p)
		if err := s.check(); err != nil {
			t.Fatal(err)
		}
		if s.Modified() {
			t.Fatal("loaded preset shows as modified")
		}
	}
}

func TestAdjust(t *testing.T) {
	s := Default()
	s.Adjust(0, 30)
	if s.Gains[0] != 12 {
		t.Fatal(s.Gains)
	}
	s.Adjust(0, -50)
	if s.Gains[0] != -12 {
		t.Fatal(s.Gains)
	}
	for range 10 {
		s.Adjust(1, .1)
	}
	if s.Gains[1] != 1 {
		t.Fatal("rounding drift")
	}
	s.AdjustPreamp(-100)
	if s.Preamp != -24 {
		t.Fatal(s.Preamp)
	}
}

func TestRejectInvalid(t *testing.T) {
	for _, value := range []float64{math.NaN(), math.Inf(1), 13, -13} {
		s := Default()
		s.Gains[0] = value
		if s.check() == nil {
			t.Fatalf("accepted %v", value)
		}
	}
}

func TestSaveAndRead(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	s := Default()
	s.Gains[2] = 3
	if err := s.SavePreset("my headphones"); err != nil {
		t.Fatal(err)
	}
	if err := Write(s); err != nil {
		t.Fatal(err)
	}
	s, err := Read()
	if err != nil {
		t.Fatal(err)
	}
	p, ok := s.FindPreset("MY HEADPHONES")
	if !ok || p.Gains[2] != 3 {
		t.Fatal(s)
	}
	if err := s.SavePreset("FLAT"); err == nil {
		t.Fatal("overwrote builtin")
	}
	info, _ := os.Stat(Path())
	if info.Mode().Perm() != 0600 {
		t.Fatal("state not private")
	}
}

func TestCorruptFileIsAnError(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	if err := Write(Default()); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(Path(), []byte("broken"), 0600)
	if _, err := Read(); err == nil {
		t.Fatal("accepted corrupt state")
	}
}
