package server

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/barats/xmailman/internal/config"
	xmail "github.com/barats/xmailman/internal/mail"
	"github.com/barats/xmailman/internal/model"
	"github.com/barats/xmailman/internal/store/sqlite"
)

func themeServer(t *testing.T, customCSS, assetsDir string) *httptest.Server {
	t.Helper()
	web := fstest.MapFS{
		"web/build/index.html": {Data: []byte(testShell)},
	}
	return themeServerConfig(t, config.WebConfig{
		BaseURL:         "http://test.local",
		SiteName:        "Test Lists",
		CustomCSS:       customCSS,
		CustomAssetsDir: assetsDir,
	}, web)
}

func themeServerConfig(t *testing.T, webCfg config.WebConfig, web fstest.MapFS) *httptest.Server {
	t.Helper()
	st, err := sqlite.OpenInMemory()
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	cfg := &config.Config{Web: webCfg}
	pipeline := &xmail.Pipeline{Store: st, WebBaseURL: cfg.Web.BaseURL}
	srv := New(cfg, st, slog.New(slog.NewTextHandler(io.Discard, nil)), pipeline, "test", web)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts
}

func TestCustomBrandOverrides(t *testing.T) {
	dir := t.TempDir()
	assetsDir := filepath.Join(dir, "assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{
		"favicon.ico":      "custom-ico",
		"favicon-32.png":   "custom-32",
		"icon-512.png":     "custom-512",
		"og-image.png":     "custom-og",
		"site.webmanifest": `{"name":"Custom"}`,
	} {
		if err := os.WriteFile(filepath.Join(assetsDir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	web := fstest.MapFS{
		"web/build/index.html":     {Data: []byte(testShell)},
		"web/build/favicon.ico":    {Data: []byte("embedded-ico")},
		"web/build/favicon-16.png": {Data: []byte("embedded-16")},
		"web/build/favicon-32.png": {Data: []byte("embedded-32")},
	}
	ts := themeServerConfig(t, config.WebConfig{
		BaseURL:         "http://test.local",
		SiteName:        "Test Lists",
		CustomAssetsDir: assetsDir,
		ThemeColor:      "#c0c0c0",
	}, web)

	for path, want := range map[string]string{
		"/favicon.ico":      "custom-ico",
		"/favicon-32.png":   "custom-32",
		"/icon-512.png":     "custom-512",
		"/og-image.png":     "custom-og",
		"/site.webmanifest": `{"name":"Custom"}`,
		"/favicon-16.png":   "embedded-16",
	} {
		if got := getBody(t, ts, path); got != want {
			t.Errorf("GET %s = %q, want %q", path, got, want)
		}
	}
	resp, err := ts.Client().Get(ts.URL + "/site.webmanifest")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if got := resp.Header.Get("Content-Type"); got != "application/manifest+json" {
		t.Errorf("manifest Content-Type = %q", got)
	}

	body := getBody(t, ts, "/")
	if !strings.Contains(body, `<meta name="theme-color" content="#c0c0c0">`) {
		t.Errorf("theme-color override missing:\n%s", body)
	}
}

func TestListOGImageOverride(t *testing.T) {
	dir := t.TempDir()
	assetsDir := filepath.Join(dir, "assets")
	if err := os.MkdirAll(filepath.Join(assetsDir, "lists"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assetsDir, "lists", "dev@example.com.png"), []byte("custom-list-og"), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := sqlite.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	ctx := context.Background()
	d, _ := st.CreateDomain(ctx, "example.com", "")
	if _, err := st.CreateList(ctx, "dev", d.ID, "example.com", "Development list", model.ListTypeDiscussion); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Web: config.WebConfig{
		BaseURL:         "http://test.local",
		SiteName:        "xMailman",
		CustomAssetsDir: assetsDir,
	}}
	web := fstest.MapFS{"web/build/index.html": {Data: []byte(testShell)}}
	srv := New(cfg, st, slog.New(slog.NewTextHandler(io.Discard, nil)), &xmail.Pipeline{Store: st, WebBaseURL: cfg.Web.BaseURL}, "test", web)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	body := getBody(t, ts, "/l/dev@example.com")
	if !strings.Contains(body, `property="og:image" content="http://test.local/custom/lists/dev@example.com.png"`) {
		t.Errorf("per-list og:image missing:\n%s", body)
	}
	if !strings.Contains(body, "<title>Development list — dev@example.com</title>") {
		t.Errorf("list-specific title missing:\n%s", body)
	}
	if got := getBody(t, ts, "/custom/lists/dev@example.com.png"); got != "custom-list-og" {
		t.Errorf("custom list OG image = %q", got)
	}
}

func TestCustomThemeServingAndInjection(t *testing.T) {
	dir := t.TempDir()
	cssPath := filepath.Join(dir, "custom.css")
	if err := os.WriteFile(cssPath, []byte("body { background: silver; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	assetsDir := filepath.Join(dir, "assets")
	if err := os.MkdirAll(filepath.Join(assetsDir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assetsDir, "logo.txt"), []byte("logo-data"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assetsDir, "sub", "file.txt"), []byte("sub-data"), 0o644); err != nil {
		t.Fatal(err)
	}

	ts := themeServer(t, cssPath, assetsDir)

	// The SPA shell links the custom stylesheet after the embedded one.
	body := getBody(t, ts, "/")
	embeddedAt := strings.Index(body, `href="/_app/a.css"`)
	customAt := strings.Index(body, `rel="stylesheet" href="/custom.css"`)
	if embeddedAt < 0 || customAt < 0 || customAt < embeddedAt {
		t.Errorf("custom stylesheet link missing or before embedded CSS:\n%s", body)
	}

	resp, err := ts.Client().Get(ts.URL + "/custom.css")
	if err != nil {
		t.Fatal(err)
	}
	cssBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(cssBody) != "body { background: silver; }\n" {
		t.Errorf("GET /custom.css = %d %q", resp.StatusCode, cssBody)
	}
	if got := resp.Header.Get("Content-Type"); got != "text/css; charset=utf-8" {
		t.Errorf("custom.css Content-Type = %q", got)
	}
	if got := resp.Header.Get("Cache-Control"); got != "no-cache" {
		t.Errorf("custom.css Cache-Control = %q", got)
	}

	// Edits are served without restarting.
	if err := os.WriteFile(cssPath, []byte("body { color: red; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if body := getBody(t, ts, "/custom.css"); body != "body { color: red; }\n" {
		t.Errorf("updated custom.css = %q", body)
	}

	// Custom assets are served under /custom/.
	resp, err = ts.Client().Get(ts.URL + "/custom/logo.txt")
	if err != nil {
		t.Fatal(err)
	}
	assetBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(assetBody) != "logo-data" {
		t.Errorf("GET /custom/logo.txt = %d %q", resp.StatusCode, assetBody)
	}
	if got := resp.Header.Get("Cache-Control"); got != "no-cache" {
		t.Errorf("asset Cache-Control = %q", got)
	}

	// Directory paths are never listed.
	for _, path := range []string{"/custom/", "/custom/sub/"} {
		resp, err := ts.Client().Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, resp.StatusCode)
		}
	}

	// Only GET/HEAD are allowed.
	for _, path := range []string{"/custom.css", "/custom/logo.txt"} {
		resp, err := ts.Client().Post(ts.URL+path, "text/plain", strings.NewReader("x"))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("POST %s = %d, want 405", path, resp.StatusCode)
		}
	}
}

func TestCustomThemeDisabled(t *testing.T) {
	ts := themeServer(t, "", "")
	if body := getBody(t, ts, "/"); strings.Contains(body, "/custom.css") {
		t.Errorf("disabled custom css should not be linked:\n%s", body)
	}
	for _, path := range []string{"/custom.css", "/custom/logo.txt"} {
		resp, err := ts.Client().Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, resp.StatusCode)
		}
	}
}

func TestCustomThemeMissingFileAfterStartup(t *testing.T) {
	dir := t.TempDir()
	cssPath := filepath.Join(dir, "custom.css")
	if err := os.WriteFile(cssPath, []byte("a{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	ts := themeServer(t, cssPath, "")
	if err := os.Remove(cssPath); err != nil {
		t.Fatal(err)
	}
	resp, err := ts.Client().Get(ts.URL + "/custom.css")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("missing custom css status = %d, want 404", resp.StatusCode)
	}
}
