# hooksink

Webhook receivers usually hand payloads to a database or a queue. When the goal
is just to keep everything, a rotating append-only file is cheaper:
`hooksink` reads newline separated payloads from stdin and writes each one
as a JSON string line into `inbox/payload-NNNN.log`.

## Behaviour

- Every payload becomes exactly one line, so embedded newlines and quotes survive a round trip.
- A new file starts when the next record would push the active file past `--max-bytes`.
- Restarting reopens the newest file when it still has room instead of starting a fresh one.
- Empty lines are skipped and every record is flushed before exit.
- No network code and no state beyond the directory itself.

## Usage

```
hooksink --dir inbox --max-bytes 1048576 < payloads.ndjson
```

Sample run:

```
$ printf '{"id":1}\n{"id":2}\n' | hooksink --dir inbox --max-bytes 64
2 records, 12 bytes in inbox/payload-0001.log
```

Payload file after the run:

```
"{\"id\":1}"
"{\"id\":2}"
```

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--dir` | `inbox` | directory that holds the append-only files |
| `--max-bytes` | `1048576` | rotate once the active file passes this budget |
| `--quiet` | `false` | skip the summary line on exit |

## Caveats

- Rotation is checked before writing, so one oversized record can exceed the budget alone.
- Files are never deleted; retention belongs to whatever consumes the directory.
- Records are not fsynced individually.

## Tests

```
go test ./...
```
