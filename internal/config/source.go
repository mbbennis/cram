package config

// Resolve looks up the secret's value via its configured source.
func (e Secret) Resolve() (string, error) {
	return e.Resolver.Resolve(e.Value)
}

// Backend renders a non-secret label for the secret's source, suitable for
// display in error messages and the summary screen.
func (e Secret) Backend() string {
	return e.Resolver.Label(e.Value)
}
