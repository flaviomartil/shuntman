package main

import (
	"os"
	"path/filepath"
	"testing"
)

// findRobosled finds an executable robosled in ~/.local/bin first, then on
// PATH, and never a binary under any other name. The system dirs it also
// reads are outside the test's control: a case they would answer is skipped.
func TestFindRobosled(t *testing.T) {
	for _, dir := range []string{"/opt/homebrew/bin", "/usr/local/bin"} {
		if _, err := os.Stat(filepath.Join(dir, "robosled")); err == nil {
			t.Skipf("%s holds a robosled", dir)
		}
	}
	exe := func(path string) string {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		return path
	}
	home, onPath := t.TempDir(), t.TempDir()
	t.Setenv("PATH", onPath)
	exe(filepath.Join(home, ".local", "bin", "coreslot"))
	exe(filepath.Join(onPath, "coreslot"))
	if got := findRobosled(home); got != "" {
		t.Fatalf("found %q with only another program installed, want none", got)
	}
	want := exe(filepath.Join(onPath, "robosled"))
	if got := findRobosled(home); got != want {
		t.Fatalf("found %q, want the one on PATH %q", got, want)
	}
	want = exe(filepath.Join(home, ".local", "bin", "robosled"))
	if got := findRobosled(home); got != want {
		t.Fatalf("found %q, want %q before PATH", got, want)
	}
}
