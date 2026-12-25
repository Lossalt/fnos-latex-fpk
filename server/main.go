// Command fnos-latex-server serves the TeXlyre PWA from a Unix domain socket.
//
// It is a single static Go binary with no dependencies beyond the standard
// library. The fnOS gateway forwards requests for every app to a socket inside
// the app's target directory; requests may arrive with the /app/<appname> prefix
// intact or already stripped. Both forms are accepted.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

const (
	defaultPrefix = "/app/fnos-latex"

	// immutableCache is right for Vite's content-hashed files.
	immutableCache = "public, max-age=31536000, immutable"
	noCache        = "no-cache, max-age=0, must-revalidate"
	shortCache     = "public, max-age=3600"
)

// hashedNameRe matches Vite's default 8-character content hashes, such as
// index-BX3abCdE.js or latex-3f2a9c1b.wasm. Keeping the match to 8 characters
// avoids treating non-hashed names like a font's -BoldOblique suffix as a hash.
var hashedNameRe = regexp.MustCompile(`-[A-Za-z0-9_-]{8}\.[A-Za-z0-9]+$`)

type config struct {
	SocketPath string
	WWWDir     string
	Prefix     string // cleaned: "" or "/app/fnos-latex" (no trailing slash)
	COOP       string // empty means do not send the header
	COEP       string
	CORP       string
	SWAllowed  string
}

type app struct {
	cfg     config
	wwwRoot string // absolute, symlinks resolved
	index   string // absolute index.html
}

// loadConfig reads the documented environment variables and applies defaults.
// A header can be switched off by setting its variable to "off", "none" or "-".
func loadConfig() config {
	appDest := envOr("TRIM_APPDEST", ".")
	socketPath := envOr("SOCKET_PATH", filepath.Join(appDest, "app.sock"))
	wwwDir := envOr("WWW_DIR", filepath.Join(appDest, "www"))
	prefix := normalizePrefix(envOr("GATEWAY_PREFIX", defaultPrefix))
	swAllowed := envOr("FNOS_LATEX_SW_ALLOWED", prefix+"/")
	if prefix == "" {
		// Without a prefix there is no meaningful scope to allow.
		swAllowed = ""
	}
	return config{
		SocketPath: socketPath,
		WWWDir:     wwwDir,
		Prefix:     prefix,
		COOP:       headerValue("FNOS_LATEX_COOP", "same-origin"),
		COEP:       headerValue("FNOS_LATEX_COEP", "require-corp"),
		CORP:       headerValue("FNOS_LATEX_CORP", "same-origin"),
		SWAllowed:  swAllowed,
	}
}

func envOr(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return v
	}
	return fallback
}

// headerValue returns the configured header value, or "" to disable the header.
func headerValue(key, fallback string) string {
	v, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	v = strings.TrimSpace(v)
	if v == "" {
		return fallback
	}
	switch strings.ToLower(v) {
	case "off", "none", "-":
		return ""
	}
	return v
}

// normalizePrefix turns "/app/fnos-latex/" into "/app/fnos-latex"; "/" and ""
// both mean "serve from the web root without stripping anything".
func normalizePrefix(p string) string {
	p = strings.TrimSpace(p)
	if p == "" || p == "/" {
		return ""
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	p = strings.TrimRight(path.Clean(p), "/")
	if p == "/" {
		return ""
	}
	return p
}

func newApp(cfg config) (*app, error) {
	abs, err := filepath.Abs(cfg.WWWDir)
	if err != nil {
		return nil, fmt.Errorf("resolve www dir %q: %w", cfg.WWWDir, err)
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, fmt.Errorf("www dir %q: %w", cfg.WWWDir, err)
	}
	info, err := os.Stat(real)
	if err != nil {
		return nil, fmt.Errorf("www dir %q: %w", cfg.WWWDir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("www dir %q is not a directory", cfg.WWWDir)
	}
	return &app{
		cfg:     cfg,
		wwwRoot: real,
		index:   filepath.Join(real, "index.html"),
	}, nil
}

func (a *app) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.setCommonHeaders(w)

	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	orig := r.URL.Path
	if orig == "" {
		orig = "/"
	}
	if strings.ContainsRune(orig, 0) || strings.Contains(orig, "\\") {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	// A request for exactly "/app/fnos-latex" must be redirected first: relative
	// asset URLs in index.html would otherwise resolve against "/app/".
	if a.cfg.Prefix != "" && orig == a.cfg.Prefix {
		target := a.cfg.Prefix + "/"
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, target, http.StatusTemporaryRedirect)
		return
	}

	rel, ok := stripPrefix(orig, a.cfg.Prefix)
	if !ok {
		http.NotFound(w, r)
		return
	}
	// The gateway may either forward the full path or strip the prefix itself.
	if rel == "" {
		rel = "/"
	}

	if isHealthPath(rel) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		if r.Method != http.MethodHead {
			_, _ = w.Write([]byte("ok\n"))
		}
		return
	}

	if hasDotDotSegment(rel) {
		http.NotFound(w, r)
		return
	}

	// Clean the path and resolve it inside the web root.
	cleanRel := strings.TrimPrefix(path.Clean("/"+rel), "/")
	if cleanRel == "." {
		cleanRel = ""
	}
	full := filepath.Join(a.wwwRoot, filepath.FromSlash(cleanRel))
	if cleanRel != "" && !withinRoot(a.wwwRoot, full) {
		http.NotFound(w, r)
		return
	}

	info, statErr := os.Stat(full)
	switch {
	case statErr == nil && info.IsDir():
		// A directory is served only through its own index.html; directories are
		// never listed and other directory requests fall through to the SPA.
		if cleanRel == "" {
			a.serveIndex(w, r)
			return
		}
		dirIndex := filepath.Join(full, "index.html")
		if di, err := os.Stat(dirIndex); err == nil && di.Mode().IsRegular() {
			a.serveFile(w, r, dirIndex, path.Join(cleanRel, "index.html"))
			return
		}
		if isFileRequest(rel, cleanRel) {
			http.NotFound(w, r)
			return
		}
		a.serveIndex(w, r)

	case statErr == nil && info.Mode().IsRegular():
		a.serveFile(w, r, full, cleanRel)

	case statErr != nil && !errors.Is(statErr, os.ErrNotExist):
		// Permission errors and similar conditions must not silently become the
		// SPA shell, otherwise a broken deployment looks like a working one.
		log.Printf("stat %s: %v", cleanRel, statErr)
		http.Error(w, "internal server error", http.StatusInternalServerError)

	default:
		// Missing file: only non-file GET/HEAD requests get the SPA fallback.
		if isFileRequest(rel, cleanRel) {
			http.NotFound(w, r)
			return
		}
		a.serveIndex(w, r)
	}
}

