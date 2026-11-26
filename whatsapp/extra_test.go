package whatsapp

import (
	"testing"
	"time"
)

func TestExtraHelpers(t *testing.T) {
	if d, _ := ParseDisappearing("7d"); d != 7*24*time.Hour {
		t.Errorf("7d -> %v", d)
	}
	if _, err := ParseDisappearing("3d"); err == nil {
		t.Error("3d should fail")
	}
	if inviteCode("https://chat.whatsapp.com/HUeM4IhO8nICbNjN8Tmr8A") != "HUeM4IhO8nICbNjN8Tmr8A" {
		t.Error("invite code")
	}
	if Fold("Nilgün Öz") != "nilgun oz" {
		t.Errorf("fold: %q", Fold("Nilgün Öz"))
	}
	if VCard("Ben", "+4915112345678") != "BEGIN:VCARD\nVERSION:3.0\nFN:Ben\nTEL;type=CELL;waid=4915112345678:+4915112345678\nEND:VCARD" {
		t.Error("vcard")
	}
}
