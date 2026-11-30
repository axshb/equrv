package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"runtime"
	"strconv"
	"strings"

	"equrv/daemon"
	"equrv/pipewire"
	"equrv/settings"
	"equrv/tui"
)

func cmdTUI(args []string) error {
	flags := flag.NewFlagSet("equrv", flag.ContinueOnError)
	theme := flags.String("theme", "terminal", "color theme")
	themeFile := flags.String("theme-file", "", "custom JSON palette")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(flags.Args(), " "))
	}
	palette, err := tui.LoadTheme(*theme, *themeFile)
	if err != nil {
		return err
	}
	return tui.Run(palette)
}

func cmdDaemon(args []string) error {
	flags := flag.NewFlagSet("equrv --daemon", flag.ContinueOnError)
	target := flags.String("target", "", "hardware output name (defaults to your current output)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("usage: equrv --daemon [--target NAME]")
	}
	return daemon.Run(*target)
}

func cmdOutputs(args []string, out io.Writer) error {
	asJSON, err := jsonFlag(args, "outputs")
	if err != nil {
		return err
	}
	runtime.LockOSThread()
	pw, err := pipewire.Connect()
	if err != nil {
		return err
	}
	defer pw.Close()

	outputs := pw.Outputs()
	if asJSON {
		return json.NewEncoder(out).Encode(outputs)
	}
	for _, output := range outputs {
		fmt.Fprintf(out, "%s\n  %s\n", output.Description, output.Name)
	}
	return nil
}

func cmdStatus(args []string, out io.Writer) error {
	asJSON, err := jsonFlag(args, "status")
	if err != nil {
		return err
	}
	s, err := settings.Read()
	if err != nil {
		return err
	}
	backend := daemon.Query()
	if asJSON {
		return json.NewEncoder(out).Encode(struct {
			daemon.Status
			settings.Settings
		}{backend, s})
	}

	fmt.Fprintf(out, "backend: %s\n", backend.Backend)
	if backend.Ready {
		fmt.Fprintf(out, "sink: %s\ntarget: %s\n", backend.Sink, backend.Target)
	} else {
		fmt.Fprintln(out, "audio backend unavailable; start equrv --daemon")
	}
	if backend.Error != "" {
		fmt.Fprintln(out, "warning:", backend.Error)
	}
	fmt.Fprintf(out, "preset: %s\npreamp: %+.1f dB\nbypass: %t\nbands: %v\n", s.Preset, s.Preamp, s.Bypass, s.Gains)
	return nil
}

func jsonFlag(args []string, command string) (bool, error) {
	if len(args) == 0 {
		return false, nil
	}
	if len(args) == 1 && args[0] == "--json" {
		return true, nil
	}
	return false, fmt.Errorf("usage: equrv %s [--json]", command)
}

func cmdPreset(args []string, out io.Writer) error {
	s, err := settings.Read()
	if err != nil {
		return err
	}
	if len(args) == 1 && args[0] == "list" {
		for _, p := range s.AllPresets() {
			fmt.Fprintln(out, p.Name)
		}
		return nil
	}
	if len(args) != 2 {
		return fmt.Errorf("usage: equrv preset list|load|save NAME (quote names with spaces)")
	}

	action, name := args[0], args[1]
	switch action {
	case "load":
		p, ok := s.FindPreset(name)
		if !ok {
			return fmt.Errorf("unknown preset %q", name)
		}
		s.Load(p)
	case "save":
		if err := s.SavePreset(name); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown preset action %q", action)
	}
	return settings.Write(s)
}

func cmdBand(args []string) error {
	if len(args) != 3 {
		return fmt.Errorf("usage: equrv band N set|adjust DB")
	}
	n, err := strconv.Atoi(args[0])
	if err != nil || n < 1 || n > 10 {
		return fmt.Errorf("band must be between 1 and 10")
	}
	value, err := strconv.ParseFloat(args[2], 64)
	if err != nil {
		return fmt.Errorf("invalid gain %q", args[2])
	}

	s, err := settings.Read()
	if err != nil {
		return err
	}
	switch args[1] {
	case "set":
		s.Gains[n-1] = value
	case "adjust":
		s.Adjust(n-1, value)
	default:
		return fmt.Errorf("expected set or adjust")
	}
	return settings.Write(s)
}

func cmdPreamp(args []string) error {
	if len(args) != 2 || args[0] != "set" {
		return fmt.Errorf("usage: equrv preamp set DB")
	}
	value, err := strconv.ParseFloat(args[1], 64)
	if err != nil {
		return err
	}
	s, err := settings.Read()
	if err != nil {
		return err
	}
	s.Preamp = value
	return settings.Write(s)
}

func cmdBypass(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: equrv bypass on|off|toggle")
	}
	s, err := settings.Read()
	if err != nil {
		return err
	}
	switch args[0] {
	case "on":
		s.Bypass = true
	case "off":
		s.Bypass = false
	case "toggle":
		s.Bypass = !s.Bypass
	default:
		return fmt.Errorf("expected on, off, or toggle")
	}
	return settings.Write(s)
}
