package domain

import "testing"

func TestNormalizePhone(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
		valid bool
	}{
		{name: "local mobile", input: "0991234567", want: "+593991234567", valid: true},
		{name: "country code without plus", input: "593991234567", want: "+593991234567", valid: true},
		{name: "e164", input: "+593991234567", want: "+593991234567", valid: true},
		{name: "punctuation", input: " (099) 123-4567 ", want: "+593991234567", valid: true},
		{name: "empty", input: " ", valid: false},
		{name: "too short", input: "099123", valid: false},
		{name: "not mobile", input: "022345678", valid: false},
		{name: "letters", input: "+59399abc4567", valid: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, valid := NormalizePhone(tt.input)
			if valid != tt.valid {
				t.Fatalf("valid = %v, want %v", valid, tt.valid)
			}
			if got != tt.want {
				t.Fatalf("value = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNormalizeEmail(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
		valid bool
	}{
		{name: "simple", input: " Maria@Example.COM ", want: "maria@example.com", valid: true},
		{name: "subdomain", input: "person@mail.example.com", want: "person@mail.example.com", valid: true},
		{name: "empty", input: " ", valid: false},
		{name: "missing at", input: "example.com", valid: false},
		{name: "missing tld", input: "person@example", valid: false},
		{name: "missing local", input: "@example.com", valid: false},
		{name: "double at", input: "a@b@example.com", valid: false},
		{name: "space", input: "a b@example.com", valid: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, valid := NormalizeEmail(tt.input)
			if valid != tt.valid {
				t.Fatalf("valid = %v, want %v", valid, tt.valid)
			}
			if got != tt.want {
				t.Fatalf("value = %q, want %q", got, tt.want)
			}
		})
	}
}
