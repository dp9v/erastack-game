package server

import (
	"errors"
	"log/slog"
	"net/http"
	"unicode/utf8"

	"github.com/dp9v/erastack-game/internal/auth"
	"github.com/dp9v/erastack-game/internal/store"
)

// logAdmin records what an administrator changed, once it has worked.
func logAdmin(admin *store.User, err error, action string, args ...any) error {
	if err == nil {
		slog.Info("admin: "+action, append([]any{"admin", admin.Username}, args...)...)
	}
	return err
}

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
	target, err := s.store.UserByID(r.PathValue("id"))
	if err != nil {
		return err
	}
	action := "user unblocked"
	if in.Blocked {
		action = "user blocked"
	}
	return reply(w, logAdmin(u, s.store.SetBlocked(target.ID, in.Blocked), action, "user", target.Username))
}

// adminDeleteUser removes an account with everything it saved.
func (s *Server) adminDeleteUser(w http.ResponseWriter, r *http.Request, u *store.User) error {
	if r.PathValue("id") == u.ID {
		return errForbidden // the server could be left without an administrator
	}
	target, err := s.store.UserByID(r.PathValue("id"))
	if err != nil {
		return err
	}
	return reply(w, logAdmin(u, s.store.DeleteUser(target.ID), "user deleted", "user", target.Username))
}

type deletionRequest struct {
	User *store.User      `json:"user"`
	Sets []*store.SetInfo `json:"sets"` // the public ones, which can be kept
}

// adminDeletions lists the accounts whose users asked to have them deleted.
func (s *Server) adminDeletions(w http.ResponseWriter, _ *http.Request, _ *store.User) error {
	users, err := s.store.Users()
	if err != nil {
		return err
	}
	list := []deletionRequest{}
	for _, user := range users {
		if user.DeleteRequestedAt == nil {
			continue
		}
		sets, err := s.store.PublicSetsOf(user.ID)
		if err != nil {
			return err
		}
		list = append(list, deletionRequest{user, sets})
	}
	return send(w, list)
}

// adminApproveDeletion deletes a requested account. The administrator can take
// over public sets of it.
func (s *Server) adminApproveDeletion(w http.ResponseWriter, r *http.Request, u *store.User) error {
	var in struct {
		Keep []string `json:"keep"`
	}
	if err := body(w, r, &in); err != nil {
		return err
	}
	target, err := s.store.UserByID(r.PathValue("id"))
	if err != nil {
		return err
	}
	err = s.store.ApproveDeletion(target.ID, u.ID, in.Keep)
	if errors.Is(err, store.ErrConflict) {
		return &apiError{409, "deletion_changed"}
	}
	return reply(w, logAdmin(u, err, "account deletion approved", "user", target.Username, "sets kept", len(in.Keep)))
}

// adminPassword sets a random password for the administrator to pass on.
func (s *Server) adminPassword(w http.ResponseWriter, r *http.Request, u *store.User) error {
	target, err := s.store.UserByID(r.PathValue("id"))
	if err != nil {
		return err
	}
	token, _ := auth.NewToken()
	password := token[:12]
	err = logAdmin(u, s.store.SetPassword(target.ID, auth.HashPassword(password)), "password reset", "user", target.Username)
	if err != nil {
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

func (s *Server) adminApprove(w http.ResponseWriter, r *http.Request, u *store.User) error {
	var d decision
	if err := body(w, r, &d); err != nil {
		return err
	}
	id := r.PathValue("id")
	return reply(w, logAdmin(u, s.store.Approve(id, d.VersionID), "set approved", "set", id))
}

func (s *Server) adminReject(w http.ResponseWriter, r *http.Request, u *store.User) error {
	var d decision
	if err := body(w, r, &d); err != nil {
		return err
	}
	if utf8.RuneCountInString(d.Reason) > 500 {
		return errBadRequest
	}
	id := r.PathValue("id")
	return reply(w, logAdmin(u, s.store.Reject(id, d.VersionID, d.Reason), "set rejected", "set", id))
}

func (s *Server) adminRooms(w http.ResponseWriter, _ *http.Request, _ *store.User) error {
	return send(w, s.rooms.All())
}

func (s *Server) adminExtend(w http.ResponseWriter, r *http.Request, u *store.User) error {
	return reply(w, logAdmin(u, s.rooms.Extend(r.PathValue("code")), "room extended"))
}

func (s *Server) adminClose(w http.ResponseWriter, r *http.Request, u *store.User) error {
	return reply(w, logAdmin(u, s.rooms.Delete(r.PathValue("code")), "room closed"))
}
