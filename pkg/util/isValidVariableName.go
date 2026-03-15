package util

import (
	"go/token"
	"unicode"
)

func IsValidGoVariableName(name string) bool {
	if name == "" {
		return false
	}

	// 1. Check the first character: must be a letter or underscore
	firstChar := rune(name[0])
	if !unicode.IsLetter(firstChar) && firstChar != '_' {
		return false
	}

	// 2. Check the remaining characters: must be letters, digits, or underscores
	for _, char := range name[1:] {
		if !unicode.IsLetter(char) && !unicode.IsDigit(char) && char != '_' {
			return false
		}
	}

	// 3. Check if the name is a Go keyword
	if token.Lookup(name).IsKeyword() {
		return false
	}

	// Additional Check: Go identifier can contain Unicode characters, the above unicode
	// checks handle this implicitly. This is a basic ASCII-safe check for standard names.

	return true
}
