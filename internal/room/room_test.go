package room

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dp9v/erastack-game/internal/cardset"
	"github.com/dp9v/erastack-game/internal/game"
	"github.com/dp9v/erastack-game/internal/limits"
)

var now = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func deck(n int) *cardset.Set {
	s := &cardset.Set{Languages: []string{"en"}, Title: cardset.Texts{"en": "T"}}
	for i := range n {
		s.Cards = append(s.Cards, cardset.Card{Text: cardset.Texts{"en": fmt.Sprintf("event%d", i)}, Date: game.Date{Year: int64(7000 + i)}, Image: "0.jpg"})
	}
	return s
}

func manager(t *testing.T) (*Manager, string) {
	t.Helper()
	base := filepath.Join(t.TempDir(), "rooms")
	m, err := NewManager(base, limits.Default())
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(base, "a")
	os.Mkdir(dir, 0o700)
	os.WriteFile(filepath.Join(dir, "0.jpg"), []byte("x"), 0o600)
	return m, dir
}

func watch(t *testing.T, r *Room, player, host string) *Watcher {
	t.Helper()
	w, err := r.Watch(player, host, "")
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func do(t *testing.T, w *Watcher, a Action) {
	t.Helper()
	if err := w.Do(a); err != nil {
		t.Fatalf("%+v: %v", a, err)
	}
}

func refuse(t *testing.T, w *Watcher, a Action, want error) {
	t.Helper()
	if err := w.Do(a); !errors.Is(err, want) {
		t.Errorf("%+v: got %v, want %v", a, err, want)
	}
}

func state(t *testing.T, w *Watcher) *State {
	t.Helper()
	s, ok := w.State()
	if !ok {
		t.Fatal("room closed")
	}
	return s
}

func TestRoomFlow(t *testing.T) {
	m, dir := manager(t)
	tok, err := m.Create(Options{MaxPlayers: 2, CardsPerPlayer: 1, Name: "Ann"}, deck(3), dir, "ip", now)
	if err != nil {
		t.Fatal(err)
	}
	r, _ := m.Get(strings.ToLower(tok.Code))
	if _, err := r.Join("ANN", ""); !errors.Is(err, ErrNameTaken) {
		t.Errorf("got %v", err)
	}
	bobToken, err := r.Join(" Bob ", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Join("Cid", ""); !errors.Is(err, ErrFull) {
		t.Errorf("got %v", err)
	}
	ann, bob, viewer := watch(t, r, tok.Player, tok.Host), watch(t, r, bobToken, ""), watch(t, r, "nope", "")

	refuse(t, bob, Action{Type: "start"}, ErrNotHost)
	refuse(t, viewer, Action{Type: "remove", PlayerID: bob.memberID}, ErrNotHost)
	refuse(t, ann, Action{Type: "start"}, ErrNotReady)
	do(t, bob, Action{Type: "ready", On: true})
	do(t, ann, Action{Type: "start"})
	if _, err := r.Join("Cid", ""); !errors.Is(err, ErrStarted) {
		t.Errorf("got %v", err)
	}

	// No date of a hidden card may reach anyone.
	for _, w := range []*Watcher{ann, bob, viewer} {
		s := state(t, w)
		raw, _ := json.Marshal(s)
		if n := strings.Count(string(raw), `"year"`); n != 1 {
			t.Errorf("%d dates sent, only the open card's is allowed: %s", n, raw)
		}
		if want := map[bool]int{true: 0, false: 1}[w == viewer]; len(s.Hand) != want {
			t.Errorf("hand of %d", len(s.Hand))
		}
	}

	refuse(t, viewer, Action{Type: "place"}, game.ErrNotYourTurn)
	do(t, ann, Action{Type: "pause", On: true})
	current, other := ann, bob
	if state(t, ann).Turn == bob.memberID {
		current, other = bob, ann
	}
	place := func(w *Watcher) Action { return Action{Type: "place", CardID: state(t, w).Hand[0].ID} }
	refuse(t, current, place(current), game.ErrPaused)
	do(t, ann, Action{Type: "pause"})
	refuse(t, ann, Action{Type: "skip", PlayerID: current.memberID}, ErrConnected)
	do(t, current, place(current))
	do(t, other, place(other))
	if s := state(t, viewer); s.Phase != Finished || len(s.Winners) == 0 || len(s.Moves) != 2 {
		t.Errorf("got %+v", s)
	}
	do(t, ann, Action{Type: "again"})
	if s := state(t, bob); s.Phase != Lobby || s.List[1].Ready {
		t.Errorf("got %+v", s)
	}
}

func TestDisconnectSkipAndReconnect(t *testing.T) {
	m, dir := manager(t)
	tok, _ := m.Create(Options{MaxPlayers: 2, CardsPerPlayer: 2}, deck(9), dir, "ip", now)
	r, _ := m.Get(tok.Code)
	a, _ := r.Join("A", "")
	b, _ := r.Join("B", "")
	host := watch(t, r, "", tok.Host)
	tokens := map[string]string{}
	players := map[string]*Watcher{}
	for _, k := range []string{a, b} {
		w := watch(t, r, k, "")
		do(t, w, Action{Type: "ready", On: true})
		players[w.memberID], tokens[w.memberID] = w, k
	}
	do(t, host, Action{Type: "start"})
	turn := state(t, host).Turn
	before := state(t, players[turn]).Hand
	players[turn].Close()
	do(t, host, Action{Type: "skip", PlayerID: turn})
	if state(t, host).Turn == turn {
		t.Error("the turn must pass on")
	}
	back := watch(t, r, tokens[turn], "")
	if s := state(t, back); s.You != turn || fmt.Sprint(s.Hand) != fmt.Sprint(before) {
		t.Error("a reconnect must restore the hand")
	}
	do(t, host, Action{Type: "remove", PlayerID: turn})
	if s := state(t, back); s.You != "" || len(s.Hand) != 0 || len(s.List) != 1 {
		t.Errorf("a removed player must become a viewer: %+v", s)
	}
}

func TestExpiryAndExtension(t *testing.T) {
	m, dir := manager(t)
	tok, _ := m.Create(Options{MaxPlayers: 2, CardsPerPlayer: 1, Public: true}, deck(3), dir, "ip", now)
	r, _ := m.Get(tok.Code)
	w := watch(t, r, "", "")
	if m.Expire(now.Add(3*time.Hour-time.Second)) != 0 {
		t.Error("closed too early")
	}
	if err := m.Extend(tok.Code); err != nil {
		t.Fatal(err)
	}
	if m.Expire(now.Add(5*time.Hour)) != 0 || len(m.Public()) != 1 {
		t.Error("the extension was ignored")
	}
	if m.Expire(now.Add(6*time.Hour)) != 1 {
		t.Error("not closed")
	}
	if _, err := m.Get(tok.Code); !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v", err)
	}
	if _, ok := w.State(); ok {
		t.Error("open connections must learn about it")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Error("the images must be deleted")
	}
}

func TestCreateLimits(t *testing.T) {
	m, dir := manager(t)
	m.lim.RoomsPerIP = 1
	ok := Options{MaxPlayers: 2, CardsPerPlayer: 1}
	for _, o := range []Options{{MaxPlayers: 1, CardsPerPlayer: 1}, {MaxPlayers: 99, CardsPerPlayer: 1}, {MaxPlayers: 2}, {MaxPlayers: 2, CardsPerPlayer: 2}} {
		if _, err := m.Create(o, deck(4), dir, "ip", now); err == nil {
			t.Errorf("%+v accepted", o)
		}
	}
	if _, err := m.Create(ok, deck(3), dir, "ip", now); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Create(ok, deck(3), dir, "ip", now); !errors.Is(err, ErrTooManyRooms) {
		t.Errorf("got %v", err)
	}
	if _, err := m.Create(ok, deck(3), dir, "other", now); err != nil {
		t.Errorf("got %v", err)
	}
	if len(m.Public()) != 0 {
		t.Error("private rooms must not be listed")
	}
}

func TestHandOver(t *testing.T) {
	m, dir := manager(t)
	tok, _ := m.Create(Options{MaxPlayers: 3, CardsPerPlayer: 1, Name: "Ann"}, deck(9), dir, "ip", now)
	r, _ := m.Get(tok.Code)
	bobToken, _ := r.Join("Bob", "")
	cidToken, _ := r.Join("Cid", "")
	ann, bob := watch(t, r, tok.Player, tok.Host), watch(t, r, bobToken, "")

	refuse(t, bob, Action{Type: "handover", PlayerID: bob.memberID}, ErrNotHost)
	refuse(t, ann, Action{Type: "handover", PlayerID: "nobody"}, game.ErrUnknownPlayer)
	refuse(t, ann, Action{Type: "handover", PlayerID: r.members[2].id}, ErrPlayerOffline)
	do(t, ann, Action{Type: "handover", PlayerID: bob.memberID})
	if !state(t, bob).IsHost || state(t, ann).IsHost || !state(t, ann).List[1].Host {
		t.Error("control must move to Bob")
	}
	// The creator's secret gives nothing any more.
	refuse(t, watch(t, r, "", tok.Host), Action{Type: "start"}, ErrNotHost)

	// Now the earlier host has to be ready, and can get control back.
	cid := watch(t, r, cidToken, "")
	do(t, cid, Action{Type: "ready", On: true})
	refuse(t, bob, Action{Type: "start"}, ErrNotReady)
	do(t, bob, Action{Type: "handover", PlayerID: ann.memberID})
	if !state(t, ann).IsHost {
		t.Error("control must move back")
	}

	// A host who leaves passes it to whoever joined first.
	do(t, ann, Action{Type: "handover", PlayerID: bob.memberID})
	do(t, bob, Action{Type: "leave"})
	if !state(t, ann).IsHost {
		t.Error("Ann joined first")
	}
}

func TestPassOnWhenHostIsAway(t *testing.T) {
	m, dir := manager(t)
	tok, _ := m.Create(Options{MaxPlayers: 3, CardsPerPlayer: 1}, deck(9), dir, "ip", time.Now())
	r, _ := m.Get(tok.Code)
	aToken, _ := r.Join("A", "")
	bToken, _ := r.Join("B", "")
	host := watch(t, r, "", tok.Host)
	a, b := watch(t, r, aToken, ""), watch(t, r, bToken, "")
	later := func(d time.Duration) { m.PassOn(time.Now().Add(d)) }

	later(time.Hour)
	if !state(t, host).IsHost {
		t.Fatal("a connected host keeps control")
	}
	host.Close()
	later(time.Minute)
	if state(t, a).IsHost {
		t.Fatal("too early")
	}
	// Coming back starts the wait again.
	host = watch(t, r, "", tok.Host)
	later(time.Hour)
	host.Close()
	later(2 * time.Minute)
	if !state(t, a).IsHost || state(t, b).IsHost {
		t.Fatal("A joined first")
	}
	if back := watch(t, r, "", tok.Host); state(t, back).IsHost {
		t.Error("control stays with the new host")
	}

	// Offline players are passed over, and with nobody there it waits.
	a.Close()
	b.Close()
	later(time.Hour)
	b = watch(t, r, bToken, "")
	later(time.Hour)
	if !state(t, b).IsHost {
		t.Error("B is the only one connected")
	}
}

func TestRemovedPlayerCannotReturn(t *testing.T) {
	m, dir := manager(t)
	tok, err := m.Create(Options{MaxPlayers: 3, CardsPerPlayer: 1, Name: "Ann"}, deck(4), dir, "ip", now)
	if err != nil {
		t.Fatal(err)
	}
	r, _ := m.Get(tok.Code)
	ann := watch(t, r, tok.Player, tok.Host)
	bobToken, _ := r.Join("Bob", "bob-browser")
	cidToken, _ := r.Join("Cid", "cid-browser")
	bob, cid := watch(t, r, bobToken, ""), watch(t, r, cidToken, "")

	do(t, ann, Action{Type: "remove", PlayerID: state(t, bob).You})
	if _, err := r.Join("Robert", "bob-browser"); !errors.Is(err, ErrRemoved) {
		t.Errorf("got %v", err)
	}
	// Leaving by oneself bans nobody.
	do(t, cid, Action{Type: "leave"})
	if _, err := r.Join("Cid", "cid-browser"); err != nil {
		t.Error(err)
	}

	// The creator's seat learns its browser when it connects.
	annAgain, err := r.Watch(tok.Player, tok.Host, "ann-browser")
	if err != nil {
		t.Fatal(err)
	}
	dee, _ := r.Join("Dee", "")
	do(t, ann, Action{Type: "handover", PlayerID: state(t, watch(t, r, dee, "")).You})
	do(t, watch(t, r, dee, ""), Action{Type: "remove", PlayerID: state(t, annAgain).You})
	if _, err := r.Join("Ann", "ann-browser"); !errors.Is(err, ErrRemoved) {
		t.Errorf("got %v", err)
	}
}

func TestAdminClosesPublicRoomInUse(t *testing.T) {
	m, dir := manager(t)
	tok, err := m.Create(Options{Public: true, MaxPlayers: 2, CardsPerPlayer: 1}, deck(3), dir, "ip", now)
	if err != nil {
		t.Fatal(err)
	}
	r, _ := m.Get(tok.Code)
	viewer := watch(t, r, "", "")
	if err := m.Delete(tok.Code); err != nil {
		t.Fatal(err)
	}
	if _, ok := viewer.State(); ok {
		t.Error("the room is still open")
	}
}
