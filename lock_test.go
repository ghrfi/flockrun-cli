package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAcquireWritesPID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "job.lock")
	lock, err := acquireLock(path, 0)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	defer lock.Release()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read lock: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("lock file is empty")
	}
}

func TestLockContention(t *testing.T) {
	path := filepath.Join(t.TempDir(), "job.lock")
	first, err := acquireLock(path, 0)
	if err != nil {
		t.Fatalf("first acquire: %v", err)
	}
	defer first.Release()
	start := time.Now()
	second, err := acquireLock(path, 120*time.Millisecond)
	if second != nil {
		second.Release()
	}
	if !errors.Is(err, ErrLocked) {
		t.Fatalf("expected ErrLocked, got %v", err)
	}
	if time.Since(start) < 80*time.Millisecond {
		t.Fatalf("returned too quickly: %s", time.Since(start))
	}
}
