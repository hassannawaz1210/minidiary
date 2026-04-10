// Package util provides shared string utility functions.
package util

import (
	"strings"
	"unicode"
)

// ContainsInsensitive checks if s contains substr, case-insensitively.
func ContainsInsensitive(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

// CountWords returns the number of whitespace-separated words in s.
func CountWords(s string) int {
	count := 0
	inWord := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			inWord = false
		} else if !inWord {
			inWord = true
			count++
		}
	}
	return count
}
