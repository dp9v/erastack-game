package server

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"crypto/subtle"

	"github.com/dp9v/erastack-game/internal/auth"
	"github.com/dp9v/erastack-game/internal/limits"
	"github.com/dp9v/erastack-game/internal/store"
	"golang.org/x/oauth2"
)

const (
	sessionCookie = "erastack_session"
	oauthCookie   = "erastack_oauth"
	sessionTTL    = 30 * 24 * time.Hour
)

func (s *Server) setCookie(w http.ResponseWriter, name, value string, ttl time.Duration) {
	c := &http.Cookie{Name: name, Value: value, Path: "/", HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteLaxMode, MaxAge: int(ttl.Seconds())}
	if value == "" {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}

// user returns the logged-in user or nil.
func (s *Server) user(r *http.Request) (*store.User, error) {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil, nil
	}
	u, err := s.store.SessionUser(auth.HashToken(c.Value), time.Now())
	if err == store.ErrNotFound {
		return nil, nil
	}
	return u, err
}

type userHandler func(http.ResponseWriter, *http.Request, *store.User) error

func (s *Server) asUser(h userHandler) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		u, err := s.user(r)
		if err != nil {
			return err
		}
		if u == nil {
			return errUnauthorized
		}
		return h(w, r, u)
	}
}

func (s *Server) asAdmin(h userHandler) handler {
	return s.asUser(func(w http.ResponseWriter, r *http.Request, u *store.User) error {
		if !u.Admin {
			return errForbidden
		}
		return h(w, r, u)
	})
}

