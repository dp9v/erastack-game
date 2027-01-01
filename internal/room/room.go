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
	ErrPlayerOffline = errors.New("player_offline")
	ErrInUse         = errors.New("room_in_use")
	ErrRemoved       = errors.New("removed_from_room")
)

type member struct {
	id, name, token string
	ready           bool
	conns           int
	browser         string // names the browser, or "" if it sent none
}

type Room struct {
	mu  sync.Mutex
	lim limits.Limits

	code string
	ip   string
	// Control starts with whoever holds hostToken, the creator's browser. Once
	// handed over it belongs to the player hostID, and the token gives nothing.
	hostToken string
	hostID    string // the host's player, or "" if the creator only hosts
	handed    bool
	hostAway  time.Time // since when no connection has control, or zero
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
	banned   map[string]bool // browsers of the players the host removed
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
		closesAt: now.Add(lim.RoomTTL), hostAway: now, set: set, dir: dir, images: map[string]string{},
		maxPlayer: o.MaxPlayers, perPlayer: o.CardsPerPlayer,
		names: map[string]string{}, banned: map[string]bool{}, watchers: map[*Watcher]struct{}{},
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

// Browser IDs are kept in memory, so longer ones are ignored.
const maxBrowserID = 64

func (m *member) seenFrom(browser string) {
	if browser != "" && len(browser) <= maxBrowserID {
		m.browser = browser
	}
}

// Join adds a player in the lobby and returns their secret token. A browser
// whose player the host removed is refused.
func (r *Room) Join(name, browser string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.banned[browser] {
		return "", ErrRemoved
	}
	m, err := r.join(name)
	if err != nil {
		return "", err
	}
	m.seenFrom(browser)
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
	creator  bool          // holds hostToken
	changed  chan struct{} // holds at most one pending update
}

const maxConnsPerPlayer = 5

// Watch opens a connection. Without a valid player token it is a viewer.
func (r *Room) Watch(playerToken, hostToken, browser string) (*Watcher, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil, ErrNotFound
	}
	w := &Watcher{room: r, creator: same(hostToken, r.hostToken), changed: make(chan struct{}, 1)}
	for _, m := range r.members {
		if same(playerToken, m.token) {
			if m.conns >= maxConnsPerPlayer {
				return nil, ErrFull
			}
			m.conns++
			m.seenFrom(browser) // the creator's seat was not taken with Join
			w.memberID = m.id
		}
	}
	if w.memberID == "" && !w.creator && r.viewers() >= r.lim.Viewers {
		return nil, ErrFull
	}
	r.watchers[w] = struct{}{}
	r.trackHost()
	r.notify()
	return w, nil
}

func (r *Room) viewers() (n int) {
	for w := range r.watchers {
		if !r.isHost(w) && r.member(w.memberID) == nil {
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
	r.trackHost()
	r.notify()
}

func (r *Room) isHost(w *Watcher) bool {
	if r.handed {
		return w.memberID != "" && w.memberID == r.hostID
	}
	return w.creator
}

// trackHost notes when the last connection with control goes, and forgets it
// when one comes back.
func (r *Room) trackHost() {
	for w := range r.watchers {
		if r.isHost(w) {
			r.hostAway = time.Time{}
			return
		}
	}
	if r.hostAway.IsZero() {
		r.hostAway = time.Now()
	}
}

func (r *Room) giveHost(id string) {
	r.hostID, r.handed = id, true
	r.trackHost()
}

// nextHost is the connected player who joined first, or nil.
func (r *Room) nextHost() *member {
	for _, m := range r.members {
		if m.conns > 0 && m.id != r.hostID {
			return m
		}
	}
	return nil
}

// passOn hands control to another player when the host has been away too long.
// It stays with them when the earlier host comes back.
func (r *Room) passOn(now time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || r.hostAway.IsZero() || now.Sub(r.hostAway) < r.lim.HostAway {
		return
	}
	if m := r.nextHost(); m != nil {
		r.giveHost(m.id)
		r.notify()
	}
}

func (r *Room) notify() {
	for w := range r.watchers {
		select {
		case w.changed <- struct{}{}:
		default:
		}
	}
}

// Connected reports whether anyone has the room open: host, player or viewer.
func (r *Room) Connected() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.watchers) > 0
}

// closeByAdmin stops new connections, unless the room is private and in use.
func (r *Room) closeByAdmin() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.public && len(r.watchers) > 0 {
		return false
	}
	r.closed = true
	return true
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

	if !r.isHost(w) {
		return ErrNotHost
	}
	switch a.Type {
	case "remove":
		m := r.member(a.PlayerID)
		if err := r.remove(a.PlayerID); err != nil {
			return err
		}
		if m.browser != "" && a.PlayerID != w.memberID {
			r.banned[m.browser] = true
		}
		return nil
	case "start":
		return r.start()
	case "handover":
		m := r.member(a.PlayerID)
		if m == nil {
			return game.ErrUnknownPlayer
		}
		if m.conns == 0 {
			return ErrPlayerOffline
		}
		r.giveHost(m.id)
		return nil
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
		if r.handed {
			// Someone must stay in control. With nobody to take it, it goes back
			// to the creator's browser.
			if m := r.nextHost(); m != nil {
				r.hostID = m.id
			} else {
				r.handed = false
			}
		}
		r.trackHost()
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
