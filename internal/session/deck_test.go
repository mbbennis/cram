package session

import (
	"testing"

	"github.com/mbbennis/cram/internal/config"
)

func mkSecrets(names ...string) []config.Secret {
	out := make([]config.Secret, len(names))
	for i, n := range names {
		out[i] = config.Secret{Name: n, Value: n}
	}
	return out
}

func TestBuildDeck_LengthEqualsSecretsTimesIterations(t *testing.T) {
	secrets := mkSecrets("a", "b", "c")
	deck := BuildDeck(secrets, 4, true)
	if len(deck) != 12 {
		t.Fatalf("got %d prompts, want 12", len(deck))
	}
	for i, p := range deck {
		if p.Index != i+1 {
			t.Fatalf("deck[%d].Index = %d, want %d", i, p.Index, i+1)
		}
		if p.Total != 12 {
			t.Fatalf("deck[%d].Total = %d, want 12", i, p.Total)
		}
	}
}

func TestBuildDeck_ShuffleOffPreservesOrder(t *testing.T) {
	secrets := mkSecrets("a", "b", "c", "d")
	deck := BuildDeck(secrets, 3, false)
	want := []string{"a", "b", "c", "d", "a", "b", "c", "d", "a", "b", "c", "d"}
	if len(deck) != len(want) {
		t.Fatalf("len mismatch")
	}
	for i, p := range deck {
		if p.Secret.Name != want[i] {
			t.Fatalf("deck[%d].Secret.Name = %s, want %s", i, p.Secret.Name, want[i])
		}
	}
}

func TestBuildDeck_IterationsBelowOneClampsToOne(t *testing.T) {
	secrets := mkSecrets("a", "b")
	deck := BuildDeck(secrets, 0, false)
	if len(deck) != 2 {
		t.Fatalf("got %d prompts, want 2", len(deck))
	}
}

func TestStats_RecordAndReport(t *testing.T) {
	s := NewStats()
	s.Record("a", 1)
	s.Record("b", 3)
	s.Record("a", 2)
	s.Record("b", 1)

	secrets := s.Secrets()
	if len(secrets) != 2 {
		t.Fatalf("got %d secrets, want 2", len(secrets))
	}
	if secrets[0].Name != "a" || secrets[1].Name != "b" {
		t.Fatalf("secret order not stable: %+v", secrets)
	}
	a := secrets[0]
	if a.Attempts != 3 || a.FirstTry != 1 || a.Total != 2 {
		t.Fatalf("a stats wrong: %+v", a)
	}
	b := secrets[1]
	if b.Attempts != 4 || b.FirstTry != 1 || b.Total != 2 {
		t.Fatalf("b stats wrong: %+v", b)
	}
}

func TestStats_SkippedPromptRecordsZeroAttempts(t *testing.T) {
	s := NewStats()
	s.Record("x", 0)
	e := s.Secrets()[0]
	if e.Attempts != 0 || e.FirstTry != 0 || e.Total != 1 {
		t.Fatalf("skipped stats wrong: %+v", e)
	}
}
