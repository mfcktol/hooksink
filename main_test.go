package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunAcceptsRecords(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	input := strings.NewReader(`{"id":"evt_1"}` + "\n\n" + `{"id":"evt_2"}` + "\n")
	if err := run([]string{"--dir", dir, "--max-bytes", "1024"}, input, &out); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out.String(), "accepted 2 records") {
		t.Fatalf("unexpected output %q", out.String())
	}
	bodies := segmentBodies(t, dir)
	if len(bodies) != 1 {
		t.Fatalf("got %d segments, want 1", len(bodies))
	}
	want := `{"id":"evt_1"}` + "\n" + `{"id":"evt_2"}` + "\n"
	if bodies[0] != want {
		t.Fatalf("segment body = %q, want %q", bodies[0], want)
	}
}

func TestRunRejectsUnknownFlag(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"--nope"}, strings.NewReader(""), &out); err == nil {
		t.Fatal("expected error for unknown flag")
	}
}

func TestRunRejectsZeroBound(t *testing.T) {
	var out bytes.Buffer
	err := run([]string{"--dir", t.TempDir(), "--max-bytes", "0"}, strings.NewReader(""), &out)
	if err == nil {
		t.Fatal("expected error for zero bound")
	}
}
