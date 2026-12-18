package catspeak

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTransform(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"dictionary word", "the", "TEH"},
		{"lookup is case-insensitive", "The THE tHe", "TEH TEH TEH"},
		{"unknown word is uppercased", "fox", "FOX"},
		{"punctuation is kept", "the dog.", "TEH DOG."},
		{"apostrophe word", "it's", "IZ"},
		{"multi-word replacement", "I've", "I HAS"},
		{"empty replacement drops word and space", "is a test", "IZ TEST"},
		{"empty replacement at start of line", "A cat", "KITTEH"},
		{"whitespace is preserved", "the\tdog\n\nthe", "TEH\tDOG\n\nTEH"},
		{"digits are words", "route 66", "ROUTE 66"},

		// Words with an empty translation ("a") never leave a NUL byte
		// or a stray space behind.
		{"empty replacement at end of line", "is a\nthe", "IZ\nTEH"},
		{"empty replacement at end of input", "is a", "IZ"},
		{"empty replacement before punctuation", "is a.", "IZ."},
		{"empty replacement before comma", "Is it a, or not?", "IZ IT, OR NOT?"},
		{"empty replacement alone", "a", ""},
		{"consecutive empty replacements", "is a a test", "IZ TEST"},
		{"empty replacement before tab", "a\tcat", "KITTEH"},

		// Unicode letters and curly apostrophes stay inside one word.
		{"accented letters", "Café", "CAFÉ"},
		{"accented word in sentence", "the naïve dog", "TEH NAÏVE DOG"},
		{"non-latin script", "кот the", "КОТ TEH"},
		{"curly apostrophe", "it’s", "IZ"},
		{"curly apostrophe unknown word", "fox’s", "FOX’S"},

		// Quotes around a word do not stop the lookup and are kept.
		{"single-quoted word", "'about'", "'BOUT'"},
		{"curly-quoted word", "‘about’", "‘BOUT’"},
		{"quoted word in sentence", "say 'the' word", "SAI 'TEH' WERD"},
		{"leading apostrophe", "'tis", "'TIS"},
		{"lone apostrophe", "' '", "' '"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Transform(tt.in)
			if err != nil {
				t.Fatalf("Transform(%q) error: %v", tt.in, err)
			}
			if got != tt.want {
				t.Errorf("Transform(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestTransformGolden checks a larger sample against a stored expected output.
func TestTransformGolden(t *testing.T) {
	in, err := os.ReadFile(filepath.Join("testdata", "sample.txt"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join("testdata", "sample.golden"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := Transform(string(in))
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("Transform(sample.txt) mismatch\n got: %q\nwant: %q", got, want)
	}
}

// TestTransformNoNUL checks that no input leaves the internal NUL marker
// the old implementation used in the output.
func TestTransformNoNUL(t *testing.T) {
	for _, in := range []string{"a", "a.", "a\n", "is a!", "(a)", "a,a", "a\r\n"} {
		got, err := Transform(in)
		if err != nil {
			t.Fatal(err)
		}
		if strings.ContainsRune(got, 0) {
			t.Errorf("Transform(%q) = %q, contains a NUL byte", in, got)
		}
	}
}

func BenchmarkTransform(b *testing.B) {
	in, err := os.ReadFile(filepath.Join("testdata", "sample.txt"))
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		if _, err := Transform(string(in)); err != nil {
			b.Fatal(err)
		}
	}
}
