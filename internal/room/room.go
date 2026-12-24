// Package room runs rooms and their games. Everything is in memory: a restart
// ends the games in progress.
package room

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/dp9v/erastack-game/internal/cardset"
	"github.com/dp9v/erastack-game/internal/game"
	"github.com/dp9v/erastack-game/internal/limits"
)

var (
	ErrNotFound      = errors.New("room_not_found")
	ErrFull          = errors.New("room_full")
	ErrStarted       = errors.New("already_started")
	ErrNotStarted    = errors.New("not_started")
	ErrNameTaken     = errors.New("name_taken")
	ErrBadName       = errors.New("bad_name")
	ErrBadOptions    = errors.New("bad_options")
	ErrNotHost       = errors.New("not_host")
	ErrNotReady      = errors.New("not_ready")
	ErrConnected     = errors.New("player_connected")
	ErrTooManyRooms  = errors.New("too_many_rooms")
	ErrUnknownAction = errors.New("unknown_action")
)

type member struct {
	id, name, token string
	ready           bool
	conns           int
}

type Room struct {
	mu  sync.Mutex
	lim limits.Limits

	code      string
	ip        string
	hostToken string
	hostID    string // the host's player, or "" if they only host
	public    bool
	closesAt  time.Time
	closed    bool

	set       *cardset.Set
	dir       string            // holds the images, deleted with the room
	images    map[string]string // random name -> file name
	maxPlayer int
	perPlayer int

	members  []*member
	names    map[string]string // player ID -> name, kept after leaving for the log
	game     *game.Game
	watchers map[*Watcher]struct{}
}

type Options struct {
	Public         bool   `json:"public"`
	MaxPlayers     int    `json:"maxPlayers"`
	CardsPerPlayer int    `json:"cardsPerPlayer"`
	Name           string `json:"name"` // the host's player name, or "" to only host
}

// Check validates the options against the number of cards in the set.
func (o *Options) Check(cards int, lim limits.Limits) error {
	if o.MaxPlayers < game.MinPlayers || o.MaxPlayers > lim.Players ||
		o.CardsPerPlayer < 1 || o.CardsPerPlayer > lim.CardsPerHand {
		return ErrBadOptions
	}
	if o.MaxPlayers*o.CardsPerPlayer+1 > cards {
		return game.ErrNotEnoughCards
	}
	if o.Name != "" {
		if _, err := cleanName(o.Name); err != nil {
			return err
		}
	}
	return nil
}

func cleanName(s string) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" || utf8.RuneCountInString(s) > 20 || !utf8.ValidString(s) {
		return "", ErrBadName
	}
	return s, nil
}

func newRoom(code string, o Options, set *cardset.Set, dir, ip string, now time.Time, lim limits.Limits) *Room {
	r := &Room{
		lim: lim, code: code, ip: ip, hostToken: rand.Text(), public: o.Public,
		closesAt: now.Add(lim.RoomTTL), set: set, dir: dir, images: map[string]string{},
		maxPlayer: o.MaxPlayers, perPlayer: o.CardsPerPlayer,
		names: map[string]string{}, watchers: map[*Watcher]struct{}{},
	}
	// Cards may share a picture. Each file gets one random name.
	random := map[string]string{}
	for i := range set.Cards {
		c := &set.Cards[i]
		if c.Image == "" {
			continue
		}
		if random[c.Image] == "" {
			random[c.Image] = rand.Text()
			r.images[random[c.Image]] = c.Image
		}
		c.Image = random[c.Image]
	}
	return r
}

// Image returns the path of a card picture by its random name.
func (r *Room) Image(name string) (string, bool) {
	file, ok := r.images[name]
	return filepath.Join(r.dir, file), ok
}

func (r *Room) join(name string) (*member, error) {
	name, err := cleanName(name)
	if err != nil {
		return nil, err
	}
	if r.closed {
		return nil, ErrNotFound
	}
	if r.game != nil {
		return nil, ErrStarted
	}
	if len(r.members) >= r.maxPlayer {
		return nil, ErrFull
	}
	for _, m := range r.members {
		if strings.EqualFold(m.name, name) {
			return nil, ErrNameTaken
		}
	}
	m := &member{id: rand.Text()[:10], name: name, token: rand.Text()}
	r.members = append(r.members, m)
	r.names[m.id] = name
	return m, nil
}

// Join adds a player in the lobby and returns their secret token.
func (r *Room) Join(name string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	m, err := r.join(name)
	if err != nil {
		return "", err
	}
	r.notify()
	return m.token, nil
}

