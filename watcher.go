package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type FileState struct {
	Size    int64
	ModTime time.Time
}

type ChangeEvent struct {
	Path string
	Kind string
	At   time.Time
}

func Snapshot(root string) (map[string]FileState, error) {
	states := make(map[string]FileState)
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		states[filepath.ToSlash(rel)] = FileState{Size: info.Size(), ModTime: info.ModTime()}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return states, nil
}

func Diff(prev, next map[string]FileState, now time.Time) []ChangeEvent {
	events := make([]ChangeEvent, 0)
	for path, state := range next {
		old, ok := prev[path]
		if !ok {
			events = append(events, ChangeEvent{Path: path, Kind: "created", At: now})
			continue
		}
		if old.Size != state.Size || !old.ModTime.Equal(state.ModTime) {
			events = append(events, ChangeEvent{Path: path, Kind: "modified", At: now})
		}
	}
	for path := range prev {
		if _, ok := next[path]; !ok {
			events = append(events, ChangeEvent{Path: path, Kind: "removed", At: now})
		}
	}
	sort.Slice(events, func(i, j int) bool {
		if events[i].Path == events[j].Path {
			return events[i].Kind < events[j].Kind
		}
		return events[i].Path < events[j].Path
	})
	return events
}

type Debouncer struct {
	delay   time.Duration
	pending map[string]ChangeEvent
	last    time.Time
}

func NewDebouncer(delay time.Duration) *Debouncer {
	if delay < 0 {
		delay = 0
	}
	return &Debouncer{delay: delay, pending: make(map[string]ChangeEvent)}
}

func (d *Debouncer) Add(ev ChangeEvent) {
	if d.pending == nil {
		d.pending = make(map[string]ChangeEvent)
	}
	d.pending[ev.Path] = ev
	if ev.At.After(d.last) {
		d.last = ev.At
	}
}

func (d *Debouncer) Ready(now time.Time) []ChangeEvent {
	if len(d.pending) == 0 {
		return nil
	}
	if now.Sub(d.last) < d.delay {
		return nil
	}
	out := make([]ChangeEvent, 0, len(d.pending))
	for _, ev := range d.pending {
		out = append(out, ev)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	d.pending = make(map[string]ChangeEvent)
	return out
}

func (d *Debouncer) Len() int {
	return len(d.pending)
}

type WatchOptions struct {
	Root     string
	Debounce time.Duration
	Interval time.Duration
	Out      io.Writer
}

func Watch(ctx context.Context, opts WatchOptions) error {
	if opts.Interval <= 0 {
		opts.Interval = 100 * time.Millisecond
	}
	if opts.Out == nil {
		opts.Out = os.Stdout
	}
	prev, err := Snapshot(opts.Root)
	if err != nil {
		return err
	}
	deb := NewDebouncer(opts.Debounce)
	ticker := time.NewTicker(opts.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case now := <-ticker.C:
			next, err := Snapshot(opts.Root)
			if err != nil {
				continue
			}
			for _, ev := range Diff(prev, next, now) {
				deb.Add(ev)
			}
			prev = next
			for _, ev := range deb.Ready(now) {
				fmt.Fprintf(opts.Out, "%s %s\n", ev.Kind, ev.Path)
			}
		}
	}
}
