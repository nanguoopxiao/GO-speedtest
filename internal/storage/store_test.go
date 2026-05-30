package storage

import "testing"

func TestNewPublicID(t *testing.T) {
	first, err := newPublicID()
	if err != nil {
		t.Fatalf("newPublicID error: %v", err)
	}
	second, err := newPublicID()
	if err != nil {
		t.Fatalf("newPublicID second error: %v", err)
	}
	if len(first) != 12 {
		t.Fatalf("id length = %d, want 12", len(first))
	}
	if first == second {
		t.Fatalf("expected different IDs, got %q", first)
	}
	for _, char := range first {
		if char == '0' || char == '1' || char == 'l' || char == 'o' {
			t.Fatalf("id contains ambiguous character %q in %q", char, first)
		}
	}
}

func TestJSONArg(t *testing.T) {
	if got := jsonArg("   "); got != nil {
		t.Fatalf("blank jsonArg = %#v, want nil", got)
	}
	if got := jsonArg(`{"a":1}`); got != `{"a":1}` {
		t.Fatalf("jsonArg = %#v", got)
	}
}
