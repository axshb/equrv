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
	"fmt"
	"time"
	"unsafe"
)

type Conn struct{ ptr *C.struct_eq_backend }

func Connect() (*Conn, error) {
	ptr := C.eq_open()
	if ptr == nil {
		return nil, fmt.Errorf("connect to PipeWire: ensure PipeWire is running")
	}
	return &Conn{ptr}, nil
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

// StartFilter creates the EQurv sink. WirePlumber then routes audio for the
// default output through it.
func (c *Conn) StartFilter(gains [10]float64, preamp float64) error {
	args, err := filterConfig(gains, preamp)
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
