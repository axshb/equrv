package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

const help = `equrv — terminal equalizer for PipeWire

Start the daemon, then route audio to EQurv.

  equrv [--theme NAME] [--theme-file FILE]   open the TUI
  equrv --daemon [--target NAME]            run the PipeWire backend
                                            (target defaults to your current output)
  equrv outputs [--json]                    list hardware output targets
  equrv status [--json]                     inspect backend and settings
  equrv band N set DB                       set band 1–10, from -12 to +12
  equrv band N adjust DB                    adjust a band (clamped)
  equrv preamp set DB                       set preamp, from -24 to 0
  equrv bypass [on|off|toggle]              change saved bypass state
  equrv preset list                         list built-in and saved presets
  equrv preset load NAME                    apply a preset to saved settings
  equrv preset save NAME                    save current settings

Themes: terminal, catppuccin, gruvbox, nord, tokyo-night, dracula
TUI: arrows/hjkl · p presets · s save · ? help · q quit
`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "equrv:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	command := ""
	if len(args) > 0 {
		command = args[0]
	}
	if command == "" || strings.HasPrefix(command, "--theme") {
		return cmdTUI(args)
	}
	switch command {
	case "help", "--help", "-h":
		_, err := fmt.Fprint(out, help)
		return err
	case "daemon", "--daemon":
		return cmdDaemon(args[1:])
	case "outputs":
		return cmdOutputs(args[1:], out)
	case "status":
		return cmdStatus(args[1:], out)
	case "preset":
		return cmdPreset(args[1:], out)
	case "band":
		return cmdBand(args[1:])
	case "preamp":
		return cmdPreamp(args[1:])
	case "bypass":
		return cmdBypass(args[1:])
	}
	return fmt.Errorf("unknown command %q; try equrv --help", command)
}
