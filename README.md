# hooksink

A webhook sink that reads newline-delimited JSON records from standard input
and appends them to size-bounded segment files. Every record is flushed to disk
before the next one is read, so segment order matches arrival order.

## Quick start

```sh
git clone https://github.com/mfcktol/hooksink
cd hooksink
go run . --dir inbox --max-bytes 1048576 < payloads.jsonl
```

```text
accepted 3 records into inbox
```

```sh
ls inbox
```

```text
segment-000001.jsonl
```

## How it works

The CLI scans input with a `bufio.Scanner` whose buffer is capped at 1 MiB per
line, skips blank lines, and hands each remaining line to the sink. The sink
keeps one buffered writer on the active segment and flushes after every append.

Rotation happens before the write: when the active file already holds data and
`size + len(record) > max-bytes`, the writer closes the segment, increments the
sequence number, and opens the next file. A record larger than the bound is
written alone, so a segment can exceed the bound by at most one record length.

Segment names are zero padded to six digits. On start the writer scans the
directory for the highest existing number and continues from there, which makes
restarts safe as long as one process owns the directory.

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--dir` | `inbox` | Directory holding `segment-NNNNNN.jsonl`; created when missing. |
| `--max-bytes` | `1048576` | Size bound for the active segment before rotation. |

## Input and output

Input is one JSON object per line; the sink stores the bytes verbatim.

```text
{"id":"evt_1","type":"invoice.paid"}
{"id":"evt_2","type":"invoice.paid"}
```

```text
inbox/segment-000001.jsonl:
{"id":"evt_1","type":"invoice.paid"}
{"id":"evt_2","type":"invoice.paid"}
```

Standard output reports the accepted count on success. Unreadable input, an
unwritable directory, or an invalid bound prints to standard error and exits 1.

## Project layout

- `main.go` — flag parsing and the record loop.
- `sink.go` — segment naming, rotation, and the buffered writer.
- `sink_test.go`, `main_test.go` — rotation, restart, and CLI behaviour.
- `docs/design.md` — notes on ordering and durability.

## Development and tests

```sh
go vet ./...
go test ./...
```

## Limitations

One process per directory; concurrent writers can race on segment numbering.
No compression, no retention policy, and no acknowledgement beyond a flushed
write. Released under the MIT license.