func (s *Server) config(w http.ResponseWriter, r *http.Request) error {
	u, err := s.user(r)
	if err != nil {
		return err
	}
	names := []string{}
	for _, p := range s.cfg.Providers {
		names = append(names, p.Name)
	}
	l := s.cfg.Limits
	return send(w, map[string]any{
		"user": u, "providers": names, "version": s.cfg.Build.Version,
		"limits": map[string]any{
			"zipBytes": l.ZipBytes, "imageBytes": l.ImageBytes, "cards": l.Cards,
			"players": l.Players, "cardsPerHand": l.CardsPerHand, "privateSets": l.PrivateSets,
		},
	})
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (s *Server) startSession(w http.ResponseWriter, u *store.User) error {
	token, hash := auth.NewToken()
	if err := s.store.CreateSession(hash, u.ID, time.Now().Add(sessionTTL)); err != nil {
		return err
	}
	s.setCookie(w, sessionCookie, token, sessionTTL)
	return nil
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) error {
	var c credentials
	if err := body(w, r, &c); err != nil {
		return err
	}
	if !auth.ValidUsername(c.Username) {
		return &apiError{400, "bad_username"}
	}
	if !auth.ValidPassword(c.Password) {
		return &apiError{400, "bad_password"}
	}
	if err := s.limiter.use(limits.Register, s.ip(r)); err != nil {
		return err
	}
	u, err := s.store.CreateUser(c.Username, auth.HashPassword(c.Password), false, time.Now())
	if err != nil {
		return err
	}
	if err := s.startSession(w, u); err != nil {
		return err
	}
	return send(w, u)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	var c credentials
	if err := body(w, r, &c); err != nil {
		return err
	}
	if err := s.limiter.use(limits.Login, s.ip(r)); err != nil {
		return err
	}
	u, err := s.store.UserByName(c.Username)
	if err == store.ErrNotFound {
		u, err = &store.User{}, nil
	}
	if err != nil {
		return err
	}
	if len(c.Password) > 256 || !auth.CheckPassword(u.PasswordHash, c.Password) {
		// Empty for an unknown name: people type passwords into that field by mistake.
		slog.Warn("login failed", "account", u.Username)
		return &apiError{401, "wrong_login"}
	}
	if u.Blocked {
		return &apiError{403, "blocked"}
	}
	if err := s.startSession(w, u); err != nil {
		return err
	}
	return send(w, u)
}

// changePassword ends every session of the user and starts a new one here.
func (s *Server) changePassword(w http.ResponseWriter, r *http.Request, u *store.User) error {
	var c struct {
		OldPassword string `json:"oldPassword"`
		NewPassword string `json:"newPassword"`
	}
	if err := body(w, r, &c); err != nil {
		return err
	}
	if !auth.ValidPassword(c.NewPassword) {
		return &apiError{400, "bad_password"}
	}
	// Shares the limit of logins: both let a password be guessed.
	if err := s.limiter.use(limits.Login, s.ip(r)); err != nil {
		return err
	}
	if len(c.OldPassword) > 256 || !auth.CheckPassword(u.PasswordHash, c.OldPassword) {
		slog.Warn("password change failed", "account", u.Username)
		return &apiError{403, "wrong_password"}
	}
	if err := s.store.ChangePassword(u.ID, u.PasswordHash, auth.HashPassword(c.NewPassword)); err != nil {
		return err
	}
	if err := s.startSession(w, u); err != nil {
		return err
	}
	return reply(w, nil)
}

// requestDeletion asks the administrator to delete the user's own account.
func (s *Server) requestDeletion(w http.ResponseWriter, _ *http.Request, u *store.User) error {
	if u.Admin {
		return errForbidden // the server could be left without an administrator
	}
	return reply(w, s.store.RequestDeletion(u.ID, time.Now()))
}

func (s *Server) cancelDeletion(w http.ResponseWriter, _ *http.Request, u *store.User) error {
	return reply(w, s.store.CancelDeletion(u.ID))
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) error {
	if c, err := r.Cookie(sessionCookie); err == nil {
		if err := s.store.DeleteSession(auth.HashToken(c.Value)); err != nil {
			return err
		}
	}
	s.setCookie(w, sessionCookie, "", 0)
	return reply(w, nil)
}

func (s *Server) provider(r *http.Request) *auth.Provider {
	for _, p := range s.cfg.Providers {
		if p.Name == r.PathValue("provider") {
			return p
		}
	}
	return nil
}

func (s *Server) socialStart(w http.ResponseWriter, r *http.Request) {
	p := s.provider(r)
	if p == nil {
		http.NotFound(w, r)
		return
	}
	state, _ := auth.NewToken()
	verifier := oauth2.GenerateVerifier()
	s.setCookie(w, oauthCookie, p.Name+"."+state+"."+verifier, 10*time.Minute)
	http.Redirect(w, r, p.AuthURL(state, verifier), http.StatusFound)
}

func (s *Server) socialCallback(w http.ResponseWriter, r *http.Request) {
	back := func(code string) { http.Redirect(w, r, "/login?error="+code, http.StatusFound) }
	p := s.provider(r)
	if p == nil {
		http.NotFound(w, r)
		return
	}
	// The cookie ties the reply to the browser that asked for it.
	c, err := r.Cookie(oauthCookie)
	s.setCookie(w, oauthCookie, "", 0)
	if err != nil {
		back("social_failed")
		return
	}
	parts := strings.SplitN(c.Value, ".", 3)
	if len(parts) != 3 || parts[0] != p.Name || r.FormValue("code") == "" ||
		subtle.ConstantTimeCompare([]byte(parts[1]), []byte(r.FormValue("state"))) != 1 {
		back("social_failed")
		return
	}
	if s.limiter.use(limits.Login, s.ip(r)) != nil {
		back("too_many_requests")
		return
	}
	id, err := p.Exchange(r.Context(), r.FormValue("code"), parts[2])
	if err != nil {
		slog.Warn("social login failed", "err", err)
		back("social_failed")
		return
	}
	u, err := s.store.UserByIdentity(p.Name, id.Subject, auth.Usernames(id.Name), time.Now())
	if err != nil {
		slog.Error("social login", "err", err)
		back("server_error")
		return
	}
	if u.Blocked {
		back("blocked")
		return
	}
	if err := s.startSession(w, u); err != nil {
		slog.Error("social login", "err", err)
		back("server_error")
		return
	}
	http.Redirect(w, r, "/", http.StatusFound)
}
