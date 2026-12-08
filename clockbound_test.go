//go:build cgo

package clockbound

import (
	"errors"
	"testing"
)

func TestOpenWithMissingSegmentFailsCleanly(t *testing.T) {
	client, err := OpenWith("/nonexistent/clockbound/shm1", "/nonexistent/vmclock0")
	if err == nil {
		_ = client.Close()
		t.Fatal("expected error when opening nonexistent SHM paths, got nil")
	}
	var cbErr *ClockBoundError
	if !errors.As(err, &cbErr) {
		t.Fatalf("expected *ClockBoundError, got %T: %v", err, err)
	}
	if cbErr.Kind == ClockBoundErrorKindNone {
		t.Fatalf("expected non-zero ClockBoundErrorKind, got %v", cbErr.Kind)
	}
}
