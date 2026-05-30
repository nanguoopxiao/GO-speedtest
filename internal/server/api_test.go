package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"speedtest/internal/config"
)

func TestParseBoundedIntClampsFallbackAndValue(t *testing.T) {
	if got := parseBoundedInt("", 100, 1, 20); got != 20 {
		t.Fatalf("empty value got %d, want clamped fallback 20", got)
	}
	if got := parseBoundedInt("0", 100, 1, 20); got != 1 {
		t.Fatalf("low value got %d, want 1", got)
	}
	if got := parseBoundedInt("999", 100, 1, 20); got != 20 {
		t.Fatalf("high value got %d, want 20", got)
	}
}

func TestNormalizeJSON(t *testing.T) {
	if got := normalizeJSON(`{"a":1}`); got != `{"a":1}` {
		t.Fatalf("normalize object = %q", got)
	}
	if got := normalizeJSON("plain"); got != `"plain"` {
		t.Fatalf("normalize string = %q", got)
	}
	if got := normalizeJSON("   "); got != "" {
		t.Fatalf("normalize blank = %q", got)
	}
}

func TestRedactText(t *testing.T) {
	got := redactText(`ip=192.168.6.111 host=2001:db8::1`, true)
	if got == `ip=192.168.6.111 host=2001:db8::1` {
		t.Fatalf("expected IP literals to be redacted")
	}
	if redactText("192.168.6.111", false) != "192.168.6.111" {
		t.Fatalf("redact disabled changed value")
	}
}

func TestClientIPTrustProxy(t *testing.T) {
	s := Server{cfg: config.Config{TrustProxy: true}}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.2:12345"
	req.Header.Set("X-Forwarded-For", "203.0.113.9, 10.0.0.2")

	if got := s.clientIP(req); got != "203.0.113.9" {
		t.Fatalf("clientIP() = %q", got)
	}
}
