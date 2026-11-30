# equrv

A 10-band equalizer for PipeWire, with a terminal UI and CLI. A small daemon
adds an output called **EQurv**; whatever you play into it gets equalized and
sent on to your speakers or headphones.

![equrv demo](contrib/demo.gif)

## Install

Arch (installs through pacman, so `sudo pacman -Rns equrv` removes it):

```sh
git clone https://github.com/axshb/equrv && cd equrv/packaging/arch
makepkg -si
```

It'll be on the AUR once registration reopens.

Elsewhere, build it inside the clone. Needs Go 1.24+, a C compiler and the
PipeWire headers (Debian/Ubuntu: `sudo apt install golang gcc libpipewire-0.3-dev`).

```sh
git clone https://github.com/axshb/equrv && cd equrv
go build -o bin/equrv .
```

Then use `./bin/equrv` wherever this README says `equrv`. Deleting the folder
removes it.

## Run

```sh
equrv --daemon   # the EQ, leave it running
equrv            # the controls
```

Then pick **EQurv** as the output in your mixer (pavucontrol, wiremix, …), or
make it your default output.

The daemon plays into your default output, or your main hardware output if the
default is EQurv. To choose one: `equrv outputs`, then
`equrv --daemon --target NAME`.

Start on login with Hyprland (`hyprland.lua`):

```lua
hl.on("hyprland.start", function ()
  hl.exec_cmd("equrv --daemon")
end)
```

or, with the Arch package, `systemctl --user enable --now equrv.service`.

## Controls

| Key | Action |
| --- | --- |
| ← / → or h / l | Select band |
| ↑ / ↓ or k / j | Adjust 0.5 dB |
| K / J | Adjust 0.1 dB |
| [ / ] | Preamp |
| p / s | Presets / save preset |
| b | Bypass |
| 0 / r | Reset band / flat |
| Space | Hide details |
| ? | Help |
| q | Quit |

Preamp turns everything down before the EQ, so boosted bands don't clip.

## CLI

```sh
equrv preset list | load NAME | save NAME
equrv band 3 set 2.5
equrv band 3 adjust -0.5
equrv preamp set -4
equrv bypass toggle
equrv status
```

## Themes

`equrv --theme catppuccin`. Built in: `terminal` (default), `catppuccin`,
`gruvbox`, `nord`, `tokyo-night`, `dracula`. Or your own with
`--theme-file my-theme.json`:

```json
{ "accent": "#cba6f7", "muted": "#9399b2", "track": "#45475a" }
```

## Tests

```sh
go test -race ./...
EQURV_INTEGRATION=1 go test -race ./pipewire   # uses a private PipeWire server
```

Settings and presets are stored in `~/.local/state/equrv/state.json`.
