package clockbound

import (
	"strings"
	"testing"
)

func TestClockStatusStrings(t *testing.T) {
	cases := map[ClockStatus]string{
		ClockStatusUnknown:      "UNKNOWN",
		ClockStatusSynchronized: "SYNCHRONIZED",
		ClockStatusFreeRunning:  "FREE_RUNNING",
		ClockStatusDisrupted:    "DISRUPTED",
	}
	for s, want := range cases {
		if got := s.String(); got != want {
			t.Errorf("ClockStatus(%d).String() = %q; want %q", s, got, want)
		}
	}
}

func TestClockBoundErrorKindStrings(t *testing.T) {
	cases := map[ClockBoundErrorKind]string{
		ClockBoundErrorKindNone:                       "NONE",
		ClockBoundErrorKindSyscall:                    "ERR_SYSCALL",
		ClockBoundErrorKindSegmentNotInitialized:      "ERR_SEGMENT_NOT_INITIALIZED",
		ClockBoundErrorKindSegmentMalformed:           "ERR_SEGMENT_MALFORMED",
		ClockBoundErrorKindCausalityBreach:            "ERR_CAUSALITY_BREACH",
		ClockBoundErrorKindSegmentVersionNotSupported: "ERR_SEGMENT_VERSION_NOT_SUPPORTED",
	}
	for k, want := range cases {
		if got := k.String(); got != want {
			t.Errorf("ClockBoundErrorKind(%d).String() = %q; want %q", k, got, want)
		}
	}
}

func TestClockBoundErrorFormatting(t *testing.T) {
	err := &ClockBoundError{
		Kind:   ClockBoundErrorKindSyscall,
		Errno:  2,
		Detail: "shm file not found",
	}
	msg := err.Error()
	for _, sub := range []string{"ERR_SYSCALL", "errno=2", "shm file not found"} {
		if !strings.Contains(msg, sub) {
			t.Errorf("Error() = %q; want substring %q", msg, sub)
		}
	}
}