func (r *Room) member(id string) *member {
	for _, m := range r.members {
		if m.id == id {
			return m
		}
	}
	return nil
}

func same(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

// Watcher is one open connection.
type Watcher struct {
	room     *Room
	memberID string
	host     bool
	changed  chan struct{} // holds at most one pending update
}

const maxConnsPerPlayer = 5

// Watch opens a connection. Without a valid player token it is a viewer.
func (r *Room) Watch(playerToken, hostToken string) (*Watcher, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil, ErrNotFound
	}
	w := &Watcher{room: r, host: same(hostToken, r.hostToken), changed: make(chan struct{}, 1)}
	for _, m := range r.members {
		if same(playerToken, m.token) {
			if m.conns >= maxConnsPerPlayer {
				return nil, ErrFull
			}
			m.conns++
			w.memberID = m.id
		}
	}
	if w.memberID == "" && !w.host && r.viewers() >= r.lim.Viewers {
		return nil, ErrFull
	}
	r.watchers[w] = struct{}{}
	r.notify()
	return w, nil
}

func (r *Room) viewers() (n int) {
	for w := range r.watchers {
		if !w.host && r.member(w.memberID) == nil {
			n++
		}
	}
	return n
}

func (w *Watcher) Close() {
	r := w.room
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.watchers, w)
	if m := r.member(w.memberID); m != nil {
		m.conns--
	}
	r.notify()
}

func (r *Room) notify() {
	for w := range r.watchers {
		select {
		case w.changed <- struct{}{}:
		default:
		}
	}
}

func (r *Room) close() {
	r.mu.Lock()
	r.closed = true
	r.notify()
	r.mu.Unlock()
	os.RemoveAll(r.dir)
}

type Action struct {
	Type     string `json:"type"`
	CardID   string `json:"cardId"`
	Slot     int    `json:"slot"`
	PlayerID string `json:"playerId"`
	On       bool   `json:"on"`
}

func (w *Watcher) Do(a Action) error {
	r := w.room
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return ErrNotFound
	}
	if err := r.do(w, a); err != nil {
		return err
	}
	r.notify()
	return nil
}

func (r *Room) do(w *Watcher, a Action) error {
	switch a.Type {
	case "ready":
		m := r.member(w.memberID)
		if m == nil {
			return game.ErrUnknownPlayer
		}
		if r.game != nil {
			return ErrStarted
		}
		m.ready = a.On
		return nil
	case "leave":
		if r.game != nil {
			return ErrStarted
		}
		return r.remove(w.memberID)
	case "place":
		if r.game == nil {
			return ErrNotStarted
		}
		return r.game.Place(w.memberID, a.CardID, a.Slot)
	}

	if !w.host {
		return ErrNotHost
	}
	switch a.Type {
	case "remove":
		return r.remove(a.PlayerID)
	case "start":
		return r.start()
	}
	if r.game == nil {
		return ErrNotStarted
	}
	switch a.Type {
	case "again":
		if !r.game.Finished {
			return ErrStarted
		}
		r.game = nil
		for _, m := range r.members {
			m.ready = false
		}
	case "pause":
		r.game.Paused = a.On && !r.game.Finished
	case "skip":
		if m := r.member(a.PlayerID); m != nil && m.conns > 0 {
			return ErrConnected
		}
		return r.game.Skip(a.PlayerID)
	default:
		return ErrUnknownAction
	}
	return nil
}

func (r *Room) remove(id string) error {
	if r.member(id) == nil {
		return game.ErrUnknownPlayer
	}
	if r.game != nil && !r.game.Finished {
		if err := r.game.Remove(id); err != nil {
			return err
		}
	}
	r.members = slices.DeleteFunc(r.members, func(m *member) bool { return m.id == id })
	if r.hostID == id {
		r.hostID = ""
	}
	return nil
}

func (r *Room) start() error {
	if r.game != nil {
		return ErrStarted
	}
	var ids []string
	for _, m := range r.members {
		if !m.ready && m.id != r.hostID {
			return ErrNotReady
		}
		ids = append(ids, m.id)
	}
	cards := make([]game.Card, len(r.set.Cards))
	for i, c := range r.set.Cards {
		cards[i] = game.Card{ID: rand.Text()[:10], Text: c.Text, Date: c.Date, Image: c.Image}
	}
	g, err := game.New(cards, ids, r.perPlayer)
	if err != nil {
		return err
	}
	r.game = g
	return nil
}
