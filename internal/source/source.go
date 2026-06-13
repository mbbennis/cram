// Package source defines the resolver interface that every credential source
// implements. To add a new source, create a subpackage exporting a Resolver
// value and wire it into the map built in cmd/cram.
package source

// Resolver turns an secret's raw `value:` field into a real secret string.
// Implementations should be stateless and safe for concurrent use.
type Resolver interface {
	// Name is the token used in YAML's `source:` field (e.g. "env", "keyring").
	Name() string
	// Resolve interprets value as a reference (env var name, keyring spec, ...)
	// and returns the actual secret.
	Resolve(value string) (string, error)
	// Label renders a non-secret, human-readable label for value — safe to print
	// in error messages and summary views.
	Label(value string) string
}
