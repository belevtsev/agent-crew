package viewer

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
)

//go:embed testdata/local.js
var localScript []byte

const policy = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'"

// Server gives the browser tests the embedded viewer and a recording reader
// over HTTP. The program has no local server.
type Server struct {
	listener net.Listener
	http     *http.Server
	reader   recording.Reader
	token    string
	host     string
	origin   string
}

// Listen binds to a new IPv4 loopback port. Call Serve to accept requests,
// then Close when the viewer process is done. The caller owns the reader.
func Listen(reader recording.Reader) (*Server, error) {
	if reader == nil {
		return nil, errors.New("viewer requires a recording reader")
	}
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return nil, fmt.Errorf("generate viewer authorization: %w", err)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("listen for viewer: %w", err)
	}

	host := listener.Addr().String()
	server := &Server{
		listener: listener, reader: reader, host: host, origin: "http://" + host,
		token: base64.RawURLEncoding.EncodeToString(secret[:]),
	}
	server.http = &http.Server{
		Handler:           http.HandlerFunc(server.handle),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	return server, nil
}

// URL returns a launch URL whose fragment authorizes the local browser tab.
func (s *Server) URL() string { return s.origin + "/#token=" + s.token }

func (s *Server) Serve() error {
	err := s.http.Serve(s.listener)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (s *Server) Close() error {
	// Close also covers the listener-before-Serve case for canceled launches.
	defer s.listener.Close()
	return s.http.Close()
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	headers := w.Header()
	headers.Set("Cache-Control", "no-store")
	headers.Set("Content-Security-Policy", policy)
	headers.Set("Cross-Origin-Resource-Policy", "same-origin")
	headers.Set("Referrer-Policy", "no-referrer")
	headers.Set("X-Content-Type-Options", "nosniff")
	headers.Set("X-Frame-Options", "DENY")

	origins := r.Header.Values("Origin")
	if r.Host != s.host || (len(origins) != 0 && (len(origins) != 1 || origins[0] != s.origin)) {
		http.Error(w, "Viewer origin denied.", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodGet {
		headers.Set("Allow", http.MethodGet)
		http.Error(w, "Method not allowed.", http.StatusMethodNotAllowed)
		return
	}

	switch r.URL.Path {
	case "/":
		// The page has no transport of its own. native.go adds the shipped one.
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		const next = `<script src="/plan.js" defer></script>`
		_, _ = w.Write(bytes.Replace(officeAsset("index.html"), []byte(next), []byte(`<script src="/local.js" defer></script>`+next), 1))
	case "/app.css":
		serveAsset(w, "app.css", "text/css; charset=utf-8")
	case "/app.js":
		serveAsset(w, "app.js", "text/javascript; charset=utf-8")
	case "/plan.css":
		serveAsset(w, "plan.css", "text/css; charset=utf-8")
	case "/plan.js":
		serveAsset(w, "plan.js", "text/javascript; charset=utf-8")
	case "/characters.js":
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write([]byte(officeDesignScript()))
	case "/local.js":
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write(localScript)
	case "/office.png":
		serveAsset(w, "office.png", "image/png")
	case "/api/sessions", "/api/view":
		authorization := r.Header.Values("Authorization")
		if len(authorization) != 1 || subtle.ConstantTimeCompare([]byte(authorization[0]), []byte("Bearer "+s.token)) != 1 {
			http.Error(w, "Open the full local viewer link.", http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/api/sessions" {
			s.list(w, r)
		} else {
			s.read(w, r)
		}
	default:
		http.NotFound(w, r)
	}
}

func serveAsset(w http.ResponseWriter, name, mediaType string) {
	data, err := assets.ReadFile("web/" + name)
	if err != nil {
		http.Error(w, "Viewer asset unavailable.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", mediaType)
	_, _ = w.Write(data)
}

func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	if r.URL.RawQuery != "" {
		http.Error(w, "Unexpected session list parameters.", http.StatusBadRequest)
		return
	}
	result, err := AppSessions(r.Context(), s.reader)
	if err != nil {
		http.Error(w, "Recorded sessions unavailable.", http.StatusInternalServerError)
		return
	}
	writeJSON(w, result)
}

func (s *Server) read(w http.ResponseWriter, r *http.Request) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(query["session"]) != 1 || query.Get("session") == "" ||
		len(query) > 2 || (len(query) == 2 && !query.Has("through")) {
		http.Error(w, "Invalid session query.", http.StatusBadRequest)
		return
	}
	var through *uint64
	if values, hasCursor := query["through"]; hasCursor {
		cursor, err := strconv.ParseUint(query.Get("through"), 10, 64)
		if len(values) != 1 || err != nil {
			http.Error(w, "Invalid replay position.", http.StatusBadRequest)
			return
		}
		through = &cursor
	}

	view, err := AppView(r.Context(), s.reader, query.Get("session"), through)
	switch {
	case errors.Is(err, recording.ErrNotFound):
		http.Error(w, "Recorded session unavailable.", http.StatusNotFound)
	case errors.Is(err, recording.ErrInvalidCursor):
		http.Error(w, "Replay position unavailable.", http.StatusBadRequest)
	case err != nil:
		http.Error(w, "Recorded activity unavailable.", http.StatusInternalServerError)
	default:
		writeJSON(w, view)
	}
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(value)
}

// AppSessions returns session metadata in the viewer wire format.
func AppSessions(ctx context.Context, reader recording.Reader) (any, error) {
	summaries, err := reader.List(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]sessionData, 0, len(summaries))
	for _, summary := range summaries {
		result = append(result, sessionFrom(summary))
	}
	return result, nil
}

// AppView returns the snapshot and activity at a position in the viewer wire format.
func AppView(ctx context.Context, reader recording.Reader, id string, through *uint64) (any, error) {
	view, err := reader.Read(ctx, id, through)
	if err != nil {
		return nil, err
	}
	return viewFrom(view), nil
}
