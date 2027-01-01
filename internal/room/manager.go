package room

import (
	"cmp"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/dp9v/erastack-game/internal/cardset"
	"github.com/dp9v/erastack-game/internal/limits"
)

type Manager struct {
	mu    sync.Mutex
	rooms map[string]*Room
	lim   limits.Limits
}

// NewManager deletes what earlier rooms left in dir.
func NewManager(dir string, lim limits.Limits) (*Manager, error) {
	if err := os.RemoveAll(dir); err != nil {
		return nil, err
	}
	return &Manager{rooms: map[string]*Room{}, lim: lim}, os.MkdirAll(dir, 0o700)
}

// No 0/O, 1/I/L or U, which are easy to misread or mishear.
const alphabet = "23456789ABCDEFGHJKMNPQRSTVWXYZ"

func newCode() string {
	b := make([]byte, 0, 6)
	for len(b) < 6 {
		var one [1]byte
		rand.Read(one[:])
		if int(one[0]) < 256/len(alphabet)*len(alphabet) {
			b = append(b, alphabet[int(one[0])%len(alphabet)])
		}
	}
	return string(b)
}

// Tokens identify the creator's browser. Player is "" if they only host.
type Tokens struct {
	Code   string `json:"code"`
	Host   string `json:"hostToken"`
	Player string `json:"playerToken,omitempty"`
}

// Create opens a room and takes over dir with the set's images. On error the
// caller still owns dir.
func (m *Manager) Create(o Options, set *cardset.Set, dir, ip string, now time.Time) (*Tokens, error) {
	if err := o.Check(len(set.Cards), m.lim); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.capacity(ip); err != nil {
		return nil, err
	}
	code := newCode()
	for m.rooms[code] != nil {
		code = newCode()
	}
	r := newRoom(code, o, set, dir, ip, now, m.lim)
	t := &Tokens{Code: code, Host: r.hostToken}
	if o.Name != "" {
		p, err := r.join(o.Name)
		if err != nil {
			return nil, err
		}
		r.hostID, t.Player = p.id, p.token
	}
	m.rooms[code] = r
	return t, nil
}

// Capacity reports whether this address may open another room. It is checked
// before an upload is processed, and again by Create.
func (m *Manager) Capacity(ip string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.capacity(ip)
}

func (m *Manager) capacity(ip string) error {
	n := 0
	for _, r := range m.rooms {
		if r.ip == ip {
			n++
		}
	}
	if len(m.rooms) >= m.lim.Rooms || n >= m.lim.RoomsPerIP {
		return ErrTooManyRooms
	}
	return nil
}

func (m *Manager) Get(code string) (*Room, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r := m.rooms[strings.ToUpper(code)]; r != nil {
		return r, nil
	}
	return nil, ErrNotFound
}

func (m *Manager) all() []*Room {
	m.mu.Lock()
	defer m.mu.Unlock()
	list := make([]*Room, 0, len(m.rooms))
	for _, r := range m.rooms {
		list = append(list, r)
	}
	return list
}

func (m *Manager) list(keep func(Summary) bool) []Summary {
	out := []Summary{}
	for _, r := range m.all() {
		if s := r.Summary(); keep(s) {
			out = append(out, s)
		}
	}
	slices.SortFunc(out, func(a, b Summary) int {
		if (a.Phase == Lobby) != (b.Phase == Lobby) {
			if a.Phase == Lobby {
				return -1
			}
			return 1
		}
		return cmp.Or(b.ClosesAt.Compare(a.ClosesAt), cmp.Compare(a.Code, b.Code))
	})
	return out
}

// Public lists the open rooms, those still waiting for players first.
func (m *Manager) Public() []Summary { return m.list(func(s Summary) bool { return s.Public }) }

// All is for the administrator.
func (m *Manager) All() []Summary { return m.list(func(Summary) bool { return true }) }

// Extend adds one extension to the closing time.
func (m *Manager) Extend(code string) error {
	r, err := m.Get(code)
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return ErrNotFound
	}
	r.closesAt = r.closesAt.Add(m.lim.RoomExtension)
	r.notify()
	return nil
}

// Delete closes a room at once. A private room is kept while someone is
// connected to it; a public one is open to strangers, so it can always be closed.
func (m *Manager) Delete(code string) error {
	r, err := m.Get(code)
	if err != nil {
		return err
	}
	if !r.closeByAdmin() {
		return ErrInUse
	}
	m.remove(r)
	return nil
}

func (m *Manager) remove(r *Room) {
	m.mu.Lock()
	delete(m.rooms, r.code)
	m.mu.Unlock()
	r.close()
}

// Expire deletes rooms past their closing time, whatever they are doing.
func (m *Manager) Expire(now time.Time) int {
	n := 0
	for _, r := range m.all() {
		if now.Before(r.Summary().ClosesAt) {
			continue
		}
		m.remove(r)
		n++
	}
	return n
}

// PassOn moves control of rooms whose host has been away too long.
func (m *Manager) PassOn(now time.Time) {
	for _, r := range m.all() {
		r.passOn(now)
	}
}

// LinkImages gives a room its own names for a saved set's images, so the game
// survives if the set is changed or removed meanwhile.
func LinkImages(from, to string) error {
	entries, err := os.ReadDir(from)
	if err != nil {
		return err
	}
	for _, e := range entries {
		err = errors.Join(err, os.Link(filepath.Join(from, e.Name()), filepath.Join(to, e.Name())))
	}
	return err
}
