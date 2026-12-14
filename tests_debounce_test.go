package main

import (
	"testing"
	"time"
)

func TestDebouncerFlushesSinglePath(t *testing.T) {
	d := NewDebouncer(100 * time.Millisecond)
	base := time.Unix(100, 0)
	d.Add(ChangeEvent{Path: "ssh/config", Kind: "modified", At: base})
	d.Add(ChangeEvent{Path: "ssh/config", Kind: "created", At: base.Add(20 * time.Millisecond)})
	got := d.Ready(base.Add(150 * time.Millisecond))
	if len(got) != 1 {
		t.Fatalf("got %d events", len(got))
	}
	if got[0].Kind != "created" {
		t.Fatalf("kind = %q", got[0].Kind)
	}
}
