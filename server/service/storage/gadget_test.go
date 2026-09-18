package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfiguredUSBProductFrom(t *testing.T) {
	dir := t.TempDir()
	boot := filepath.Join(dir, "usb.product")
	packaged := filepath.Join(dir, "device-name.default")

	write := func(path, value string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(value), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("no files uses the built-in name", func(t *testing.T) {
		if got := configuredUSBProductFrom(boot, packaged); got != usbProductName {
			t.Errorf("configuredUSBProductFrom() = %q, want %q", got, usbProductName)
		}
	})

	t.Run("packaged default", func(t *testing.T) {
		write(packaged, "OEM KVM\n")
		if got := configuredUSBProductFrom(boot, packaged); got != "OEM KVM" {
			t.Errorf("configuredUSBProductFrom() = %q, want %q", got, "OEM KVM")
		}
	})

	t.Run("boot override wins", func(t *testing.T) {
		write(boot, "Field Unit\n")
		if got := configuredUSBProductFrom(boot, packaged); got != "Field Unit" {
			t.Errorf("configuredUSBProductFrom() = %q, want %q", got, "Field Unit")
		}
	})

	t.Run("empty boot override falls back", func(t *testing.T) {
		write(boot, " \r\n\t")
		if got := configuredUSBProductFrom(boot, packaged); got != "OEM KVM" {
			t.Errorf("configuredUSBProductFrom() = %q, want %q", got, "OEM KVM")
		}
	})
}
