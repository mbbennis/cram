// Package keyring reads secrets from the OS keychain via go-keyring. The YAML
// `value:` field is either an account name (using the default service) or
// "service/account".
package keyring

import (
	"fmt"
	"strings"

	gokeyring "github.com/zalando/go-keyring"

	"github.com/mbbennis/cram/internal/source"
)

// Name is the YAML `source:` token for this resolver.
const Name = "keyring"

// DefaultService is used when the YAML value omits a "service/" prefix.
const DefaultService = "cram"

type resolver struct{}

// Resolver is the singleton instance, wired into the source map in cmd/cram.
var Resolver source.Resolver = resolver{}

func (resolver) Name() string { return Name }

func (resolver) Resolve(value string) (string, error) {
	svc, account := parseSpec(value)
	v, err := gokeyring.Get(svc, account)
	if err != nil {
		return "", fmt.Errorf("keyring %s/%s: %w", svc, account, err)
	}
	return v, nil
}

func (resolver) Label(value string) string {
	svc, account := parseSpec(value)
	return fmt.Sprintf("keyring:%s/%s", svc, account)
}

func parseSpec(spec string) (svc, account string) {
	if i := strings.Index(spec, "/"); i >= 0 {
		return spec[:i], spec[i+1:]
	}
	return DefaultService, spec
}
