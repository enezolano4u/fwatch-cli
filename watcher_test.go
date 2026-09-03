package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSnapshotAndDiff(t *testing.T) {
	root := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("keep.txt", "one")
	write("change.txt", "a")
	write("drop.txt", "x")
	prev, err := Snapshot(root)
	if err != nil {
		t.Fatal(err)
	}
	write("change.txt", "a much longer body")
	if err := os.Remove(filepath.Join(root, "drop.txt")); err != nil {
		t.Fatal(err)
	}
	write("new.txt", "n")
	next, err := Snapshot(root)
	if err != nil {
		t.Fatal(err)
	}
	events := Diff(prev, next, time.Unix(10, 0))
	got := make(map[string]string)
	for _, ev := range events {
		got[ev.Path] = ev.Kind
	}
	want := map[string]string{"change.txt": "modified", "drop.txt": "removed", "new.txt": "created"}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for path, kind := range want {
		if got[path] != kind {
			t.Errorf("%s: got %q want %q", path, got[path], kind)
		}
	}
}

func TestDebouncerWaitsForQuiet(t *testing.T) {
	d := NewDebouncer(200 * time.Millisecond)
	base := time.Unix(100, 0)
	d.Add(ChangeEvent{Path: "a.txt", Kind: "created", At: base})
	if got := d.Ready(base.Add(100 * time.Millisecond)); got != nil {
		t.Fatalf("early flush: %v", got)
	}
	d.Add(ChangeEvent{Path: "b.txt", Kind: "modified", At: base.Add(150 * time.Millisecond)})
	got := d.Ready(base.Add(400 * time.Millisecond))
	if len(got) != 2 {
		t.Fatalf("got %d events", len(got))
	}
	if got[0].Path != "a.txt" || got[1].Path != "b.txt" {
		t.Fatalf("unexpected order: %v", got)
	}
}

func TestParseArgsInterspersed(t *testing.T) {
	cfg, err := parseArgs([]string{"src/", "--debounce", "250ms", "--interval=50ms"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Root != "src/" {
		t.Fatalf("root = %q", cfg.Root)
	}
	if cfg.Debounce != 250*time.Millisecond {
		t.Fatalf("debounce = %s", cfg.Debounce)
	}
	if cfg.Interval != 50*time.Millisecond {
		t.Fatalf("interval = %s", cfg.Interval)
	}
	if _, err := parseArgs([]string{"--debounce", "bad", "src"}); err == nil {
		t.Fatal("expected bad duration error")
	}
}
