// Package config loads, validates, and merges the cram YAML config.
package config

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/mbbennis/cram/internal/source"
)

const (
	defaultIterations = 1
	defaultAttempts   = 0
	defaultShuffle    = true
	defaultMask       = true
)

type rawDefaults struct {
	Iterations *int  `yaml:"iterations"`
	Attempts   *int  `yaml:"attempts"`
	Shuffle    *bool `yaml:"shuffle"`
	Mask       *bool `yaml:"mask"`
}

type rawSecret struct {
	Name   string  `yaml:"name"`
	Value  string  `yaml:"value"`
	Source *string `yaml:"source"`
	Mask   *bool   `yaml:"mask"`
}

type rawFile struct {
	Defaults *rawDefaults `yaml:"defaults"`
	Secrets  []rawSecret   `yaml:"secrets"`
}

// Secret is a single drillable item with all defaults resolved. Resolver is the
// source resolver chosen at load time from the map passed to Load.
type Secret struct {
	Name     string
	Value    string
	Resolver source.Resolver
	Mask     bool
}

// Settings holds session-level knobs after defaults + overrides have been merged.
type Settings struct {
	Iterations int
	Attempts   int
	Shuffle    bool
}

// Config is the fully-validated, defaults-merged config ready to drive a session.
type Config struct {
	Settings Settings
	Secrets  []Secret
}

// Load reads and validates the YAML config at path. sources is the set of
// resolvers available in this binary, keyed by their YAML token.
func Load(path string, sources map[string]source.Resolver) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	var raw rawFile
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return build(&raw, sources)
}

func build(raw *rawFile, sources map[string]source.Resolver) (*Config, error) {
	if len(raw.Secrets) == 0 {
		return nil, errors.New("config has no secrets")
	}

	iters := defaultIterations
	attempts := defaultAttempts
	shuffle := defaultShuffle
	mask := defaultMask

	if d := raw.Defaults; d != nil {
		if d.Iterations != nil {
			if *d.Iterations < 1 {
				return nil, errors.New("defaults.iterations: must be >= 1")
			}
			iters = *d.Iterations
		}
		if d.Attempts != nil {
			if *d.Attempts < 0 {
				return nil, errors.New("defaults.attempts: must be >= 0")
			}
			attempts = *d.Attempts
		}
		if d.Shuffle != nil {
			shuffle = *d.Shuffle
		}
		if d.Mask != nil {
			mask = *d.Mask
		}
	}

	seen := make(map[string]bool, len(raw.Secrets))
	secrets := make([]Secret, 0, len(raw.Secrets))
	for i, r := range raw.Secrets {
		if r.Name == "" {
			return nil, fmt.Errorf("secrets[%d]: name is required", i)
		}
		if r.Value == "" {
			return nil, fmt.Errorf("secrets[%d] (%s): value is required", i, r.Name)
		}
		if seen[r.Name] {
			return nil, fmt.Errorf("secrets[%d]: duplicate name %q", i, r.Name)
		}
		seen[r.Name] = true

		if r.Source == nil {
			return nil, fmt.Errorf("secrets[%d] (%s): source is required", i, r.Name)
		}
		src := *r.Source
		resolver, ok := sources[src]
		if !ok {
			return nil, fmt.Errorf("secrets[%d] (%s).source: invalid source %q (must be one of: %s)",
				i, r.Name, src, strings.Join(sortedNames(sources), ", "))
		}
		m := mask
		if r.Mask != nil {
			m = *r.Mask
		}
		secrets = append(secrets, Secret{
			Name:     r.Name,
			Value:    r.Value,
			Resolver: resolver,
			Mask:     m,
		})
	}

	return &Config{
		Settings: Settings{
			Iterations: iters,
			Attempts:   attempts,
			Shuffle:    shuffle,
		},
		Secrets: secrets,
	}, nil
}

func sortedNames(sources map[string]source.Resolver) []string {
	out := make([]string, 0, len(sources))
	for n := range sources {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
