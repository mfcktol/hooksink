package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Segment files are named segment-000001.jsonl, segment-000002.jsonl, and so
// on; the six digit field keeps lexical and numeric order aligned.
const (
	segmentPrefix = "segment-"
	segmentSuffix = ".jsonl"
)

// ErrEmptyRecord is returned for zero-length payloads. The CLI filters blank
// lines before they reach the sink, so this guards direct callers.
var ErrEmptyRecord = errors.New("sink: empty record")

// Sink appends newline-delimited records to segment files inside dir and
// rotates once the active segment reaches maxBytes.
type Sink struct {
	dir      string
	maxBytes int64

	mu     sync.Mutex
	file   *os.File
	writer *bufio.Writer
	size   int64
	closed bool
}

// NewSink creates dir when missing and returns a sink that rotates at
// maxBytes. No file is opened until the first write.
func NewSink(dir string, maxBytes int64) (*Sink, error) {
	if maxBytes <= 0 {
		return nil, fmt.Errorf("sink: max bytes must be positive, got %d", maxBytes)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("sink: create dir: %w", err)
	}
	return &Sink{dir: dir, maxBytes: maxBytes}, nil
}

// Write appends one record and its trailing newline, flushing the buffer so an
// acknowledged record survives a process crash.
func (s *Sink) Write(record []byte) error {
	if len(record) == 0 {
		return ErrEmptyRecord
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errors.New("sink: closed")
	}
	line := make([]byte, len(record)+1)
	copy(line, record)
	line[len(record)] = '\n'
	if s.writer == nil {
		if err := s.open(); err != nil {
			return err
		}
	}
	if s.size > 0 && s.size+int64(len(line)) > s.maxBytes {
		if err := s.rotate(); err != nil {
			return err
		}
	}
	if _, err := s.writer.Write(line); err != nil {
		return err
	}
	s.size += int64(len(line))
	return s.writer.Flush()
}

// Close flushes and releases the active segment. Calling it twice is safe.
func (s *Sink) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	return s.closeActive()
}

func (s *Sink) open() error {
	seq, err := nextSeq(s.dir)
	if err != nil {
		return err
	}
	path := filepath.Join(s.dir, segmentName(seq))
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return err
	}
	s.file = file
	s.writer = bufio.NewWriter(file)
	s.size = info.Size()
	return nil
}

func (s *Sink) rotate() error {
	if err := s.closeActive(); err != nil {
		return err
	}
	return s.open()
}

func (s *Sink) closeActive() error {
	if s.writer == nil {
		return nil
	}
	flushErr := s.writer.Flush()
	closeErr := s.file.Close()
	s.writer = nil
	s.file = nil
	s.size = 0
	if flushErr != nil {
		return flushErr
	}
	return closeErr
}

func segmentName(seq int) string {
	return fmt.Sprintf("%s%06d%s", segmentPrefix, seq, segmentSuffix)
}

// SegmentFiles lists the segment files in dir ordered by sequence number.
func SegmentFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if _, ok := parseSegment(entry.Name()); ok {
			paths = append(paths, filepath.Join(dir, entry.Name()))
		}
	}
	sort.Strings(paths)
	return paths, nil
}

func parseSegment(name string) (int, bool) {
	if !strings.HasPrefix(name, segmentPrefix) || !strings.HasSuffix(name, segmentSuffix) {
		return 0, false
	}
	digits := strings.TrimSuffix(strings.TrimPrefix(name, segmentPrefix), segmentSuffix)
	seq, err := strconv.Atoi(digits)
	if err != nil || seq < 1 {
		return 0, false
	}
	return seq, true
}

func nextSeq(dir string) (int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}
	highest := 0
	for _, entry := range entries {
		if seq, ok := parseSegment(entry.Name()); ok && seq > highest {
			highest = seq
		}
	}
	return highest + 1, nil
}
