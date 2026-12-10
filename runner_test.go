package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestParseArgs(t *testing.T) {
	opts, cmd, err := parseArgs([]string{"--wait", "2s", "/tmp/job.lock", "--", "sh", "-c", "echo ok"})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if opts.lockPath != "/tmp/job.lock" {
		t.Fatalf("lock path = %q", opts.lockPath)
	}
	if opts.wait != 2*time.Second {
		t.Fatalf("wait = %s", opts.wait)
	}
	if len(cmd) != 3 || cmd[0] != "sh" {
		t.Fatalf("command = %#v", cmd)
	}
}

func TestParseArgsRequiresSeparator(t *testing.T) {
	if _, _, err := parseArgs([]string{"/tmp/job.lock"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestRunCommandExitCode(t *testing.T) {
	var out, errOut bytes.Buffer
	code, err := runCommand(context.Background(), "sh", []string{"-c", "printf ok; exit 3"}, &out, &errOut)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if code != 3 {
		t.Fatalf("code = %d", code)
	}
	if out.String() != "ok" {
		t.Fatalf("stdout = %q", out.String())
	}
}

func TestNotifyPostsState(t *testing.T) {
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		body = string(data)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	if err := notify(context.Background(), server.URL, "started"); err != nil {
		t.Fatalf("notify: %v", err)
	}
	if !strings.Contains(body, `"started"`) {
		t.Fatalf("body = %q", body)
	}
}
