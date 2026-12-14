package config

import "testing"

func TestHasChannel(t *testing.T) {
	if !HasChannel([]string{"opencode", "kilo"}, "KILO") {
		t.Error("HasChannel should match case-insensitively")
	}
	if !HasChannel([]string{" kilo "}, "kilo") {
		t.Error("HasChannel should trim spaces")
	}
	if HasChannel([]string{"opencode"}, "kilo") {
		t.Error("HasChannel matched an absent channel")
	}
}
