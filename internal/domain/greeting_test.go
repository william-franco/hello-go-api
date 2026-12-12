package domain

import "testing"

func TestGreet(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty uses World", "", "Hello, World!"},
		{"whitespace uses World", "   ", "Hello, World!"},
		{"custom name", "Ana", "Hello, Ana!"},
		{"trimmed", "  Bob  ", "Hello, Bob!"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Greet(tt.in); got != tt.want {
				t.Fatalf("Greet(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}