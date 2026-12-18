package catspeak

import (
	"os"
	"path/filepath"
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
