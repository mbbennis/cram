// Package diff produces a rune-level position-aligned comparison between two
// strings, used to render mistake feedback in the TUI drill view.
package diff

type Kind int

const (
	Correct Kind = iota
	Wrong
	Missing // present in want, absent in got — rendered as a dim placeholder
	Extra   // present in got, absent in want
)

type Segment struct {
	Rune rune
	Kind Kind
}

// Compare aligns got against want position-by-position and returns one
// Segment per rune. Substitutions show up as Wrong, trailing overflow in got
// as Extra, and trailing shortfall as Missing.
func Compare(got, want string) []Segment {
	gr := []rune(got)
	wr := []rune(want)
	n := min(len(gr), len(wr))
	segs := make([]Segment, 0, len(gr)+len(wr)-n)
	for i := range n {
		kind := Wrong
		if gr[i] == wr[i] {
			kind = Correct
		}
		segs = append(segs, Segment{Rune: gr[i], Kind: kind})
	}
	for _, r := range gr[n:] {
		segs = append(segs, Segment{Rune: r, Kind: Extra})
	}
	for _, r := range wr[n:] {
		segs = append(segs, Segment{Rune: r, Kind: Missing})
	}
	return segs
}
