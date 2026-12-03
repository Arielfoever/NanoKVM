package vm

import (
	"bytes"
	"io"
	"os"
	"path/filepath"

	"NanoKVM-Server/proto"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

// /kvmapp/server is the app package: an update replaces it, and S95nanokvm runs
// the services from a copy under /tmp so that an update never swaps files under
// a running binary. The web UI is therefore served from <execDir>/web, not from
// the package path. Uploads persist to /boot/logo.ico (which S95nanokvm re-applies
// at boot) and must be written to both the packaged copy and the running copy,
// or the browser keeps getting the old icon until the next restart.

const (
	LogoFile    = "/boot/logo.ico"
	WebLogoFile = "/kvmapp/server/web/sipeed.ico"
	WebLogoOrig = "/kvmapp/server/web/original.ico"
	maxLogoSize = 1 << 20 // 1 MiB
)

// servedLogo returns the icon file the running server actually hands out. It is
// absent when the server is run straight from the package (development), in
// which case WebLogoFile itself is the served file.
func servedLogo() (string, bool) {
	execPath, err := os.Executable()
	if err != nil {
		return "", false
	}
	path := filepath.Join(filepath.Dir(execPath), "web", "sipeed.ico")
	if _, err := os.Stat(filepath.Dir(path)); err != nil {
		return "", false
	}
	return path, true
}

func (s *Service) SetLogo(c *gin.Context) {
	var rsp proto.Response

	file, err := c.FormFile("file")
	if err != nil {
		rsp.ErrRsp(c, -1, "no file uploaded")
		return
	}
	if file.Size > maxLogoSize {
		rsp.ErrRsp(c, -2, "logo too large (max 1 MiB)")
		return
	}

	src, err := file.Open()
	if err != nil {
		rsp.ErrRsp(c, -3, "failed to open upload")
		return
	}
	defer src.Close()

	header := make([]byte, 16)
	n, _ := io.ReadFull(src, header)
	if !looksLikeImage(header[:n]) {
		rsp.ErrRsp(c, -4, "not a supported image (png/jpg/gif/ico)")
		return
	}
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		rsp.ErrRsp(c, -5, "failed to rewind upload")
		return
	}

	data, err := io.ReadAll(src)
	if err != nil {
		rsp.ErrRsp(c, -6, "failed to read upload")
		return
	}

	// Preserve the default logo once so reset can restore it.
	if _, err := os.Stat(WebLogoOrig); err != nil {
		_ = copyFile(WebLogoFile, WebLogoOrig)
	}

	// Persist across app updates + apply immediately.
	if err := os.WriteFile(LogoFile, data, 0o644); err != nil {
		log.Errorf("failed to write %s: %s", LogoFile, err)
		rsp.ErrRsp(c, -7, "failed to save logo")
		return
	}
	if err := applyLogo(data); err != nil {
		log.Errorf("failed to apply logo: %s", err)
		rsp.ErrRsp(c, -8, "failed to apply logo")
		return
	}

	rsp.OkRsp(c)
	log.Debugf("logo updated")
}

func (s *Service) ResetLogo(c *gin.Context) {
	var rsp proto.Response

	_ = os.Remove(LogoFile)
	if data, err := os.ReadFile(WebLogoOrig); err == nil {
		if err := applyLogo(data); err != nil {
			log.Errorf("failed to reset logo: %s", err)
			rsp.ErrRsp(c, -1, "failed to reset logo")
			return
		}
	}

	rsp.OkRsp(c)
	log.Debugf("logo reset")
}

// applyLogo writes the icon to the packaged copy, so a later start picks it up
// even without /boot, and to the running copy the web UI is actually served from.
func applyLogo(data []byte) error {
	if err := os.WriteFile(WebLogoFile, data, 0o644); err != nil {
		return err
	}
	if served, ok := servedLogo(); ok && served != WebLogoFile {
		if err := os.WriteFile(served, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o644)
}

// looksLikeImage reports whether the upload starts with a raster image
// signature. SVG and XML are deliberately not accepted: the bytes are written
// unchanged to a file in the web root, and an SVG opened directly can run
// script in the KVM origin.
func looksLikeImage(header []byte) bool {
	switch {
	case len(header) >= 8 && bytes.Equal(header[:8], []byte("\x89PNG\r\n\x1a\n")):
		return true
	case len(header) >= 3 && bytes.Equal(header[:3], []byte{0xff, 0xd8, 0xff}):
		return true
	case len(header) >= 4 && bytes.Equal(header[:4], []byte("GIF8")):
		return true
	case len(header) >= 4 && bytes.Equal(header[:4], []byte{0x00, 0x00, 0x01, 0x00}):
		return true // ICO
	}
	return false
}
