package pipewire

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Opt-in: launches a private PipeWire server with a dummy output. It never
// connects to the desktop server or alters the user's routing/defaults.
func TestPipeWireIntegration(t *testing.T) {
	if os.Getenv("EQURV_INTEGRATION") != "1" {
		t.Skip("set EQURV_INTEGRATION=1 to exercise a private PipeWire server")
	}
	for _, command := range []string{"pipewire", "pw-dump"} {
		if _, err := exec.LookPath(command); err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	t.Setenv("PIPEWIRE_RUNTIME_DIR", dir)
	t.Setenv("XDG_RUNTIME_DIR", dir)
	t.Setenv("PIPEWIRE_REMOTE", "pipewire-equrv-test")
	config := `context.properties = {
    core.daemon = true
    core.name = pipewire-equrv-test
    default.clock.rate = 48000
    default.clock.quantum = 256
    support.dbus = false
}
context.spa-libs = {
    audio.convert.* = audioconvert/libspa-audioconvert
    support.* = support/libspa-support
}
context.modules = [
    { name = libpipewire-module-protocol-native }
    { name = libpipewire-module-access args = { access.force = unrestricted } }
    { name = libpipewire-module-metadata }
    { name = libpipewire-module-spa-node-factory }
    { name = libpipewire-module-client-node }
    { name = libpipewire-module-adapter }
    { name = libpipewire-module-link-factory }
]
context.objects = [
    { factory = spa-node-factory args = {
        factory.name = support.node.driver
        node.name = Dummy-Driver
        priority.driver = 20000
        node.group = pipewire.dummy
    } }
    { factory = adapter args = {
        factory.name = support.null-audio-sink
        node.name = equrv-test-output
        node.description = "EQurv test output"
        media.class = Audio/Sink
        node.virtual = false
        audio.position = [ FL FR ]
    } }
]
`
	path := filepath.Join(dir, "pipewire.conf")
	if err := os.WriteFile(path, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	server := exec.Command("pipewire", "-c", path)
	server.Stdout = &logs
	server.Stderr = &logs
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		server.Process.Signal(os.Interrupt)
		server.Wait()
		if t.Failed() {
			t.Log(logs.String())
		}
	}()
	deadline := time.Now().Add(3 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(dir, "pipewire-equrv-test")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("private server did not start")
		}
		time.Sleep(10 * time.Millisecond)
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	b, err := Connect()
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	target, err := b.PickOutput("equrv-test-output")
	if err != nil {
		t.Logf("available outputs: %+v", b.Outputs())
		t.Fatal(err)
	}
	gains := [10]float64{2, 2.5, 1.5, .5, 0, 0, -.5, -1, -1, -.5}
	preamp := math.Pow(10, -4.0/20)
	if err := b.StartFilter(target.Name, gains, preamp); err != nil {
		t.Fatal(err)
	}
	assertControls := func(wantGain, wantPreamp float64) {
		t.Helper()
		// Flush local proxy calls and allow the remote stream to notify Props.
		for i := 0; i < 20; i++ {
			if err := b.Pump(10); err != nil {
				t.Fatal(err)
			}
		}
		command := exec.Command("pw-dump")
		var dump bytes.Buffer
		command.Stdout = &dump
		if err := command.Start(); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() { done <- command.Wait() }()
		until := time.Now().Add(5 * time.Second)
		waiting := true
		for waiting {
			select {
			case err := <-done:
				if err != nil {
					t.Fatal(err)
				}
				waiting = false
			default:
				if time.Now().After(until) {
					command.Process.Kill()
					<-done
					t.Fatal("pw-dump timed out")
				}
				if err := b.Pump(10); err != nil {
					command.Process.Kill()
					<-done
					t.Fatal(err)
				}
			}
		}
		result := dump.Bytes()
		var objects []struct {
			Info struct {
				Props  map[string]any `json:"props"`
				Params struct {
					Props []struct {
						Params []any `json:"params"`
					} `json:"Props"`
				} `json:"params"`
			} `json:"info"`
		}
		if err := json.Unmarshal(result, &objects); err != nil {
			t.Fatal(err)
		}
		for _, object := range objects {
			if object.Info.Props["node.name"] != "equrv.input" {
				continue
			}
			found := map[string]float64{}
			for _, props := range object.Info.Params.Props {
				for i := 0; i+1 < len(props.Params); i += 2 {
					key, _ := props.Params[i].(string)
					value, _ := props.Params[i+1].(float64)
					found[key] = value
				}
			}
			gain, ok := found["band0:Gain"]
			preamp, hasPreamp := found["preamp:Mult"]
			if !ok || !hasPreamp || gain != wantGain || math.Abs(preamp-wantPreamp) > .00001 {
				t.Fatalf("unexpected live controls: %v", found)
			}
			return
		}
		t.Fatalf("EQ sink properties not found: %s", result)
	}
	assertControls(gains[0], preamp)
	gains[0] = -3
	if err := b.SetControls(gains, preamp); err != nil {
		t.Fatal(err)
	}
	assertControls(-3, preamp)
	if err := b.SetControls([10]float64{}, 1); err != nil {
		t.Fatal(err)
	}
	assertControls(0, 1)
}
