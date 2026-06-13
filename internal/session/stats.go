package session

// SecretStat tracks per-secret aggregates across a session.
type SecretStat struct {
	Name     string
	Attempts int // total attempts across every appearance
	FirstTry int // count of times the user got it on the first attempt
	Total    int // count of appearances in the deck
}

// Stats records attempts as the session runs.
type Stats struct {
	byName map[string]*SecretStat
	order  []string
}

func NewStats() *Stats {
	return &Stats{byName: map[string]*SecretStat{}}
}

// Record adds one appearance for name, consuming `attempts` tries to clear it.
// An attempts value of 0 indicates the prompt was skipped (e.g. resolve error)
// and is recorded as an appearance with zero attempts and no first-try credit.
func (s *Stats) Record(name string, attempts int) {
	e, ok := s.byName[name]
	if !ok {
		e = &SecretStat{Name: name}
		s.byName[name] = e
		s.order = append(s.order, name)
	}
	e.Attempts += attempts
	e.Total++
	if attempts == 1 {
		e.FirstTry++
	}
}

// Secrets returns aggregates in first-appearance order.
func (s *Stats) Secrets() []SecretStat {
	out := make([]SecretStat, 0, len(s.order))
	for _, n := range s.order {
		out = append(out, *s.byName[n])
	}
	return out
}
