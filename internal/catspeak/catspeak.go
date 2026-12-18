// Package catspeak translates plain text into lolcat-style "catspeak".
//
// Words are looked up (case-insensitively) in an embedded dictionary.
// Words found in the dictionary are replaced by their catspeak
// equivalent; all other words are uppercased.
package catspeak

import (
	"embed"
	"fmt"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed data/dictionary.yml
var dictionaryFile embed.FS

// Transform returns content translated into catspeak.
func Transform(content string) (string, error) {
	dictionaryContent, err := dictionaryFile.ReadFile("data/dictionary.yml")
	if err != nil {
		return "", fmt.Errorf("Error looking up dictionary: %w", err)
	}
	dictionary := make(map[string]string)

	err = yaml.Unmarshal(dictionaryContent, &dictionary)
	if err != nil {
		return "", fmt.Errorf("Error reading dictionary: %w", err)
	}

	const skipWord = "\x00"
	hasEmptyReplacement := false
	re := regexp.MustCompile(`[a-zA-Z0-9']+`)
	result := re.ReplaceAllStringFunc(content, func(word string) string {
		if replacement, exists := dictionary[strings.ToUpper(word)]; exists {
			if replacement == "" {
				hasEmptyReplacement = true
				return skipWord
			}
			return replacement
		}
		return strings.ToUpper(word)
	})

	if hasEmptyReplacement {
		result = strings.ReplaceAll(result, skipWord+" ", "")
	}
	return result, nil
}
