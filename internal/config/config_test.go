package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mbbennis/cram/internal/source"
	"github.com/mbbennis/cram/internal/source/env"
	"github.com/mbbennis/cram/internal/source/keyring"
)

var testSources = map[string]source.Resolver{
	env.Name:     env.Resolver,
	keyring.Name: keyring.Resolver,
}

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "cram.yaml")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoad_DefaultsOmitted_AppliesBuiltIns(t *testing.T) {
	p := writeConfig(t, `
secrets:
  - name: one
    source: env
    value: ONE_VAR
`)
	cfg, err := Load(p, testSources)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Settings.Iterations != defaultIterations ||
		cfg.Settings.Attempts != defaultAttempts ||
		cfg.Settings.Shuffle != defaultShuffle {
		t.Fatalf("wrong settings: %+v", cfg.Settings)
	}
	if len(cfg.Secrets) != 1 {
		t.Fatalf("want 1 secret, got %d", len(cfg.Secrets))
	}
	if !cfg.Secrets[0].Mask {
		t.Fatalf("mask default should be on: %+v", cfg.Secrets[0])
	}
}

func TestLoad_DefaultsMerge(t *testing.T) {
	p := writeConfig(t, `
defaults:
  iterations: 3
  attempts: 5
  shuffle: false
  mask: false
secrets:
  - name: a
    source: keyring
    value: a
`)
	cfg, err := Load(p, testSources)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Settings.Iterations != 3 ||
		cfg.Settings.Attempts != 5 ||
		cfg.Settings.Shuffle {
		t.Fatalf("settings did not merge: %+v", cfg.Settings)
	}
	if cfg.Secrets[0].Mask {
		t.Fatalf("mask default did not flip: %+v", cfg.Secrets[0])
	}
}

func TestLoad_SecretMaskOverridesDefault(t *testing.T) {
	p := writeConfig(t, `
defaults:
  mask: true
secrets:
  - name: a
    source: env
    value: A
    mask: false
`)
	cfg, err := Load(p, testSources)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Secrets[0].Mask {
		t.Fatalf("secret mask override did not apply: %+v", cfg.Secrets[0])
	}
}

func TestLoad_Rejections(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		wantErr string
	}{
		{"no secrets", `defaults: { iterations: 1 }`, "no secrets"},
		{"empty secrets", `secrets: []`, "no secrets"},
		{"missing name", `secrets:
  - source: env
    value: V`, "name is required"},
		{"missing value", `secrets:
  - name: x
    source: env`, "value is required"},
		{"missing source", `secrets:
  - name: x
    value: y`, "source is required"},
		{"duplicate name", `secrets:
  - name: a
    source: env
    value: A
  - name: a
    source: env
    value: B`, "duplicate name"},
		{"invalid secret source", `secrets:
  - name: x
    source: vault
    value: y`, "invalid source"},
		{"iterations zero", `defaults:
  iterations: 0
secrets:
  - name: x
    source: env
    value: y`, ">= 1"},
		{"attempts negative", `defaults:
  attempts: -1
secrets:
  - name: x
    source: env
    value: y`, ">= 0"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := writeConfig(t, c.body)
			_, err := Load(p, testSources)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", c.wantErr)
			}
			if !strings.Contains(err.Error(), c.wantErr) {
				t.Fatalf("expected error containing %q, got %q", c.wantErr, err.Error())
			}
		})
	}
}

func TestLoad_MissingFile(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "absent.yaml"), testSources)
	if err == nil {
		t.Fatal("expected error for missing file")
	}
	if !strings.Contains(err.Error(), "read config") {
		t.Fatalf("expected wrapped read error, got %v", err)
	}
}

func TestSecret_ResolveEnv(t *testing.T) {
	t.Setenv("CRAM_TEST_VAR", "secret-value")
	e := Secret{Name: "x", Value: "CRAM_TEST_VAR", Resolver: env.Resolver}
	v, err := e.Resolve()
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if v != "secret-value" {
		t.Fatalf("got %q", v)
	}
}

func TestSecret_ResolveEnv_Missing(t *testing.T) {
	os.Unsetenv("CRAM_TEST_VAR_MISSING")
	e := Secret{Name: "x", Value: "CRAM_TEST_VAR_MISSING", Resolver: env.Resolver}
	_, err := e.Resolve()
	if err == nil {
		t.Fatal("expected error for missing env var")
	}
}

func TestSecret_BackendLabel(t *testing.T) {
	cases := []struct {
		secret Secret
		want  string
	}{
		{Secret{Value: "GMAIL_PASS", Resolver: env.Resolver}, "env:GMAIL_PASS"},
		{Secret{Value: "github", Resolver: keyring.Resolver}, "keyring:cram/github"},
		{Secret{Value: "myservice/account", Resolver: keyring.Resolver}, "keyring:myservice/account"},
	}
	for _, c := range cases {
		if got := c.secret.Backend(); got != c.want {
			t.Errorf("Backend(%+v) = %q, want %q", c.secret, got, c.want)
		}
	}
}
