package vm

import "testing"

func TestLooksLikeImage(t *testing.T) {
	tests := []struct {
		name   string
		header []byte
		want   bool
	}{
		{"png", []byte("\x89PNG\r\n\x1a\n"), true},
		{"jpeg", []byte{0xff, 0xd8, 0xff, 0xe0}, true},
		{"gif", []byte("GIF89a"), true},
		{"ico", []byte{0x00, 0x00, 0x01, 0x00}, true},
		{"svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg">`), false},
		{"svg with xml prolog", []byte(`<?xml version="1.0"?><svg>`), false},
		{"xml", []byte(`<?xml version="1.0"?><root/>`), false},
		{"html", []byte(`<!doctype html>`), false},
		{"empty", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := looksLikeImage(tt.header); got != tt.want {
				t.Errorf("looksLikeImage(%q) = %v, want %v", tt.header, got, tt.want)
			}
		})
	}
}
