// Package env reads secrets from process environment variables. The YAML
// `value:` field is treated as the env var name.
package env

import (
	"fmt"
	"os"

	"github.com/mbbennis/cram/internal/source"
)

// Name is the YAML `source:` token for this resolver.
const Name = "env"

type resolver struct{}

// Resolver is the singleton instance, wired into the source map in cmd/cram.
var Resolver source.Resolver = resolver{}

func (resolver) Name() string { return Name }

func (resolver) Resolve(value string) (string, error) {
	v := os.Getenv(value)
	if v == "" {
		return "", fmt.Errorf("env var %s is unset or empty", value)
	}
	return v, nil
}

func (resolver) Label(value string) string {
	return "env:" + value
}
