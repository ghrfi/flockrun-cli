package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

const usage = `usage: flockrun [flags] <lock-path> -- <command> [args...]`

type options struct {
	lockPath  string
	wait      time.Duration
	statusURL string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, cmdArgs, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "flockrun: %v\n", err)
		return 2
	}
	ctx := context.Background()
	lock, err := acquireLock(opts.lockPath, opts.wait)
	if err != nil {
		fmt.Fprintf(stderr, "flockrun: %v\n", err)
		return 1
	}
	defer func() {
		if err := lock.Release(); err != nil {
			fmt.Fprintf(stderr, "flockrun: %v\n", err)
		}
	}()
	if opts.statusURL != "" {
		if err := notify(ctx, opts.statusURL, "started"); err != nil {
			fmt.Fprintf(stderr, "flockrun: notify started: %v\n", err)
		}
	}
	code, err := runCommand(ctx, cmdArgs[0], cmdArgs[1:], stdout, stderr)
	state := "finished"
	if code != 0 {
		state = "failed"
	}
	if opts.statusURL != "" {
		if err := notify(ctx, opts.statusURL, state); err != nil {
			fmt.Fprintf(stderr, "flockrun: notify %s: %v\n", state, err)
		}
	}
	if err != nil {
		fmt.Fprintf(stderr, "flockrun: %v\n", err)
		return 1
	}
	return code
}

func parseArgs(args []string) (options, []string, error) {
	sep := -1
	for i, arg := range args {
		if arg == "--" {
			sep = i
			break
		}
	}
	if sep == -1 {
		return options{}, nil, errors.New("missing -- before command")
	}
	pre := args[:sep]
	cmd := args[sep+1:]
	if len(cmd) == 0 {
		return options{}, nil, errors.New("missing command")
	}
	fs := flag.NewFlagSet("flockrun", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	wait := fs.Duration("wait", 0, "time to wait for the lock")
	statusURL := fs.String("status-url", "", "optional HTTP endpoint for run state")
	if err := fs.Parse(pre); err != nil {
		return options{}, nil, err
	}
	rest := fs.Args()
	if len(rest) != 1 {
		return options{}, nil, errors.New("exactly one lock path is required")
	}
	if *wait < 0 {
		return options{}, nil, errors.New("wait must not be negative")
	}
	return options{lockPath: rest[0], wait: *wait, statusURL: *statusURL}, cmd, nil
}
