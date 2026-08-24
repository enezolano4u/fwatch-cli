package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

var errHelp = errors.New("help requested")

type Config struct {
	Root     string
	Debounce time.Duration
	Interval time.Duration
}

func parseArgs(args []string) (Config, error) {
	cfg := Config{Debounce: 200 * time.Millisecond, Interval: 100 * time.Millisecond}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			return cfg, errHelp
		case arg == "--debounce" || arg == "--interval":
			if i+1 >= len(args) {
				return cfg, fmt.Errorf("%s requires a duration", arg)
			}
			i++
			if err := setDuration(&cfg, arg, args[i]); err != nil {
				return cfg, err
			}
		case strings.HasPrefix(arg, "--debounce="):
			if err := setDuration(&cfg, "--debounce", strings.TrimPrefix(arg, "--debounce=")); err != nil {
				return cfg, err
			}
		case strings.HasPrefix(arg, "--interval="):
			if err := setDuration(&cfg, "--interval", strings.TrimPrefix(arg, "--interval=")); err != nil {
				return cfg, err
			}
		case strings.HasPrefix(arg, "-"):
			return cfg, fmt.Errorf("unknown flag %s", arg)
		default:
			if cfg.Root != "" {
				return cfg, fmt.Errorf("multiple roots: %s and %s", cfg.Root, arg)
			}
			cfg.Root = arg
		}
	}
	if cfg.Root == "" {
		return cfg, errors.New("root directory is required")
	}
	if cfg.Debounce < 0 {
		return cfg, errors.New("debounce must be non-negative")
	}
	if cfg.Interval <= 0 {
		return cfg, errors.New("interval must be positive")
	}
	return cfg, nil
}

func setDuration(cfg *Config, name, value string) error {
	d, err := time.ParseDuration(value)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	switch name {
	case "--debounce":
		cfg.Debounce = d
	case "--interval":
		cfg.Interval = d
	}
	return nil
}

func main() {
	cfg, err := parseArgs(os.Args[1:])
	if err != nil {
		if errors.Is(err, errHelp) {
			fmt.Fprintln(os.Stderr, usage)
			return
		}
		fmt.Fprintln(os.Stderr, "fwatch:", err)
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := Watch(ctx, WatchOptions{Root: cfg.Root, Debounce: cfg.Debounce, Interval: cfg.Interval, Out: os.Stdout}); err != nil {
		fmt.Fprintln(os.Stderr, "fwatch:", err)
		os.Exit(1)
	}
}

const usage = `usage: fwatch ROOT [--debounce DURATION] [--interval DURATION]

Watch ROOT recursively and print debounced change events.`
