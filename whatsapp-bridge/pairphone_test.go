package main

import "testing"

func TestPairPhoneNumber(t *testing.T) {
	for raw, want := range map[string]string{
		"972501234567":      "972501234567",
		"+972 50-123-4567":  "972501234567",
		" (972) 501234567 ": "972501234567",
	} {
		got, err := pairPhoneNumber(raw)
		if err != nil || got != want {
			t.Errorf("pairPhoneNumber(%q) = %q, %v; want %q", raw, got, err, want)
		}
	}
	for _, raw := range []string{"", "0501234567", "12345", "97250123456789012", "97250abc4567", "972501234567@s.whatsapp.net"} {
		if got, err := pairPhoneNumber(raw); err == nil {
			t.Errorf("pairPhoneNumber(%q) = %q; want an error", raw, got)
		}
	}
}
