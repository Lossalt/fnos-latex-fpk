package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testPrefix = "/app/fnos-latex"

func testApp(t *testing.T) (*app, string) {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"index.html":                  "<html>shell</html>",
		"sw.js":                       "self.addEventListener('install',()=>{})",
		"assets/index-BX3abCdE.js":    "console.log('js')",
		"assets/index-BX3abCdE.css":   "body{}",
		"assets/engine-3f2a9c1b.wasm": "\x00asm",
		"assets/font-8a7b6c5d.woff2":  "w",
		"favicon.svg":                 "<svg/>",
		"manifest.webmanifest":        "{}",
		"sub/index.html":              "<html>sub</html>",
	}
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a, err := newApp(config{
		WWWDir:    root,
		Prefix:    testPrefix,
		COOP:      "same-origin",
		COEP:      "require-corp",
		CORP:      "same-origin",
		SWAllowed: testPrefix + "/",
	})
	if err != nil {
		t.Fatal(err)
	}
	return a, root
}

func do(t *testing.T, a *app, method, target string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	rec := httptest.NewRecorder()
	a.ServeHTTP(rec, req)
	res := rec.Result()
	res.Body.Close()
	return res
}

func read(t *testing.T, a *app, method, target string) (*http.Response, string) {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	rec := httptest.NewRecorder()
	a.ServeHTTP(rec, req)
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return res, string(body)
}

