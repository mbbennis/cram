// Package session builds the per-run deck of prompts and collects stats.
package session

import (
	"math/rand/v2"

	"github.com/mbbennis/cram/internal/config"
)

// Prompt is one position in the session deck.
type Prompt struct {
	Secret config.Secret
	Index int // 1-based position in the deck
	Total int // total deck size
}

// BuildDeck repeats the secrets `iterations` times, shuffling each round
// independently if shuffle is true.
func BuildDeck(secrets []config.Secret, iterations int, shuffle bool) []Prompt {
	if iterations < 1 {
		iterations = 1
	}
	total := len(secrets) * iterations
	deck := make([]Prompt, 0, total)
	idx := 0
	for range iterations {
		round := make([]config.Secret, len(secrets))
		copy(round, secrets)
		if shuffle {
			rand.Shuffle(len(round), func(a, b int) {
				round[a], round[b] = round[b], round[a]
			})
		}
		for _, e := range round {
			idx++
			deck = append(deck, Prompt{Secret: e, Index: idx, Total: total})
		}
	}
	return deck
}