func (a *app) setCommonHeaders(w http.ResponseWriter) {
	h := w.Header()
	if a.cfg.COOP != "" {
		h.Set("Cross-Origin-Opener-Policy", a.cfg.COOP)
	}
	if a.cfg.COEP != "" {
		h.Set("Cross-Origin-Embedder-Policy", a.cfg.COEP)
	}
	if a.cfg.CORP != "" {
		h.Set("Cross-Origin-Resource-Policy", a.cfg.CORP)
	}
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "same-origin")
}

func (a *app) serveIndex(w http.ResponseWriter, r *http.Request) {
	a.serveFile(w, r, a.index, "index.html")
}

// serveFile serves one regular file, refusing symlinks that escape the web root.
// relPath is the path relative to the web root and drives MIME/cache decisions.
func (a *app) serveFile(w http.ResponseWriter, r *http.Request, abs, relPath string) {
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if !withinRoot(a.wwwRoot, real) {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(real)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}

	base := path.Base(relPath)
	w.Header().Set("Content-Type", contentTypeFor(relPath))
	w.Header().Set("Cache-Control", cacheControl(relPath))
	if strings.HasSuffix(base, ".js") || strings.HasSuffix(base, ".mjs") {
		// Safe on non-worker scripts too; it is the scope a worker may claim.
		if a.cfg.SWAllowed != "" {
			w.Header().Set("Service-Worker-Allowed", a.cfg.SWAllowed)
		}
	}
	http.ServeContent(w, r, base, info.ModTime(), f)
}

// stripPrefix removes prefix from p. It reports false when p is outside the
// prefix. A request that already arrives without the prefix (gateway-stripped)
// is passed through by the caller only when it does not start like a foreign
// path; see the note below.
func stripPrefix(p, prefix string) (string, bool) {
	if prefix == "" {
		return p, true
	}
	if p == prefix {
		return "/", true
	}
	if strings.HasPrefix(p, prefix+"/") {
		return p[len(prefix):], true
	}
	// The socket is also reachable directly and some gateway setups strip the
	// prefix before forwarding. Accept root-relative paths that cannot belong to
	// another app's prefixed route.
	if !strings.HasPrefix(p, "/app/") {
		return p, true
	}
	return "", false
}

// isFileRequest classifies a request as asking for a file (which must 404 when
// missing) rather than an SPA route (which receives index.html).
func isFileRequest(rawRel, cleanRel string) bool {
	if strings.HasSuffix(rawRel, "/") || cleanRel == "" {
		return false
	}
	base := path.Base(cleanRel)
	return path.Ext(base) != ""
}

func isHealthPath(rel string) bool {
	return rel == "/healthz" || rel == "/healthz/"
}

func hasDotDotSegment(p string) bool {
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return true
		}
	}
	return false
}

// withinRoot reports whether p is root itself or strictly inside it. Both
// arguments must be absolute cleaned paths with symlinks already resolved.
func withinRoot(root, p string) bool {
	if p == root {
		return true
	}
	return strings.HasPrefix(p, root+string(os.PathSeparator))
}

