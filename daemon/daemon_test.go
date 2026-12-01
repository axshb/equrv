package daemon

import (
	"encoding/json"
	"math"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/axshb/equrv/settings"
)

func TestBypassControls(t *testing.T) {
	s := settings.Default()
	s.Load(settings.Builtins[1])
	s.Preamp = -4
	gains, preamp := controls(s)
	if gains != s.Gains || math.Abs(preamp-math.Pow(10, -4.0/20)) > 1e-10 {
		t.Fatal("wrong preamp conversion")
	}
	s.Bypass = true
	gains, preamp = controls(s)
	if gains != [10]float64{} || preamp != 1 {
		t.Fatal("bypass did not neutralize EQ and preamp")
	}
}

func TestQueryDaemon(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	if s := Query(); s.Backend != "stopped" {
		t.Fatal(s)
	}
	dir, err := runtimeDir()
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("unix", filepath.Join(dir, "control.sock"))
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		json.NewEncoder(conn).Encode(Status{Backend: "pipewire", Ready: true, Sink: "test"})
	}()
	s := Query()
	<-done
	if !s.Ready || s.Sink != "test" {
		t.Fatal(s)
	}
}

func TestDuplicateDaemon(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	dir, err := runtimeDir()
	if err != nil {
		t.Fatal(err)
	}
	lock, err := os.OpenFile(filepath.Join(dir, "daemon.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	if err := Run(); err == nil {
		t.Fatal("allowed duplicate daemon")
	}
}