func TestNormalizePrefix(t *testing.T) {
	cases := map[string]string{
		"":                   "",
		"/":                  "",
		"/app/fnos-latex":    testPrefix,
		"/app/fnos-latex/":   testPrefix,
		"app/fnos-latex":     testPrefix,
		"/app/fnos-latex//":  testPrefix,
		"  /app/fnos-latex ": testPrefix,
	}
	for in, want := range cases {
		if got := normalizePrefix(in); got != want {
			t.Errorf("normalizePrefix(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestContentTypeOverrides(t *testing.T) {
	cases := map[string]string{
		"index.html":        "text/html; charset=utf-8",
		"x.js":              "text/javascript; charset=utf-8",
		"x.mjs":             "text/javascript; charset=utf-8",
		"x.css":             "text/css; charset=utf-8",
		"x.json":            "application/json; charset=utf-8",
		"x.wasm":            "application/wasm",
		"x.woff2":           "font/woff2",
		"x.woff":            "font/woff",
		"x.ttf":             "font/ttf",
		"x.otf":             "font/otf",
		"x.png":             "image/png",
		"x.svg":             "image/svg+xml",
		"x.webmanifest":     "application/manifest+json; charset=utf-8",
		"x.unknown-ext-xyz": "application/octet-stream",
	}
	for name, want := range cases {
		if got := contentTypeFor(name); got != want {
			t.Errorf("contentTypeFor(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestCacheControl(t *testing.T) {
	cases := map[string]string{
		"index.html":                            noCache,
		"sw.js":                                 noCache,
		"x.html":                                noCache,
		"manifest.webmanifest":                  noCache,
		"manifest.json":                         noCache,
		"examples/templates.json":               noCache,
		"assets/index-BX3abCdE.js":              immutableCache,
		"assets/fonts/NotoSerif-Bold.otf":       shortCache,
		"assets/font.woff2":                     shortCache,
		"core/busytex/texlive.wasm":             shortCache,
		"core/fonts/DejaVuSans-BoldOblique.ttf": shortCache,
		"app-3f2a9c1b.js":                       shortCache,
		"favicon.svg":                           shortCache,
	}
	for name, want := range cases {
		if got := cacheControl(name); got != want {
			t.Errorf("cacheControl(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestRootServesIndexAndSecurityHeaders(t *testing.T) {
	a, _ := testApp(t)
	res, body := read(t, a, http.MethodGet, testPrefix+"/")
	if res.StatusCode != 200 {
		t.Fatalf("status = %d", res.StatusCode)
	}
	if !strings.Contains(body, "shell") {
		t.Fatalf("body = %q", body)
	}
	for h, want := range map[string]string{
		"Cross-Origin-Opener-Policy":   "same-origin",
		"Cross-Origin-Embedder-Policy": "require-corp",
		"Cross-Origin-Resource-Policy": "same-origin",
		"X-Content-Type-Options":       "nosniff",
		"Cache-Control":                noCache,
		"Content-Type":                 "text/html; charset=utf-8",
	} {
		if got := res.Header.Get(h); got != want {
			t.Errorf("%s = %q, want %q", h, got, want)
		}
	}
}

func TestPrefixRedirectPreservesQuery(t *testing.T) {
	a, _ := testApp(t)
	res := do(t, a, http.MethodGet, testPrefix+"?x=1")
	if res.StatusCode != http.StatusTemporaryRedirect {
		t.Fatalf("status = %d, want 307", res.StatusCode)
	}
	if loc := res.Header.Get("Location"); loc != testPrefix+"/?x=1" {
		t.Fatalf("Location = %q", loc)
	}
}

func TestGatewayStrippedRequests(t *testing.T) {
	a, _ := testApp(t)
	// The gateway may forward "/" or "/healthz" without the prefix.
	for _, target := range []string{"/", "/healthz"} {
		res := do(t, a, http.MethodGet, target)
		if res.StatusCode != 200 {
			t.Errorf("GET %s = %d, want 200", target, res.StatusCode)
		}
	}
}

func TestHealthz(t *testing.T) {
	a, _ := testApp(t)
	for _, target := range []string{"/healthz", testPrefix + "/healthz"} {
		res, body := read(t, a, http.MethodGet, target)
		if res.StatusCode != 200 || body != "ok\n" {
			t.Errorf("GET %s = %d %q", target, res.StatusCode, body)
		}
	}
	res, body := read(t, a, http.MethodHead, testPrefix+"/healthz")
	if res.StatusCode != 200 || body != "" {
		t.Errorf("HEAD healthz = %d %q", res.StatusCode, body)
	}
}

func TestHashedAssetAndServiceWorkerHeaders(t *testing.T) {
	a, _ := testApp(t)
	res, body := read(t, a, http.MethodGet, testPrefix+"/assets/index-BX3abCdE.js")
	if res.StatusCode != 200 || body != "console.log('js')" {
		t.Fatalf("asset = %d %q", res.StatusCode, body)
	}
	if got := res.Header.Get("Content-Type"); got != "text/javascript; charset=utf-8" {
		t.Errorf("content-type = %q", got)
	}
	if got := res.Header.Get("Cache-Control"); got != immutableCache {
		t.Errorf("asset cache-control = %q", got)
	}
	if got := res.Header.Get("Service-Worker-Allowed"); got != testPrefix+"/" {
		t.Errorf("Service-Worker-Allowed = %q", got)
	}

	wasmRes := do(t, a, http.MethodGet, testPrefix+"/assets/engine-3f2a9c1b.wasm")
	if got := wasmRes.Header.Get("Content-Type"); got != "application/wasm" {
		t.Errorf("wasm content-type = %q", got)
	}

	sw, _ := read(t, a, http.MethodGet, testPrefix+"/sw.js")
	if got := sw.Header.Get("Cache-Control"); got != noCache {
		t.Errorf("sw cache-control = %q", got)
	}
	if got := sw.Header.Get("Service-Worker-Allowed"); got != testPrefix+"/" {
		t.Errorf("sw Service-Worker-Allowed = %q", got)
	}
}

func TestSPAFallback(t *testing.T) {
	a, _ := testApp(t)
	for _, target := range []string{
		testPrefix + "/editor",
		testPrefix + "/editor/42",
		testPrefix + "/some/route",
	} {
		res, body := read(t, a, http.MethodGet, target)
		if res.StatusCode != 200 || !strings.Contains(body, "shell") {
			t.Errorf("GET %s = %d %q; want SPA shell", target, res.StatusCode, body)
		}
		if got := res.Header.Get("Cache-Control"); got != noCache {
			t.Errorf("GET %s cache-control = %q", target, got)
		}
	}
}

func TestMissingFileIs404AndDirectoryIndexWorks(t *testing.T) {
	a, _ := testApp(t)
	res, body := read(t, a, http.MethodGet, testPrefix+"/assets/missing-12345678.js")
	if res.StatusCode != 404 || strings.Contains(body, "shell") {
		t.Errorf("missing file = %d %q; want 404 without SPA shell", res.StatusCode, body)
	}
	res, body = read(t, a, http.MethodGet, testPrefix+"/sub/")
	if res.StatusCode != 200 || !strings.Contains(body, "sub") {
		t.Errorf("sub directory = %d %q", res.StatusCode, body)
	}
	// No directory listing: an existing directory without index.html that is
	// requested as a file must not expose its contents.
	res, body = read(t, a, http.MethodGet, testPrefix+"/assets/")
	if strings.Contains(body, "index-BX3abCdE") {
		t.Errorf("directory listing leaked: %q", body)
	}
}

func TestPathTraversalBlocked(t *testing.T) {
	a, _ := testApp(t)
	for _, target := range []string{
		testPrefix + "/../main.go",
		testPrefix + "/%2e%2e/main.go",
		testPrefix + "/assets/../../main.go",
		testPrefix + "/..%2f..%2fetc/passwd",
		testPrefix + "/%5c..%5cmain.go",
	} {
		res, body := read(t, a, http.MethodGet, target)
		if res.StatusCode == 200 && strings.Contains(body, "package main") {
			t.Errorf("GET %s leaked source", target)
		}
		if res.StatusCode != 404 && res.StatusCode != 400 {
			t.Errorf("GET %s = %d, want 400/404", target, res.StatusCode)
		}
	}
}

func TestSymlinkEscapeBlocked(t *testing.T) {
	a, root := testApp(t)
	outside := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(outside, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "escape.txt")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	res, body := read(t, a, http.MethodGet, testPrefix+"/escape.txt")
	if res.StatusCode != 404 || strings.Contains(body, "secret") {
		t.Errorf("symlink escape = %d %q; want 404", res.StatusCode, body)
	}
}

func TestMethodsAndHEAD(t *testing.T) {
	a, _ := testApp(t)
	res := do(t, a, http.MethodPost, testPrefix+"/")
	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST = %d, want 405", res.StatusCode)
	}
	if got := res.Header.Get("Allow"); got != "GET, HEAD" {
		t.Errorf("Allow = %q", got)
	}
	res, body := read(t, a, http.MethodHead, testPrefix+"/")
	if res.StatusCode != 200 || body != "" {
		t.Errorf("HEAD = %d %q", res.StatusCode, body)
	}
	if got := res.Header.Get("Content-Length"); got == "" {
		t.Error("HEAD response has no Content-Length")
	}
}

func TestForeignAppPrefixRejected(t *testing.T) {
	a, _ := testApp(t)
	res, body := read(t, a, http.MethodGet, "/app/other-app/")
	if res.StatusCode != 404 {
		t.Errorf("foreign prefix = %d %q, want 404", res.StatusCode, body)
	}
}

func TestHeaderOverrideAndDisable(t *testing.T) {
	t.Setenv("FNOS_LATEX_COOP", "unsafe-none")
	t.Setenv("FNOS_LATEX_COEP", "credentialless")
	t.Setenv("FNOS_LATEX_CORP", "off")
	cfg := loadConfig()
	if cfg.COOP != "unsafe-none" || cfg.COEP != "credentialless" || cfg.CORP != "" {
		t.Fatalf("cfg headers = %q %q %q", cfg.COOP, cfg.COEP, cfg.CORP)
	}
}

func TestLoadConfigDefaults(t *testing.T) {
	t.Setenv("TRIM_APPDEST", "/tmp/appdest")
	for _, k := range []string{"SOCKET_PATH", "WWW_DIR", "GATEWAY_PREFIX", "FNOS_LATEX_SW_ALLOWED", "FNOS_LATEX_COOP", "FNOS_LATEX_COEP", "FNOS_LATEX_CORP"} {
		t.Setenv(k, "")
	}
	cfg := loadConfig()
	if cfg.SocketPath != "/tmp/appdest/app.sock" {
		t.Errorf("SocketPath = %q", cfg.SocketPath)
	}
	if cfg.WWWDir != "/tmp/appdest/www" {
		t.Errorf("WWWDir = %q", cfg.WWWDir)
	}
	if cfg.Prefix != testPrefix {
		t.Errorf("Prefix = %q", cfg.Prefix)
	}
	if cfg.SWAllowed != testPrefix+"/" {
		t.Errorf("SWAllowed = %q", cfg.SWAllowed)
	}
	if cfg.COOP != "same-origin" || cfg.COEP != "require-corp" || cfg.CORP != "same-origin" {
		t.Errorf("headers = %q %q %q", cfg.COOP, cfg.COEP, cfg.CORP)
	}
}

func TestNewAppRejectsMissingWWW(t *testing.T) {
	if _, err := newApp(config{WWWDir: filepath.Join(t.TempDir(), "nope")}); err == nil {
		t.Fatal("newApp accepted a missing www dir")
	}
}
