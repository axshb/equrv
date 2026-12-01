package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/axshb/equrv/pipewire"
	"github.com/axshb/equrv/settings"
)

// Status is what the daemon reports over its socket to `equrv status` and the TUI.
type Status struct {
	Backend string             `json:"backend"`
	Ready   bool               `json:"ready"`
	PID     int                `json:"pid,omitempty"`
	Sink    string             `json:"sink,omitempty"`
	Error   string             `json:"error,omitempty"`
	Applied *settings.Settings `json:"applied,omitempty"`
}

var status atomic.Pointer[Status]

func setStatus(s Status) {
	s.PID = os.Getpid()
	status.Store(&s)
}

func readyStatus(applied settings.Settings, err error) Status {
	applied.Presets = nil
	s := Status{Backend: "pipewire", Ready: true, Sink: "equrv.input", Applied: &applied}
	if err != nil {
		s.Error = err.Error()
	}
	return s
}

func runtimeDir() (string, error) {
	base := os.Getenv("XDG_RUNTIME_DIR")
	if base == "" {
		return "", fmt.Errorf("XDG_RUNTIME_DIR is not set")
	}
	dir := filepath.Join(base, "equrv")
	return dir, os.MkdirAll(dir, 0700)
}

func Run() error {
	dir, err := runtimeDir()
	if err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(dir, "daemon.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("another equrv daemon is already running")
	}

	socket := filepath.Join(dir, "control.sock")
	os.Remove(socket) // left behind if the last daemon was killed
	listener, err := net.Listen("unix", socket)
	if err != nil {
		return err
	}
	defer listener.Close()
	setStatus(Status{Backend: "starting"})
	go serveStatus(listener)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	runtime.LockOSThread() // PipeWire calls must stay on one thread

	for {
		err := runSession(ctx)
		if ctx.Err() != nil {
			return nil
		}
		message := "PipeWire disconnected"
		if err != nil {
			message = err.Error()
		}
		setStatus(Status{Backend: "reconnecting", Error: message})
		fmt.Println(message + "; retrying in 1s")
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(time.Second):
		}
	}
}

func serveStatus(listener net.Listener) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		conn.SetWriteDeadline(time.Now().Add(300 * time.Millisecond))
		json.NewEncoder(conn).Encode(status.Load())
		conn.Close()
	}
}

// runSession keeps the EQ in sync with state.json until PipeWire goes away.
func runSession(ctx context.Context) error {
	pw, err := pipewire.Connect()
	if err != nil {
		return err
	}
	defer pw.Close()
	s, err := settings.Read()
	if err != nil {
		return err
	}
	gains, preamp := controls(s)
	if err := pw.StartFilter(gains, preamp); err != nil {
		return err
	}
	applied := s
	setStatus(readyStatus(applied, nil))
	fmt.Println("EQurv ready. Audio for your default output now goes through it.")

	// the TUI and CLI only write state.json, so poll it for changes
	nextCheck := time.Now()
	for ctx.Err() == nil {
		if err := pw.Pump(10); err != nil {
			return err
		}
		if time.Now().Before(nextCheck) {
			continue
		}
		nextCheck = time.Now().Add(25 * time.Millisecond)

		s, err := settings.Read()
		if err != nil {
			// keep playing the last good settings rather than resetting
			setStatus(readyStatus(applied, err))
			continue
		}
		newGains, newPreamp := controls(s)
		if newGains != gains || newPreamp != preamp {
			if err := pw.SetControls(newGains, newPreamp); err != nil {
				return err
			}
			gains, preamp = newGains, newPreamp
		}
		applied = s
		setStatus(readyStatus(applied, nil))
	}
	return nil
}

// controls converts saved settings into live filter values: dB gains and a linear preamp.
func controls(s settings.Settings) ([10]float64, float64) {
	if s.Bypass {
		return [10]float64{}, 1
	}
	return s.Gains, math.Pow(10, s.Preamp/20)
}

func Query() Status {
	stopped := Status{Backend: "stopped"}
	dir, err := runtimeDir()
	if err != nil {
		return stopped
	}
	conn, err := net.DialTimeout("unix", filepath.Join(dir, "control.sock"), 300*time.Millisecond)
	if err != nil {
		return stopped
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(300 * time.Millisecond))
	var s Status
	if err := json.NewDecoder(io.LimitReader(conn, 16384)).Decode(&s); err != nil {
		return Status{Backend: "unavailable", Error: err.Error()}
	}
	return s
}
