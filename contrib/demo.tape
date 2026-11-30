# go build -o bin/equrv . && vhs contrib/demo.tape

Output contrib/demo.gif

Set Shell bash
Set FontFamily "DejaVu Sans Mono"
Set FontSize 16
Set Width 1000
Set Height 760
Set Padding 24
Set Theme "Catppuccin Mocha"
Set TypingSpeed 70ms

# separate state so recording doesn't change your settings
Env XDG_STATE_HOME "/tmp/equrv-demo"
Env PATH "./bin:/usr/bin:/bin"

Hide
Type "rm -rf /tmp/equrv-demo; equrv --daemon >/dev/null 2>&1 & sleep 1; clear" Enter
Sleep 1.5s
Show

Type "equrv --theme catppuccin" Sleep 400ms Enter
Sleep 1.5s

# bass up
Left@150ms 4
Up@120ms 6
Right
Up@120ms 5
Right
Up@120ms 2
Sleep 600ms

# treble down
Right@150ms 5
Down@120ms 4
Right
Down@120ms 6
Sleep 1s

# vocal boost preset
Type "p" Sleep 700ms
Down@150ms 10 Sleep 600ms
Enter Sleep 1.5s

# bypass
Type "b" Sleep 1.2s
Type "b" Sleep 1s

Type "q" Sleep 300ms

Hide
Type "kill %1; rm -rf /tmp/equrv-demo" Enter
Sleep 500ms
