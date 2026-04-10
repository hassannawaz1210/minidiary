package tests

import (
	"testing"

	"github.com/hassan/mini-diary-tui/internal/util"
)

func TestCountWords(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"", 0},
		{"hello", 1},
		{"hello world", 2},
		{"  hello   world  ", 2},
		{"one\ntwo\tthree", 3},
		{"   ", 0},
	}

	for _, tt := range tests {
		got := util.CountWords(tt.input)
		if got != tt.want {
			t.Errorf("CountWords(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestContainsInsensitive(t *testing.T) {
	tests := []struct {
		s, substr string
		want      bool
	}{
		{"Hello World", "hello", true},
		{"Hello World", "WORLD", true},
		{"Hello World", "xyz", false},
		{"", "", true},
		{"hello", "", true},
		{"", "hello", false},
	}

	for _, tt := range tests {
		got := util.ContainsInsensitive(tt.s, tt.substr)
		if got != tt.want {
			t.Errorf("ContainsInsensitive(%q, %q) = %v, want %v", tt.s, tt.substr, got, tt.want)
		}
	}
}
