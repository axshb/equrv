// Package pipewire runs the EQ as a native PipeWire filter chain. All calls must
// come from the same locked OS thread. Audio never passes through Go.
package pipewire

/*
#cgo CFLAGS: -I/usr/include/pipewire-0.3 -I/usr/include/spa-0.2 -I/usr/local/include/pipewire-0.3 -I/usr/local/include/spa-0.2 -D_REENTRANT
#cgo LDFLAGS: -lpipewire-0.3
#include <stdlib.h>
#include "bridge.h"
*/
import "C"

import (
	"encoding/json"
	"fmt"
	"time"
	"unsafe"
)

type Conn struct{ ptr *C.struct_eq_backend }

type Output struct {
	ID          uint32 `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Priority    int    `json:"-"`
}

func Connect() (*Conn, error) {
	ptr := C.eq_open()
	if ptr == nil {
		return nil, fmt.Errorf("connect to PipeWire: ensure PipeWire is running")
	}
	c := &Conn{ptr}
	// give the list of outputs and the default output time to arrive
	until := time.Now().Add(200 * time.Millisecond)
	for time.Now().Before(until) {
		if err := c.Pump(10); err != nil {
			c.Close()
			return nil, err
		}
	}
	return c, nil
}

func (c *Conn) Close() {
	C.eq_close(c.ptr)
}

// Pump handles pending PipeWire events, waiting up to timeoutMS for one.
func (c *Conn) Pump(timeoutMS int) error {
	if C.eq_iterate(c.ptr, C.int(timeoutMS)) < 0 {
		return fmt.Errorf("PipeWire: %s", C.GoString(C.eq_error(c.ptr)))
	}
	return nil
}

// Outputs lists hardware outputs only.
func (c *Conn) Outputs() []Output {
	outputs := []Output{}
	for i := C.int(0); i < C.eq_sink_count(c.ptr); i++ {
		outputs = append(outputs, Output{
			ID:          uint32(C.eq_sink_id(c.ptr, i)),
			Name:        C.GoString(C.eq_sink_name(c.ptr, i)),
			Description: C.GoString(C.eq_sink_description(c.ptr, i)),
			Priority:    int(C.eq_sink_priority(c.ptr, i)),
		})
	}
	return outputs
}

// PickOutput finds the named output. With no name it uses the desktop default,
// or the highest ranked hardware output when the default is virtual (e.g. EQurv itself).
func (c *Conn) PickOutput(name string) (Output, error) {
	outputs := c.Outputs()
	if name != "" {
		for _, out := range outputs {
			if out.Name == name {
				return out, nil
			}
		}
		return Output{}, fmt.Errorf("output %q is unavailable or virtual; see equrv outputs", name)
	}
	if len(outputs) == 0 {
		return Output{}, fmt.Errorf("no hardware audio output found")
	}

	var def struct {
		Name string `json:"name"`
	}
	json.Unmarshal([]byte(C.GoString(C.eq_default_sink(c.ptr))), &def)
	best := outputs[0]
	for _, out := range outputs {
		if out.Name == def.Name {
			return out, nil
		}
		if out.Priority > best.Priority {
			best = out
		}
	}
	return best, nil
}

// StartFilter creates the EQurv sink, sending its output to target.
func (c *Conn) StartFilter(target string, gains [10]float64, preamp float64) error {
	args, err := filterConfig(target, gains, preamp)
	if err != nil {
		return err
	}
	cargs := C.CString(args)
	defer C.free(unsafe.Pointer(cargs))
	if C.eq_load(c.ptr, cargs) < 0 {
		return fmt.Errorf("load EQ filter: %s", C.GoString(C.eq_error(c.ptr)))
	}

	until := time.Now().Add(3 * time.Second)
	for C.eq_ready(c.ptr) == 0 {
		if time.Now().After(until) {
			return fmt.Errorf("timed out waiting for EQ sink")
		}
		if err := c.Pump(10); err != nil {
			return err
		}
	}
	return c.SetControls(gains, preamp)
}

// SetControls changes the live EQ. Gains are in dB, preamp is a linear multiplier.
func (c *Conn) SetControls(gains [10]float64, preamp float64) error {
	var cgains [10]C.float
	for i, gain := range gains {
		cgains[i] = C.float(gain)
	}
	if res := C.eq_apply(c.ptr, &cgains[0], C.float(preamp)); res < 0 {
		return fmt.Errorf("set EQ controls: PipeWire error %d", int(res))
	}
	return nil
}
