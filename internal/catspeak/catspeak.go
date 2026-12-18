// Package catspeak translates plain text into lolcat-style "catspeak".
//
// Words are looked up (case-insensitively) in an embedded dictionary.
// Words found in the dictionary are replaced by their catspeak
// equivalent; all other words are uppercased.
package catspeak

import (
	_ "embed"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

//go:embed data/dictionary.yml
var dictionaryFile []byte

// loadDictionary parses the embedded dictionary once.
var loadDictionary = sync.OnceValues(func() (map[string]string, error) {
	dictionary := make(map[string]string)
	if err := yaml.Unmarshal(dictionaryFile, &dictionary); err != nil {
		return nil, fmt.Errorf("error reading dictionary: %w", err)
	}
	return dictionary, nil
})

// wordRe matches a word: a run of letters, combining marks, digits and
// apostrophes (straight or curly), in any script.
var wordRe = regexp.MustCompile(`[\p{L}\p{M}\p{N}'’]+`)

// apostrophes are trimmed from the ends of a word before lookup, so
// quoted words such as 'about' are still found in the dictionary.
const apostrophes = "'’"

// Transform returns content translated into catspeak.
func Transform(content string) (string, error) {
	dictionary, err := loadDictionary()
	if err != nil {
		return "", err
	}

	var b strings.Builder
	b.Grow(len(content))
	last := 0
	for _, loc := range wordRe.FindAllStringIndex(content, -1) {
		start, end := loc[0], loc[1]
		if start < last {
			// The previous word was dropped together with the space
			// in front of this one.
			start = last
		}
		b.WriteString(content[last:start])
		last = end

		replacement, drop := translate(dictionary, content[start:end])
		if !drop {
			b.WriteString(replacement)
			continue
		}

		// The word translates to nothing: remove it together with one
		// neighbouring space, so no double or dangling space is left.
		if end < len(content) && isBlank(content[end]) {
			last = end + 1
		} else if out := b.String(); out != "" && isBlank(out[len(out)-1]) {
			b.Reset()
			b.WriteString(out[:len(out)-1])
		}
	}
	b.WriteString(content[last:])
	return b.String(), nil
}

// translate returns the catspeak form of word. drop is true when the
// word has an empty translation and should be removed.
func translate(dictionary map[string]string, word string) (replacement string, drop bool) {
	core := strings.TrimLeft(word, apostrophes)
	prefix := word[:len(word)-len(core)]
	core = strings.TrimRight(core, apostrophes)
	suffix := word[len(prefix)+len(core):]
	if core == "" {
		return word, false
	}

	key := strings.ToUpper(strings.ReplaceAll(core, "’", "'"))
	if replacement, ok := dictionary[key]; ok {
		if replacement == "" {
			return "", true
		}
		return prefix + replacement + suffix, false
	}
	return prefix + strings.ToUpper(core) + suffix, false
}

func isBlank(c byte) bool {
	return c == ' ' || c == '\t'
}
