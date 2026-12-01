package whatsapp

import "testing"

func TestDecryptionMime(t *testing.T) {
	for _, tt := range []struct{ messageType, mime, want string }{
		{"document", "image/png", "application/octet-stream"},
		{"document", "video/mp4", "application/octet-stream"},
		{"image", "image/jpeg", "image/jpeg"},
		{"sticker", "image/webp", "image/webp"},
		{"gif", "video/mp4", "video/mp4"},
	} {
		if got := decryptionMime(tt.messageType, tt.mime); got != tt.want {
			t.Errorf("decryptionMime(%q, %q) = %q, want %q", tt.messageType, tt.mime, got, tt.want)
		}
	}
}
