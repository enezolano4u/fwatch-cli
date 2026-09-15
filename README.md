# fwatch-cli

fwatch-cli is a small Go command that watches a directory tree by polling file metadata and prints debounced change events. It is intended for local development loops where adding a filesystem notification dependency would be disproportionate.

## Quick start

Install from source when a module path is available:

```sh
go install github.com/enezolano4u/fwatch-cli@latest
```

Run it against a tree:

```sh
fwatch src/ --debounce 200ms
```

A session over an SSH configuration tree can produce output like:

```text
created src/ssh/config.d/10-hosts
modified src/ssh/config.d/10-hosts
removed src/ssh/config.d/20-old
```

The command keeps running until interrupted. Paths in the output are relative to the watched root.

## How it works

Each poll walks the tree and records the size and modification time of every regular file. The next snapshot is compared with the previous one to classify paths as created, modified, or removed. Events are held in a debouncer until no new event for a path has arrived for the configured delay; the pending set is then sorted and written to standard output.

Directories themselves are not emitted as events. A new file inside a directory appears as a created event once the file is visible to the poller.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--debounce` | `200ms` | Quiet period before pending events are printed |
| `--interval` | `100ms` | Delay between directory-tree snapshots |
| `-h`, `--help` | | Print usage |

Durations use Go syntax, such as `250ms`, `2s`, or `1m`.

## Output format

Each line contains an event kind and a slash-separated relative path:

```text
<created|modified|removed> <path>
```

Events are sorted by path before a batch is printed. A path that changes repeatedly within the debounce window is represented by its most recent event.

## Development

Run the tests with:

```sh
go test ./...
```

The implementation uses only the Go standard library. Polling is deliberate: it avoids platform-specific notification backends and cgo, at the cost of latency bounded by `--interval`.

## Limits

Polling observes metadata, so a rewrite that preserves both size and modification time may be missed. Very large trees increase the cost of each snapshot. The debouncer reduces duplicate output but does not provide an ordered event log.
