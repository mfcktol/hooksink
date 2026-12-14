package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeAll(t *testing.T, sink *Sink, records ...string) {
	t.Helper()
	for _, record := range records {
		if err := sink.Write([]byte(record)); err != nil {
			t.Fatalf("write %q: %v", record, err)
		}
	}
}

func segmentBodies(t *testing.T, dir string) []string {
	t.Helper()
	files, err := SegmentFiles(dir)
	if err != nil {
		t.Fatalf("list segments: %v", err)
	}
	bodies := make([]string, 0, len(files))
	for _, file := range files {
		body, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		bodies = append(bodies, string(body))
	}
	return bodies
}

func TestWriteAppendsSingleSegment(t *testing.T) {
	dir := t.TempDir()
	sink, err := NewSink(dir, 4096)
	if err != nil {
		t.Fatalf("new sink: %v", err)
	}
	writeAll(t, sink, `{"id":"evt_1"}`, `{"id":"evt_2"}`)
	if err := sink.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	files, err := SegmentFiles(dir)
	if err != nil {
		t.Fatalf("list segments: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("got %d segments, want 1", len(files))
	}
	if filepath.Base(files[0]) != "segment-000001.jsonl" {
		t.Fatalf("unexpected segment name %q", filepath.Base(files[0]))
	}
	want := `{"id":"evt_1"}` + "\n" + `{"id":"evt_2"}` + "\n"
	if got := segmentBodies(t, dir)[0]; got != want {
		t.Fatalf("segment body = %q, want %q", got, want)
	}
}

func TestRotatesAtSizeBound(t *testing.T) {
	dir := t.TempDir()
	sink, err := NewSink(dir, 40)
	if err != nil {
		t.Fatalf("new sink: %v", err)
	}
	writeAll(t, sink, `{"id":"a"}`, `{"id":"b"}`, `{"id":"c"}`, `{"id":"d"}`)
	if err := sink.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	bodies := segmentBodies(t, dir)
	if len(bodies) != 2 {
		t.Fatalf("got %d segments, want 2", len(bodies))
	}
	if got := strings.Count(bodies[0], "\n"); got != 3 {
		t.Fatalf("first segment holds %d records, want 3", got)
	}
	if want := `{"id":"d"}` + "\n"; bodies[1] != want {
		t.Fatalf("second segment = %q, want %q", bodies[1], want)
	}
}

func TestReopenContinuesSequence(t *testing.T) {
	dir := t.TempDir()
	first, err := NewSink(dir, 1024)
	if err != nil {
		t.Fatalf("new sink: %v", err)
	}
	writeAll(t, first, `{"id":"evt_1"}`)
	if err := first.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	second, err := NewSink(dir, 1024)
	if err != nil {
		t.Fatalf("new sink: %v", err)
	}
	writeAll(t, second, `{"id":"evt_2"}`)
	if err := second.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	files, err := SegmentFiles(dir)
	if err != nil {
		t.Fatalf("list segments: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("got %d segments, want 2", len(files))
	}
	if filepath.Base(files[1]) != "segment-000002.jsonl" {
		t.Fatalf("unexpected second segment %q", filepath.Base(files[1]))
	}
}

func TestWriteRejectsEmptyRecord(t *testing.T) {
	dir := t.TempDir()
	sink, err := NewSink(dir, 1024)
	if err != nil {
		t.Fatalf("new sink: %v", err)
	}
	defer sink.Close()
	if err := sink.Write(nil); err != ErrEmptyRecord {
		t.Fatalf("err = %v, want ErrEmptyRecord", err)
	}
}

func TestNewSinkRejectsNonPositiveBound(t *testing.T) {
	if _, err := NewSink(t.TempDir(), 0); err == nil {
		t.Fatal("expected error for zero bound")
	}
}

func TestCloseIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	sink, err := NewSink(dir, 1024)
	if err != nil {
		t.Fatalf("new sink: %v", err)
	}
	writeAll(t, sink, `{"id":"evt_1"}`)
	if err := sink.Close(); err != nil {
		t.Fatalf("first close: %v", err)
	}
	if err := sink.Close(); err != nil {
		t.Fatalf("second close: %v", err)
	}
	if err := sink.Write([]byte(`{"id":"evt_2"}`)); err == nil {
		t.Fatal("expected error after close")
	}
}
