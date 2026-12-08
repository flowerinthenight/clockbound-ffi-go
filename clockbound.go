//go:build cgo

package clockbound

import (
	"sync"
	"time"
	"unsafe"
)

// #cgo CFLAGS: -g -Wall
// #cgo LDFLAGS: -lclockbound
// #include <stdlib.h>
// #include "cb_ffi.h"
import "C"

// Client represents an independent connection to ClockBound 3.0's shared memory
// segments via libclockbound. Access to the underlying clockbound_ctx is
// serialized with a mutex, making Client safe for concurrent use from multiple
// goroutines without spawning background goroutines or pinning OS threads.
type Client struct {
	mu  sync.Mutex
	ctx unsafe.Pointer
}

// New opens a ClockBound 3.0 client using the default shared memory paths
// (/var/run/clockbound/shm1 and /dev/vmclock0). It is an alias for Open.
func New() (*Client, error) {
	return Open()
}

// Open opens a ClockBound 3.0 client using the default shared memory paths.
func Open() (*Client, error) {
	var errInfo C.cb_err_info
	ctx := C.cb_open(&errInfo)
	if ctx == nil {
		return nil, toGoError(&errInfo)
	}
	return &Client{ctx: ctx}, nil
}

// OpenWith opens a ClockBound 3.0 client using explicit ClockBound and VMClock
// shared memory paths.
func OpenWith(clockboundShmPath, vmclockShmPath string) (*Client, error) {
	cCbPath := C.CString(clockboundShmPath)
	cVmPath := C.CString(vmclockShmPath)
	defer C.free(unsafe.Pointer(cCbPath))
	defer C.free(unsafe.Pointer(cVmPath))

	var errInfo C.cb_err_info
	ctx := C.cb_open_with(cCbPath, cVmPath, &errInfo)
	if ctx == nil {
		return nil, toGoError(&errInfo)
	}
	return &Client{ctx: ctx}, nil
}

// Now retrieves a bounded timestamp interval and clock status from ClockBound.
func (c *Client) Now() (Now, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.ctx == nil {
		return Now{}, ErrClientClosed
	}

	var nowInfo C.cb_now_info
	var nowErr C.cb_err_info
	if rc := C.cb_now(c.ctx, &nowInfo, &nowErr); rc != 0 {
		return Now{}, toGoError(&nowErr)
	}

	return Now{
		Earliest: time.Unix(int64(nowInfo.earliest_s), int64(nowInfo.earliest_ns)).UTC(),
		Latest:   time.Unix(int64(nowInfo.latest_s), int64(nowInfo.latest_ns)).UTC(),
		Status:   ClockStatus(nowInfo.status),
	}, nil
}

// Close releases the underlying ClockBound context. Close is safe to call
// multiple times.
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.ctx == nil {
		return nil
	}

	var closeErr C.cb_err_info
	rc := C.cb_close(c.ctx, &closeErr)
	c.ctx = nil
	if rc != 0 {
		return toGoError(&closeErr)
	}
	return nil
}

func toGoError(info *C.cb_err_info) error {
	return &ClockBoundError{
		Kind:   ClockBoundErrorKind(info.kind),
		Errno:  int(info.sys_errno),
		Detail: C.GoString(&info.detail[0]),
	}
}
