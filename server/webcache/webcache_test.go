package webcache

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/contrib/static"
	"github.com/gin-gonic/gin"
)

func TestHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)

	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"index.html":              "x",
		"assets/index-abc123.js":  "x",
		"assets/style-abc123.css": "x",
	} {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		path        string
		want        string
		wantType    string
		wantNosniff string
	}{
		{"/", "no-cache", "", ""},
		{"/index.html", "no-cache", "", ""},
		{"/assets/index-abc123.js", "public, max-age=31536000, immutable", "", ""},
		{"/assets/style-abc123.css", "public, max-age=31536000, immutable", "", ""},
		// A missing asset is answered by a 404, and caching that for a year is
		// how a rollback to a build whose assets still exist stays broken.
		{"/assets/missing.js", "", "", ""},
		// Classified after cleaning, so a traversal never reaches the assets
		// branch or the filesystem.
		{"/assets/../index.html", "no-cache", "", ""},
		// The icon is replaceable at runtime, so it has to revalidate instead
		// of staying pinned to whatever the browser cached before the upload.
		// Its bytes are user-supplied, so the response must not be sniffed.
		{"/sipeed.ico", "no-cache", "image/x-icon", "nosniff"},
		// Everything else keeps the server's default: the API and the
		// non-hashed files must not be pinned to a policy they were never
		// reviewed for.
		{"/mockServiceWorker.js", "", "", ""},
		{"/api/auth/login", "", "", ""},
	}

	for _, tt := range tests {
		engine := gin.New()
		engine.Use(Headers(root))
		// AbortWithStatus writes the header immediately; otherwise Gin's
		// serveError would append its own text/plain 404 body and replace the
		// Content-Type under test.
		engine.NoRoute(func(c *gin.Context) { c.AbortWithStatus(http.StatusNotFound) })

		request := httptest.NewRequest(http.MethodGet, tt.path, nil)
		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, request)

		if got := recorder.Header().Get("Cache-Control"); got != tt.want {
			t.Errorf("%s: Cache-Control = %q, want %q", tt.path, got, tt.want)
		}
		if got := recorder.Header().Get("Content-Type"); got != tt.wantType {
			t.Errorf("%s: Content-Type = %q, want %q", tt.path, got, tt.wantType)
		}
		if got := recorder.Header().Get("X-Content-Type-Options"); got != tt.wantNosniff {
			t.Errorf("%s: X-Content-Type-Options = %q, want %q", tt.path, got, tt.wantNosniff)
		}
	}
}

// TestIconHeadersSurviveStatic guards the combination that matters: the
// static handler only decides the type itself when the header is still empty,
// so a pinned Content-Type in the middleware must reach the response unchanged.
// The payload is an SVG with an XML prolog, the one the Go MIME sniffers turn
// into text/xml when no type is pinned.
func TestIconHeadersSurviveStatic(t *testing.T) {
	gin.SetMode(gin.TestMode)

	root := t.TempDir()
	payload := []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	if err := os.WriteFile(filepath.Join(root, "sipeed.ico"), payload, 0o644); err != nil {
		t.Fatal(err)
	}

	engine := gin.New()
	engine.Use(Headers(root))
	engine.Use(static.Serve("/", static.LocalFile(root, true)))

	request := httptest.NewRequest(http.MethodGet, "/sipeed.ico", nil)
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("Content-Type"); got != "image/x-icon" {
		t.Errorf("Content-Type = %q, want %q", got, "image/x-icon")
	}
	if got := recorder.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want %q", got, "nosniff")
	}
	if got := recorder.Header().Get("Content-Security-Policy"); got != "default-src 'none'; sandbox" {
		t.Errorf("Content-Security-Policy = %q, want %q", got, "default-src 'none'; sandbox")
	}
}
