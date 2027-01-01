// Package server is the HTTP API.
package server

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/dp9v/erastack-game/internal/auth"
	"github.com/dp9v/erastack-game/internal/cardset"
	"github.com/dp9v/erastack-game/internal/game"
	"github.com/dp9v/erastack-game/internal/limits"
	"github.com/dp9v/erastack-game/internal/room"
	"github.com/dp9v/erastack-game/internal/store"
)

type Config struct {
	DataDir    string
	PublicURL  string // as visitors see it, without a trailing slash
	TrustProxy bool   // take visitor addresses from X-Forwarded-For
	Limits     limits.Limits
	Providers  []*auth.Provider
	Web        fs.FS
	Build      Build
}

// Build says which build is running. It is public.
type Build struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	BuiltAt string `json:"builtAt"` // RFC 3339, in UTC
}

type Server struct {
	cfg     Config
	store   *store.Store
	rooms   *room.Manager
	limiter *limiter
	uploads chan struct{} // uploads being processed
	secure  bool

	diskMu   sync.Mutex
	reserved int64 // disk space promised to uploads that are not stored yet
}

func New(cfg Config, st *store.Store) (*Server, error) {
	tmp := filepath.Join(cfg.DataDir, "tmp")
	if err := errors.Join(os.RemoveAll(tmp), os.MkdirAll(tmp, 0o700)); err != nil {
		return nil, err
	}
	rooms, err := room.NewManager(filepath.Join(cfg.DataDir, "rooms"), cfg.Limits)
	if err != nil {
		return nil, err
	}
	return &Server{
		cfg: cfg, store: st, rooms: rooms, limiter: newLimiter(cfg.Limits.Rates),
		uploads: make(chan struct{}, 4), secure: strings.HasPrefix(cfg.PublicURL, "https://"),
	}, nil
}

// Sweep deletes everything whose time is up.
func (s *Server) Sweep(now time.Time) {
	if n := s.rooms.Expire(now); n > 0 {
		slog.Info("rooms closed", "count", n)
	}
	s.rooms.PassOn(now)
	n, err := s.store.Expire(now)
	if err != nil {
		slog.Error("expiring sets", "err", err)
	}
	if n > 0 {
		slog.Info("private sets expired", "count", n)
	}
	s.limiter.sweep(now)
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	handle := func(pattern string, h handler) { mux.Handle(pattern, wrap(h)) }

	handle("GET /api/health", func(w http.ResponseWriter, r *http.Request) error {
		return reply(w, s.store.Ping(r.Context()))
	})
	handle("GET /api/config", s.config)
	handle("GET /api/version", func(w http.ResponseWriter, _ *http.Request) error {
		return send(w, s.cfg.Build)
	})

	handle("POST /api/auth/register", s.register)
	handle("POST /api/auth/login", s.login)
	handle("POST /api/auth/logout", s.logout)
	handle("POST /api/auth/password", s.asUser(s.changePassword))
	handle("POST /api/account/deletion", s.asUser(s.requestDeletion))
	handle("DELETE /api/account/deletion", s.asUser(s.cancelDeletion))
	mux.HandleFunc("GET /api/auth/{provider}/start", s.socialStart)
	mux.HandleFunc("GET /api/auth/{provider}/callback", s.socialCallback)

	handle("GET /api/sets", s.publicSets)
	handle("GET /api/my/sets", s.asUser(s.mySets))
	handle("POST /api/sets", s.asUser(s.createSet))
	handle("PUT /api/sets/{id}", s.asUser(s.updateSet))
	handle("DELETE /api/sets/{id}", s.asUser(s.deleteSet))
	handle("GET /api/sets/{id}/zip", s.asUser(s.downloadSet))
	handle("POST /api/sets/{id}/publish", s.asUser(s.publishSet))

	handle("GET /api/rooms", s.publicRooms)
	handle("POST /api/rooms", s.createRoom)
	handle("GET /api/rooms/{code}", s.withRoom(s.roomInfo))
	handle("POST /api/rooms/{code}/join", s.withRoom(s.joinRoom))
	handle("GET /api/rooms/{code}/images/{name}", s.withRoom(s.roomImage))
	handle("GET /api/rooms/{code}/ws", s.withRoom(func(w http.ResponseWriter, r *http.Request, rm *room.Room) error {
		rm.Serve(w, r)
		return nil
	}))

	handle("GET /api/admin/users", s.asAdmin(s.adminUsers))
	handle("DELETE /api/admin/users/{id}", s.asAdmin(s.adminDeleteUser))
	handle("POST /api/admin/users/{id}/block", s.asAdmin(s.adminBlock))
	handle("POST /api/admin/users/{id}/password", s.asAdmin(s.adminPassword))
	handle("GET /api/admin/deletions", s.asAdmin(s.adminDeletions))
	handle("POST /api/admin/deletions/{id}/approve", s.asAdmin(s.adminApproveDeletion))
	handle("GET /api/admin/sets", s.asAdmin(s.adminSets))
	handle("GET /api/admin/review", s.asAdmin(s.adminReview))
	handle("POST /api/admin/sets/{id}/approve", s.asAdmin(s.adminApprove))
	handle("POST /api/admin/sets/{id}/reject", s.asAdmin(s.adminReject))
	handle("GET /api/admin/rooms", s.asAdmin(s.adminRooms))
	handle("POST /api/admin/rooms/{code}/extend", s.asAdmin(s.adminExtend))
	handle("DELETE /api/admin/rooms/{code}", s.asAdmin(s.adminClose))

	handle("/api/", func(http.ResponseWriter, *http.Request) error { return store.ErrNotFound })
	mux.Handle("/", spa(s.cfg.Web))
	return headers(http.NewCrossOriginProtection().Handler(mux))
}

func headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob: data:; style-src 'self' 'unsafe-inline'; "+
			"object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

// spa serves the built frontend, and index.html for its client-side routes.
func spa(web fs.FS) http.Handler {
	files := http.FileServerFS(web)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if strings.HasPrefix(name, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		if info, err := fs.Stat(web, name); name != "" && (err != nil || info.IsDir()) {
			if strings.HasPrefix(name, "assets/") {
				w.Header().Set("Cache-Control", "no-store")
				http.NotFound(w, r)
				return
			}
			http.ServeFileFS(w, r, web, "index.html")
			return
		}
		files.ServeHTTP(w, r)
	})
}

// Errors

type handler func(http.ResponseWriter, *http.Request) error

// apiError is an error code the frontend translates.
type apiError struct {
	status int
	code   string
}

func (e *apiError) Error() string { return e.code }

var (
	errUnauthorized = &apiError{401, "login_required"}
	errForbidden    = &apiError{403, "forbidden"}
	errTooMany      = &apiError{429, "too_many_requests"}
	errBadRequest   = &apiError{400, "bad_request"}
	errServerFull   = &apiError{507, "server_full"}
)

var statuses = map[error]int{
	store.ErrNotFound: 404, store.ErrTaken: 409, store.ErrConflict: 409, store.ErrTooManySets: 409,
	room.ErrNotFound: 404, room.ErrRemoved: 403, room.ErrFull: 409, room.ErrStarted: 409, room.ErrNameTaken: 409, room.ErrInUse: 409,
	room.ErrBadName: 400, room.ErrBadOptions: 400, room.ErrTooManyRooms: 429, game.ErrNotEnoughCards: 400,
}

func wrap(h handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := h(w, r)
		if err == nil {
			return
		}
		status, code, card, lang := 500, "server_error", 0, ""
		var ae *apiError
		var ce *cardset.Error
		if errors.As(err, &ae) {
			status, code = ae.status, ae.code
		} else if errors.As(err, &ce) {
			status, code, card, lang = 400, ce.Code, ce.Card, ce.Language
		} else {
			for e, st := range statuses {
				if errors.Is(err, e) {
					status, code = st, e.Error()
				}
			}
		}
		if status == 500 {
			slog.Error("request failed", "route", r.Pattern, "err", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(struct {
			Error    string `json:"error"`
			Card     int    `json:"card,omitempty"`
			Language string `json:"language,omitempty"`
		}{code, card, lang})
	})
}

func send(w http.ResponseWriter, v any) error {
	w.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(w).Encode(v)
}

// reply sends an empty object, or passes the error on.
func reply(w http.ResponseWriter, err error) error {
	if err != nil {
		return err
	}
	return send(w, struct{}{})
}

func body(w http.ResponseWriter, r *http.Request, v any) error {
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(v) != nil {
		return errBadRequest
	}
	return nil
}
