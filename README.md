# flockrun-cli

Small helper for cron jobs that must not overlap. It takes an advisory `flock` on a lock file, runs one command while holding it, and releases the lock when the command exits.

## What it does
- Opens or creates the lock path with mode `0644` and takes a non-blocking `flock`.
- Waits and retries every 50ms when `--wait` is set; zero wait fails fast.
- Writes the current holder PID into the lock file for quick inspection.
- Runs the command with inherited stdout and stderr, then mirrors its exit code.
- Sends optional JSON state posts to `--status-url` before and after the command.
- Returns 2 for bad usage, 1 for lock or setup errors, and the child code otherwise.

## Usage
```sh
go build -o flockrun .
./flockrun /tmp/job.lock -- ./job.sh
./flockrun --wait 10s /tmp/job.lock -- /usr/local/bin/backup
./flockrun --status-url http://127.0.0.1:9090/hook /tmp/job.lock -- ./job.sh
```

The lock file contains the PID of the current holder. Status posts use `{"state":"started"}` and then `{"state":"finished"}` or `{"state":"failed"}`.

## Caveats
- Advisory only: every writer must use the same lock path.
- The lock is held until the child exits; release happens in a deferred call.
- `--wait` polls instead of using a blocking kernel wait, so timing is approximate.
- Status posts are best effort; failures go to stderr and do not change the child exit code.
- Uses Unix `flock`; Windows is not supported.

## Tests
```sh
go test ./...
go vet ./...
```
