# Sink design notes

## Ordering

The sink is a single writer. Records are appended in the order the scanner
yields them, and the CLI never reorders or batches across lines. Two processes
pointed at the same directory can still interleave appends, so the directory is
treated as owned by one process.

## Rotation arithmetic

The decision compares the current size plus the pending line against the bound.
Because the check runs before the write, the active segment always holds at
least one record and never splits a record across files. A record longer than
the bound lands in a fresh segment on its own, which is the only case where a
file exceeds the configured limit.

## Durability

Each append is flushed through the buffered writer before Write returns. That
gives ordering and process-crash safety for acknowledged records; it does not
fsync, so a machine-level crash can still lose the tail of the last segment.

## Known gaps

No retention or compaction, no checksums, and no reader. Consumers are expected
to tail the segment files in name order.
