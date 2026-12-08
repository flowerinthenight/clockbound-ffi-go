package clockbound

import (
	"errors"
	"fmt"
	"time"
)

// ErrClientClosed is returned when Now is called after Close.
var ErrClientClosed = errors.New("clockbound: client is closed")

// ClockStatus mirrors clockbound_clock_status from ClockBound 3.0.
type ClockStatus int

const (
	ClockStatusUnknown ClockStatus = iota
	ClockStatusSynchronized
	ClockStatusFreeRunning
	ClockStatusDisrupted
)

var ClockStatusName = map[ClockStatus]string{
	ClockStatusUnknown:      "UNKNOWN",
	ClockStatusSynchronized: "SYNCHRONIZED",
	ClockStatusFreeRunning:  "FREE_RUNNING",
	ClockStatusDisrupted:    "DISRUPTED",
}

func (cs ClockStatus) String() string {
	if name, ok := ClockStatusName[cs]; ok {
		return name
	}
	return fmt.Sprintf("UNKNOWN(%d)", int(cs))
}

// ClockBoundErrorKind mirrors clockbound_err_kind from ClockBound 3.0.
type ClockBoundErrorKind int

const (
	ClockBoundErrorKindNone ClockBoundErrorKind = iota
	ClockBoundErrorKindSyscall
	ClockBoundErrorKindSegmentNotInitialized
	ClockBoundErrorKindSegmentMalformed
	ClockBoundErrorKindCausalityBreach
	ClockBoundErrorKindSegmentVersionNotSupported
)

var ClockBoundErrorKindName = map[ClockBoundErrorKind]string{
	ClockBoundErrorKindNone:                        "NONE",
	ClockBoundErrorKindSyscall:                     "ERR_SYSCALL",
	ClockBoundErrorKindSegmentNotInitialized:       "ERR_SEGMENT_NOT_INITIALIZED",
	ClockBoundErrorKindSegmentMalformed:            "ERR_SEGMENT_MALFORMED",
	ClockBoundErrorKindCausalityBreach:             "ERR_CAUSALITY_BREACH",
	ClockBoundErrorKindSegmentVersionNotSupported:  "ERR_SEGMENT_VERSION_NOT_SUPPORTED",
}

func (e ClockBoundErrorKind) String() string {
	if name, ok := ClockBoundErrorKindName[e]; ok {
		return name
	}
	return fmt.Sprintf("ERR_UNKNOWN(%d)", int(e))
}

// ClockBoundError represents a structured error returned by libclockbound.
type ClockBoundError struct {
	Kind   ClockBoundErrorKind
	Errno  int
	Detail string
}

func (e *ClockBoundError) Error() string {
	if e.Detail != "" && e.Errno != 0 {
		return fmt.Sprintf("clockbound %s (errno=%d): %s", e.Kind, e.Errno, e.Detail)
	}
	if e.Detail != "" {
		return fmt.Sprintf("clockbound %s: %s", e.Kind, e.Detail)
	}
	if e.Errno != 0 {
		return fmt.Sprintf("clockbound %s (errno=%d)", e.Kind, e.Errno)
	}
	return fmt.Sprintf("clockbound %s", e.Kind)
}

// Now represents a bounded timestamp interval [Earliest, Latest] from ClockBound.
// True physical time lies within [Earliest, Latest] when Status permits.
type Now struct {
	Earliest time.Time
	Latest   time.Time
	Status   ClockStatus
}
