package vm

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPlanUsbIdentityChanges(t *testing.T) {
	dir := t.TempDir()
	custom := filepath.Join(dir, "custom")

	if err := os.WriteFile(custom, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		field usbIdentityField
		want  []usbIdentityChange
	}{
		{
			name:  "custom value changes",
			field: usbIdentityField{path: custom, value: "new", fallback: "fallback"},
			want:  []usbIdentityChange{{path: custom, value: "new"}},
		},
		{
			name:  "empty value resets a custom file",
			field: usbIdentityField{path: custom, value: "", fallback: "fallback"},
			want:  []usbIdentityChange{{path: custom, reset: true}},
		},
		{
			name:  "unchanged fallback is not persisted",
			field: usbIdentityField{path: filepath.Join(dir, "missing"), value: "fallback", fallback: "fallback"},
			want:  nil,
		},
		{
			name:  "changed fallback is written",
			field: usbIdentityField{path: filepath.Join(dir, "missing"), value: "new", fallback: "fallback"},
			want:  []usbIdentityChange{{path: filepath.Join(dir, "missing"), value: "new"}},
		},
		{
			name:  "empty value without a custom file is a no-op",
			field: usbIdentityField{path: filepath.Join(dir, "missing"), value: "", fallback: "fallback"},
			want:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := planUsbIdentityChanges([]usbIdentityField{tt.field})
			if len(got) != len(tt.want) {
				t.Fatalf("planUsbIdentityChanges() = %#v, want %#v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("change %d = %#v, want %#v", i, got[i], tt.want[i])
				}
			}
		})
	}
}
