package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/dp9v/erastack-game/internal/cardset"
	"github.com/dp9v/erastack-game/internal/limits"
	"github.com/dp9v/erastack-game/internal/room"
	"github.com/dp9v/erastack-game/internal/store"
)

// withRoom looks the room up. Wrong codes use up the visitor's allowance, so
// codes cannot be guessed; players in a room never notice the limit.
func (s *Server) withRoom(h func(http.ResponseWriter, *http.Request, *room.Room) error) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		ip := s.ip(r)
		if s.limiter.spent(limits.RoomCode, ip) {
			return errTooMany
		}
		rm, err := s.rooms.Get(r.PathValue("code"))
		if err != nil {
			s.limiter.use(limits.RoomCode, ip)
			return err
		}
		return h(w, r, rm)
	}
}

func (s *Server) publicRooms(w http.ResponseWriter, _ *http.Request) error {
	return send(w, s.rooms.Public())
}

func (s *Server) roomInfo(w http.ResponseWriter, _ *http.Request, rm *room.Room) error {
	return send(w, rm.Summary())
}

func (s *Server) joinRoom(w http.ResponseWriter, r *http.Request, rm *room.Room) error {
	var in struct {
		Name    string `json:"name"`
		Browser string `json:"browser"`
	}
	if err := body(w, r, &in); err != nil {
		return err
	}
	token, err := rm.Join(in.Name, in.Browser)
	if err != nil {
		return err
	}
	return send(w, map[string]string{"playerToken": token})
}

func (s *Server) roomImage(w http.ResponseWriter, r *http.Request, rm *room.Room) error {
	path, ok := rm.Image(r.PathValue("name"))
	if !ok {
		return store.ErrNotFound
	}
	w.Header().Set("Cache-Control", "private, max-age=86400, immutable")
	http.ServeFile(w, r, path)
	return nil
}

// createRoom takes the options as JSON in the query. The body is a ZIP, unless
// the query names a saved set.
func (s *Server) createRoom(w http.ResponseWriter, r *http.Request) error {
	var o room.Options
	if json.Unmarshal([]byte(r.URL.Query().Get("options")), &o) != nil {
		return errBadRequest
	}
	ip := s.ip(r)
	if err := s.rooms.Capacity(ip); err != nil {
		return err
	}
	if err := s.limiter.use(limits.CreateRoom, ip); err != nil {
		return err
	}
	var set *cardset.Set
	var dir string
	var err error
	if id := r.URL.Query().Get("set"); id != "" {
		set, dir, err = s.savedSet(id, r)
	} else {
		var done func()
		set, dir, done, err = s.receive(w, r)
		if err == nil {
			defer done() // after the images are in the room's directory
		}
	}
	if err != nil {
		return err
	}
	final := filepath.Join(s.cfg.DataDir, "rooms", store.NewID())
	if err := os.Rename(dir, final); err != nil {
		os.RemoveAll(dir)
		return err
	}
	tokens, err := s.rooms.Create(o, set, final, ip, time.Now())
	if err != nil {
		os.RemoveAll(final)
		return err
	}
	return send(w, tokens)
}

// savedSet loads the visitor's own set, or the public version of anyone's.
func (s *Server) savedSet(id string, r *http.Request) (*cardset.Set, string, error) {
	u, err := s.user(r)
	if err != nil {
		return nil, "", err
	}
	info, err := s.store.Set(id, store.Current)
	if err != nil {
		return nil, "", err
	}
	if u == nil || info.OwnerID != u.ID {
		if info, err = s.store.Set(id, store.Public); err != nil {
			return nil, "", err
		}
	}
	set, images, err := s.store.Load(info.VersionID)
	if err != nil {
		return nil, "", err
	}
	dir, err := os.MkdirTemp(filepath.Join(s.cfg.DataDir, "tmp"), "set")
	if err != nil {
		return nil, "", err
	}
	if err := room.LinkImages(images, dir); err != nil {
		os.RemoveAll(dir)
		return nil, "", err
	}
	return set, dir, nil
}
