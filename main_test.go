package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	var out bytes.Buffer
	for _, args := range [][]string{{"preset", "load", "warm"}, {"band", "3", "set", "4"}, {"preset", "save", "custom"}, {"preamp", "set", "-6"}, {"status", "--json"}} {
		if err := run(args, &out); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	if !strings.Contains(out.String(), `"backend":"stopped"`) {
		t.Fatal(out.String())
	}
	for _, args := range [][]string{{"band", "0", "set", "2"}, {"band", "1", "set", "NaN"}, {"preamp", "set", "1"}, {"preset", "load", "missing"}, {"status", "oops"}} {
		if err := run(args, &out); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
}