func cacheControl(relPath string) string {
	rel := strings.TrimPrefix(relPath, "/")
	if rel == "index.html" || rel == "" {
		return noCache
	}
	base := path.Base(rel)
	switch strings.ToLower(path.Ext(base)) {
	case ".html", ".webmanifest":
		return noCache
	}
	// The web manifest and the local template catalog are small, stable-named
	// files read at startup. build/texlyre-meta.json asks for no-cache on them
	// so upgrades and template edits are picked up without a hard refresh.
	if strings.EqualFold(base, "manifest.json") || rel == "examples/templates.json" {
		return noCache
	}
	if isServiceWorkerPath(rel) {
		return noCache
	}
	// Vite writes hashed bundles under assets/. Public assets copied into the
	// same tree (fonts, grammars, images) keep their plain names and, like
	// core/ WASM data files, are served with the short cache lifetime.
	if strings.HasPrefix(rel, "assets/") && hashedNameRe.MatchString(base) {
		return immutableCache
	}
	return shortCache
}

// isServiceWorkerPath recognizes the common Workbox/vite-plugin-pwa output
// names. Service-Worker-Allowed is sent for every JavaScript response, so an
// unusual rename still works; this list only controls the no-cache policy.
func isServiceWorkerPath(rel string) bool {
	base := strings.ToLower(path.Base(rel))
	switch base {
	case "sw.js", "sw.mjs", "service-worker.js", "service-worker.mjs", "serviceworker.js":
		return true
	}
	if strings.HasPrefix(base, "sw-") && (strings.HasSuffix(base, ".js") || strings.HasSuffix(base, ".mjs")) {
		return true
	}
	return false
}

var mimeTypes = map[string]string{
	".html":        "text/html; charset=utf-8",
	".htm":         "text/html; charset=utf-8",
	".js":          "text/javascript; charset=utf-8",
	".mjs":         "text/javascript; charset=utf-8",
	".cjs":         "text/javascript; charset=utf-8",
	".css":         "text/css; charset=utf-8",
	".json":        "application/json; charset=utf-8",
	".map":         "application/json; charset=utf-8",
	".webmanifest": "application/manifest+json; charset=utf-8",
	".wasm":        "application/wasm",
	".woff":        "font/woff",
	".woff2":       "font/woff2",
	".ttf":         "font/ttf",
	".otf":         "font/otf",
	".eot":         "application/vnd.ms-fontobject",
	".png":         "image/png",
	".jpg":         "image/jpeg",
	".jpeg":        "image/jpeg",
	".gif":         "image/gif",
	".webp":        "image/webp",
	".avif":        "image/avif",
	".svg":         "image/svg+xml",
	".ico":         "image/x-icon",
	".txt":         "text/plain; charset=utf-8",
	".xml":         "application/xml; charset=utf-8",
	".pdf":         "application/pdf",
	".zip":         "application/zip",
	".gz":          "application/gzip",
	".tex":         "text/plain; charset=utf-8",
	".bib":         "text/plain; charset=utf-8",
	".typ":         "text/plain; charset=utf-8",
	".bin":         "application/octet-stream",
	".dat":         "application/octet-stream",
}

func contentTypeFor(relPath string) string {
	ext := strings.ToLower(path.Ext(relPath))
	if ct, ok := mimeTypes[ext]; ok {
		return ct
	}
	if ct := mime.TypeByExtension(ext); ct != "" {
		return ct
	}
	return "application/octet-stream"
}

func main() {
	log.SetFlags(log.LstdFlags)
	if err := run(loadConfig()); err != nil {
		log.Printf("fnos-latex-server: %v", err)
		os.Exit(1)
	}
}

func run(cfg config) error {
	a, err := newApp(cfg)
	if err != nil {
		return err
	}

	if dir := filepath.Dir(cfg.SocketPath); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create socket dir %q: %w", dir, err)
		}
	}
	if fi, err := os.Lstat(cfg.SocketPath); err == nil {
		if fi.IsDir() {
			return fmt.Errorf("socket path %q is a directory", cfg.SocketPath)
		}
		// A stale socket (or stale file) from a previous run would make Listen
		// fail with "address already in use".
		if err := os.Remove(cfg.SocketPath); err != nil {
			return fmt.Errorf("remove stale socket %q: %w", cfg.SocketPath, err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("stat socket path %q: %w", cfg.SocketPath, err)
	}

	ln, err := net.Listen("unix", cfg.SocketPath)
	if err != nil {
		return fmt.Errorf("listen on unix socket %q: %w", cfg.SocketPath, err)
	}
	// The gateway, when it connects as another user or group, needs to open the
	// socket; the app process itself already owns it.
	if err := os.Chmod(cfg.SocketPath, 0o666); err != nil {
		_ = ln.Close()
		_ = os.Remove(cfg.SocketPath)
		return fmt.Errorf("chmod socket %q: %w", cfg.SocketPath, err)
	}
	defer func() {
		_ = ln.Close()
		_ = os.Remove(cfg.SocketPath)
	}()

	log.Printf("listening on unix socket %s (www=%s, prefix=%q)", cfg.SocketPath, a.wwwRoot, cfg.Prefix)

	srv := &http.Server{
		Handler:           a,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()

	select {
	case <-ctx.Done():
		log.Printf("shutdown signal received")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown: %v (closing)", err)
			_ = srv.Close()
		}
		return nil
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
