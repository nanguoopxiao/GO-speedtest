package web

import "testing"

func TestFormatHelpers(t *testing.T) {
	if got := formatSpeed(9.876); got != "9.88" {
		t.Fatalf("formatSpeed low = %q", got)
	}
	if got := formatSpeed(55.12); got != "55.1" {
		t.Fatalf("formatSpeed mid = %q", got)
	}
	if got := formatSpeed(155.7); got != "156" {
		t.Fatalf("formatSpeed high = %q", got)
	}
	if got := percent(25, 40); got != "62.50%" {
		t.Fatalf("percent = %q", got)
	}
}

func TestTemplatesParse(t *testing.T) {
	if _, err := Templates(); err != nil {
		t.Fatalf("Templates() error: %v", err)
	}
}
