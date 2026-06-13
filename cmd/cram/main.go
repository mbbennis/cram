package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/mbbennis/cram/internal/config"
	"github.com/mbbennis/cram/internal/session"
	"github.com/mbbennis/cram/internal/source"
	"github.com/mbbennis/cram/internal/source/env"
	"github.com/mbbennis/cram/internal/source/keyring"
	"github.com/mbbennis/cram/internal/tui"
)

// sources is the set of credential sources this binary supports. To add a
// new source: add a subpackage under internal/source and a line here.
var sources = map[string]source.Resolver{
	env.Name:     env.Resolver,
	keyring.Name: keyring.Resolver,
}

const defaultConfigPath = "cram.yaml"

const usage = `cram — memorize creds through repetition

Usage:
  cram [flags]

Flags:
  --config PATH         Config file (default: ./cram.yaml)
  -i, --iterations N    Deck repeats this session
  -a, --attempts N      Cap per-secret attempts (0 = unlimited)
  --shuffle             Shuffle deck per iteration (default on)
  --no-shuffle          Disable shuffling
  -h, --help            Print this help and exit
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "cram:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	var (
		cfgPath    string
		iterations int
		attempts   int
		shuffle    bool
		noShuffle  bool
	)

	fs := flag.NewFlagSet("cram", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = func() { fmt.Fprint(os.Stderr, usage) }

	fs.StringVar(&cfgPath, "config", defaultConfigPath, "config file path")
	fs.IntVar(&iterations, "iterations", 0, "deck repeats this session")
	fs.IntVar(&iterations, "i", 0, "(short for --iterations)")
	fs.IntVar(&attempts, "attempts", 0, "cap per-secret attempts (0 = unlimited)")
	fs.IntVar(&attempts, "a", 0, "(short for --attempts)")
	fs.BoolVar(&shuffle, "shuffle", false, "shuffle deck per iteration")
	fs.BoolVar(&noShuffle, "no-shuffle", false, "disable shuffling")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}

	provided := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { provided[f.Name] = true })

	if provided["shuffle"] && provided["no-shuffle"] {
		return errors.New("--shuffle and --no-shuffle are mutually exclusive")
	}

	cfg, err := config.Load(cfgPath, sources)
	if err != nil {
		return err
	}

	settings := cfg.Settings

	if provided["iterations"] || provided["i"] {
		if iterations < 1 {
			return errors.New("--iterations must be >= 1")
		}
		settings.Iterations = iterations
	}
	if provided["attempts"] || provided["a"] {
		if attempts < 0 {
			return errors.New("--attempts must be >= 0")
		}
		settings.Attempts = attempts
	}
	if provided["shuffle"] {
		settings.Shuffle = true
	}
	if provided["no-shuffle"] {
		settings.Shuffle = false
	}

	deck := session.BuildDeck(cfg.Secrets, settings.Iterations, settings.Shuffle)

	app := tui.New(deck, tui.Settings{
		Iterations: settings.Iterations,
		Attempts:   settings.Attempts,
		Shuffle:    settings.Shuffle,
	})

	prog := tea.NewProgram(app, tea.WithAltScreen())
	_, err = prog.Run()
	return err
}
