package server

import (
	"net/http"
	"unicode/utf8"

	"github.com/dp9v/erastack-game/internal/auth"
	"github.com/dp9v/erastack-game/internal/store"
)

func (s *Server) adminUsers(w http.ResponseWriter, _ *http.Request, _ *store.User) error {
	list, err := s.store.Users()
	if err != nil {
		return err
	}
	return send(w, list)
}

func (s *Server) adminBlock(w http.ResponseWriter, r *http.Request, u *store.User) error {
	var in struct {
		Blocked bool `json:"blocked"`
	}
	if err := body(w, r, &in); err != nil {
		return err
	}
	if r.PathValue("id") == u.ID {
		return errForbidden // locking yourself out helps nobody
	}
	return reply(w, s.store.SetBlocked(r.PathValue("id"), in.Blocked))
}

// adminPassword sets a random password for the administrator to pass on.
func (s *Server) adminPassword(w http.ResponseWriter, r *http.Request, _ *store.User) error {
	token, _ := auth.NewToken()
	password := token[:12]
	if err := s.store.SetPassword(r.PathValue("id"), auth.HashPassword(password)); err != nil {
		return err
	}
	return send(w, map[string]string{"password": password})
}

func (s *Server) adminSets(w http.ResponseWriter, _ *http.Request, _ *store.User) error {
	list, err := s.store.AllSets()
	if err != nil {
		return err
	}
	return send(w, list)
}

func (s *Server) adminReview(w http.ResponseWriter, _ *http.Request, _ *store.User) error {
	list, err := s.store.PendingSets()
	if err != nil {
		return err
	}
	return send(w, list)
}

type decision struct {
	VersionID string `json:"versionId"`
	Reason    string `json:"reason"`
}

func (s *Server) adminApprove(w http.ResponseWriter, r *http.Request, _ *store.User) error {
	var d decision
	if err := body(w, r, &d); err != nil {
		return err
	}
	return reply(w, s.store.Approve(r.PathValue("id"), d.VersionID))
}

func (s *Server) adminReject(w http.ResponseWriter, r *http.Request, _ *store.User) error {
	var d decision
	if err := body(w, r, &d); err != nil {
		return err
	}
	if utf8.RuneCountInString(d.Reason) > 500 {
		return errBadRequest
	}
	return reply(w, s.store.Reject(r.PathValue("id"), d.VersionID, d.Reason))
}

func (s *Server) adminRooms(w http.ResponseWriter, _ *http.Request, _ *store.User) error {
	return send(w, s.rooms.All())
}

func (s *Server) adminExtend(w http.ResponseWriter, r *http.Request, _ *store.User) error {
	return reply(w, s.rooms.Extend(r.PathValue("code")))
}
