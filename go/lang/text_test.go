package lang

import (
	"testing"
	"time"
)

// A text comes in the language asked for, with its placeholders filled; a
// language without it falls back to English, and an unknown key shows as
// itself.
func TestText(t *testing.T) {
	vars := map[string]string{"name": "Ada", "organisation": "JZ Nord"}
	if got := Text("de", "mail.consent.greeting", vars); got != "Hallo Ada," {
		t.Errorf("de: %q", got)
	}
	if got := Text("en", "mail.consent.greeting", vars); got != "Hello Ada," {
		t.Errorf("en: %q", got)
	}
	if got := Text("xx", "mail.consent.greeting", vars); got != "Hello Ada," {
		t.Errorf("unknown language: %q", got)
	}
	if got := Text("de", "mail.no.such.key", nil); got != "mail.no.such.key" {
		t.Errorf("unknown key: %q", got)
	}
}

// An amount in euros is written as the language writes money: its digits,
// its decimal mark, the sign where it goes.
func TestEuros(t *testing.T) {
	cases := []struct {
		language string
		amount   float64
		want     string
	}{
		{"de", 1234.5, "1.235 €"},
		{"en", 1234.4, "€1,234"},
		{"xx", 1234.4, "€1,234"},
		{"de", 0, "0 €"},
		{"de", 0.4, "< 1 €"},
		{"en", 0.02, "< €1"},
	}
	for _, c := range cases {
		if got := Euros(c.language, c.amount); got != c.want {
			t.Errorf("%s %v: %q, want %q", c.language, c.amount, got, c.want)
		}
	}
}

// A day is written as the language writes dates.
func TestDate(t *testing.T) {
	day := time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)
	cases := map[string]string{"de": "01.01.2027", "en": "01/01/2027"}
	for language, want := range cases {
		if got := Date(language, day); got != want {
			t.Errorf("%s: %q, want %q", language, got, want)
		}
	}
}
