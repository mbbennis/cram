package diff

import (
	"strings"
	"testing"
)

func render(segs []Segment) string {
	var b strings.Builder
	for _, s := range segs {
		switch s.Kind {
		case Correct:
			b.WriteString("=")
		case Wrong:
			b.WriteString("X")
		case Extra:
			b.WriteString("+")
		case Missing:
			b.WriteString("-")
		}
		b.WriteRune(s.Rune)
	}
	return b.String()
}

func TestCompare(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
		out  string // got+want segments encoded as <kind><rune>
	}{
		{"identical", "abc", "abc", "=a=b=c"},
		{"substitution", "abc", "aXc", "=aXb=c"},
		{"trailing extra", "abcd", "abc", "=a=b=c+d"},
		{"trailing missing", "abc", "abcd", "=a=b=c-d"},
		{"all wrong", "xyz", "abc", "Xx Xy Xz"[0:0] + "XxXyXz"},
		{"empty got", "", "abc", "-a-b-c"},
		{"empty want", "abc", "", "+a+b+c"},
		{"both empty", "", "", ""},
		{"unicode", "café", "cafe", "=c=a=fXé"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := render(Compare(c.got, c.want))
			if got != c.out {
				t.Fatalf("Compare(%q, %q): got %q, want %q", c.got, c.want, got, c.out)
			}
		})
	}
}
