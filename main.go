package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
)

// maxRecordBytes caps a single input line; anything larger fails the scan.
const maxRecordBytes = 1 << 20

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "hooksink:", err)
		os.Exit(1)
	}
}

// run scans newline-delimited records from stdin and forwards each one to the
// sink. Blank lines are skipped so trimmed exports can be piped in directly.
func run(args []string, stdin io.Reader, stdout io.Writer) error {
	flags := flag.NewFlagSet("hooksink", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	dir := flags.String("dir", "inbox", "directory that holds the segment files")
	maxBytes := flags.Int64("max-bytes", 1<<20, "size bound for the active segment")
	if err := flags.Parse(args); err != nil {
		return err
	}
	sink, err := NewSink(*dir, *maxBytes)
	if err != nil {
		return err
	}
	defer sink.Close()

	scanner := bufio.NewScanner(stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), maxRecordBytes)
	accepted := 0
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		if err := sink.Write(line); err != nil {
			return err
		}
		accepted++
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "accepted %d records into %s\n", accepted, *dir)
	return err
}
