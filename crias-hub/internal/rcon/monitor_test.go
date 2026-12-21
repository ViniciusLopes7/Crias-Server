package rcon

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

func TestMonitor(t *testing.T) {
	for _, seconds := range []int{-1, 1, 4, 11, 61} {
		if Chunky(t.Context(), "", 0, seconds, io.Discard) == nil {
			t.Fatal(seconds)
		}
	}
	var out bytes.Buffer
	calls := 0
	err := monitor(t.Context(), time.Nanosecond, &out, func() (string, error) {
		calls++
		if calls == 3 {
			return "50%", nil
		}
		if calls > 6 {
			t.Fatal("unbounded retries")
		}
		return "", errors.New("offline")
	})
	if err == nil || calls != 6 || !bytes.Contains(out.Bytes(), []byte("50%")) {
		t.Fatal(err, calls, out.String())
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if err = monitor(ctx, time.Hour, &out, func() (string, error) { cancel(); return "", ctx.Err() }); err != nil {
		t.Fatal(err)
	}
}
