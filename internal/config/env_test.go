package config

import "testing"

func TestIsDevelopment(t *testing.T) {
	tests := []struct {
		env  string
		want bool
	}{
		{"development", true},
		{"Development", true},
		{" production", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Setenv("APP_ENV", tt.env)
		if got := IsDevelopment(); got != tt.want {
			t.Fatalf("APP_ENV=%q: got %v want %v", tt.env, got, tt.want)
		}
	}
}