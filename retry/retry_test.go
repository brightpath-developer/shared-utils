package retry

import (
	"errors"
	"testing"
)

func TestDoStopsOnSuccess(t *testing.T) {
	n := 0
	err := Do(3, 0, func() error { n++; return nil })
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
}

func TestDoReturnsLastError(t *testing.T) {
	err := Do(2, 0, func() error { return errors.New("boom") })
	if err == nil {
		t.Fatal("want error")
	}
}
