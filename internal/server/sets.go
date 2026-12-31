package server

import (
	"errors"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/dp9v/erastack-game/internal/cardset"
	"github.com/dp9v/erastack-game/internal/limits"
	"github.com/dp9v/erastack-game/internal/store"
)

// receive validates the ZIP in the request body and returns the set with a
// directory of its images. The caller moves or removes the directory, and then
// calls done, which gives up the disk space reserved for it.
func (s *Server) receive(w http.ResponseWriter, r *http.Request) (set *cardset.Set, dir string, done func(), err error) {
	if err := s.limiter.use(limits.Upload, s.ip(r)); err != nil {
		return nil, "", nil, err
	}
	select {
	case s.uploads <- struct{}{}:
		defer func() { <-s.uploads }()
	default:
		return nil, "", nil, &apiError{503, "busy"}
	}
	release, err := s.reserveDisk()
	if err != nil {
		return nil, "", nil, err
	}
	defer func() {
		if err != nil {
			release()
		}
	}()
	// Uploads need longer than the server's usual read timeout.
	http.NewResponseController(w).SetReadDeadline(time.Now().Add(10 * time.Minute))
	tmp := filepath.Join(s.cfg.DataDir, "tmp")
	f, err := os.CreateTemp(tmp, "zip")
	if err != nil {
		return nil, "", nil, err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	size, err := io.Copy(f, http.MaxBytesReader(w, r.Body, s.cfg.Limits.ZipBytes))
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		return nil, "", nil, &apiError{413, "zip_too_large"}
	}
	if err != nil {
		return nil, "", nil, errBadRequest // the visitor went away
	}
	dir, err = os.MkdirTemp(tmp, "set")
	if err != nil {
		return nil, "", nil, err
	}
	set, err = cardset.Import(f, size, dir, s.cfg.Limits)
	if err != nil {
		os.RemoveAll(dir)
		return nil, "", nil, err
	}
	return set, dir, release, nil
}

// reserveDisk sets aside the most that one upload can take, or fails when the
// stored files and the other reservations leave no room for it.
func (s *Server) reserveDisk() (release func(), err error) {
	// Holding the lock while counting keeps an upload from being stored and
	// released halfway through, which would leave it out of both sums.
	s.diskMu.Lock()
	defer s.diskMu.Unlock()
	var used int64
	tmp := filepath.Join(s.cfg.DataDir, "tmp")
	err = filepath.WalkDir(s.cfg.DataDir, func(path string, d fs.DirEntry, err error) error {
		if path == tmp {
			return fs.SkipDir // uploads in progress, covered by their reservations
		}
		if err != nil || d.IsDir() {
			return nil // it may have just been deleted
		}
		if info, err := d.Info(); err == nil {
			used += info.Size()
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	size := s.cfg.Limits.UnpackedBytes
	if used+s.reserved+size > s.cfg.Limits.UploadDisk {
		return nil, errServerFull
	}
	s.reserved += size
	return func() {
		s.diskMu.Lock()
		defer s.diskMu.Unlock()
		s.reserved -= size
	}, nil
}

func (s *Server) publicSets(w http.ResponseWriter, _ *http.Request) error {
	list, err := s.store.PublicSets()
	if err != nil {
		return err
	}
	for _, i := range list { // the review is between owner and administrator
		i.Pending, i.PendingNewest, i.Rejected, i.RejectReason = false, false, false, ""
	}
	return send(w, list)
}

func (s *Server) mySets(w http.ResponseWriter, _ *http.Request, u *store.User) error {
	list, err := s.store.UserSets(u.ID)
	if err != nil {
		return err
	}
	return send(w, list)
}

func (s *Server) createSet(w http.ResponseWriter, r *http.Request, u *store.User) error {
	set, dir, done, err := s.receive(w, r)
	if err != nil {
		return err
	}
	defer done()
	defer os.RemoveAll(dir)
	id, err := s.store.CreateSet(u.ID, set, dir, time.Now())
	if err != nil {
		return err
	}
	return send(w, map[string]string{"id": id})
}

// owned finds a set the user may see. Others get "not found".
func (s *Server) owned(id string, u *store.User, adminToo bool) (*store.SetInfo, error) {
	set, err := s.store.Set(id, store.Current)
	if err != nil {
		return nil, err
	}
	if set.OwnerID != u.ID && !(adminToo && u.Admin) {
		return nil, store.ErrNotFound
	}
	return set, nil
}

func (s *Server) updateSet(w http.ResponseWriter, r *http.Request, u *store.User) error {
	old, err := s.owned(r.PathValue("id"), u, false)
	if err != nil {
		return err
	}
	set, dir, done, err := s.receive(w, r)
	if err != nil {
		return err
	}
	defer done()
	defer os.RemoveAll(dir)
	if err := s.store.UpdateSet(old.ID, set, dir, time.Now()); err != nil {
		return err
	}
	return send(w, map[string]string{"id": old.ID})
}

func (s *Server) deleteSet(w http.ResponseWriter, r *http.Request, u *store.User) error {
	set, err := s.owned(r.PathValue("id"), u, true)
	if err != nil {
		return err
	}
	err = s.store.DeleteSet(set.ID)
	if set.OwnerID != u.ID {
		err = logAdmin(u, err, "set deleted", "set", set.ID, "title", set.Name())
	}
	return reply(w, err)
}

func (s *Server) publishSet(w http.ResponseWriter, r *http.Request, u *store.User) error {
	set, err := s.owned(r.PathValue("id"), u, false)
	if err != nil {
		return err
	}
	return reply(w, s.store.Publish(set.ID))
}

// downloadSet is for the owner, and for the administrator to review.
func (s *Server) downloadSet(w http.ResponseWriter, r *http.Request, u *store.User) error {
	info, err := s.owned(r.PathValue("id"), u, true)
	if err != nil {
		return err
	}
	if r.FormValue("version") == "review" {
		if info, err = s.store.Set(info.ID, store.Review); err != nil {
			return err
		}
	}
	set, dir, err := s.store.Load(info.VersionID)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": info.Name() + ".zip"}))
	return cardset.Export(w, set, dir)
}
