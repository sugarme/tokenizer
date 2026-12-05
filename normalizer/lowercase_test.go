package normalizer_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/sugarme/tokenizer/normalizer"
)

// Lowercasing can change the byte length of a rune (e.g. "İ" U+0130 is 2
// bytes, "i" is 1; the Kelvin sign U+212A is 3 bytes, "k" is 1). The
// alignments must follow the new normalized string (issue #77).
func TestNormalized_LowercaseAlignments(t *testing.T) {
	n := normalizer.NewNormalizedFrom("aİb").Lowercase()

	if got, want := n.GetNormalized(), "aib"; got != want {
		t.Errorf("Want normalized: %q, got: %q", want, got)
	}

	wantN := [][]int{{0, 1}, {1, 3}, {3, 4}}
	if got := n.Alignments(); !reflect.DeepEqual(wantN, got) {
		t.Errorf("Want alignments: %v, got: %v", wantN, got)
	}

	wantO := [][]int{{0, 1}, {1, 2}, {1, 2}, {2, 3}}
	if got := n.AlignmentsOriginal(); !reflect.DeepEqual(wantO, got) {
		t.Errorf("Want original alignments: %v, got: %v", wantO, got)
	}
}

func TestNormalized_LowercaseByteLengthChange(t *testing.T) {
	inputs := []string{
		"İ",
		"aİb",
		"\u212Ab",
		"REALGALLARDORAİNY赛车模拟器2018",
		"Hello World",
	}

	for _, s := range inputs {
		n := normalizer.NewNormalizedFrom(s).Lowercase()
		if got, want := n.GetNormalized(), strings.ToLower(s); got != want {
			t.Errorf("%q: want normalized %q, got %q", s, want, got)
		}
		if got, want := len(n.Alignments()), len(n.GetNormalized()); got != want {
			t.Errorf("%q: want %d alignments, got %d", s, want, got)
		}
		if got, want := len(n.AlignmentsOriginal()), len(s); got != want {
			t.Errorf("%q: want %d original alignments, got %d", s, want, got)
		}
	}
}

// BertNormalizer with lowercase and strip accents used to panic in
// TransformRange after Lowercase (issue #77).
func TestBertNormalizer_LowercaseNoPanic(t *testing.T) {
	bn := normalizer.NewBertNormalizer(true, true, true, true)
	tests := []struct {
		input string
		want  string
	}{
		{"İ", "i"},
		{"aİb", "aib"},
		{"\u212Ab", "kb"},
		{"REALGALLARDORAİNY赛车模拟器2018", "realgallardorainy 赛  车  模  拟  器 2018"},
	}

	for _, tt := range tests {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%q: unexpected panic: %v", tt.input, r)
				}
			}()
			n, err := bn.Normalize(normalizer.NewNormalizedFrom(tt.input))
			if err != nil {
				t.Fatalf("%q: unexpected error: %v", tt.input, err)
			}
			if got := n.GetNormalized(); got != tt.want {
				t.Errorf("%q: want normalized %q, got %q", tt.input, tt.want, got)
			}
			if got, want := len(n.Alignments()), len(n.GetNormalized()); got != want {
				t.Errorf("%q: want %d alignments, got %d", tt.input, want, got)
			}
		}()
	}
}
