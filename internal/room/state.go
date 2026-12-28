package room

import (
	"time"

	"github.com/dp9v/erastack-game/internal/cardset"
	"github.com/dp9v/erastack-game/internal/game"
)

// Phase of a room, as sent to browsers.
const (
	Lobby    = "lobby"
	Playing  = "playing"
	Finished = "finished"
)

// Summary is what anyone may know about a room.
type Summary struct {
	Code       string        `json:"code"`
	Title      cardset.Texts `json:"title"`
	Languages  []string      `json:"languages"`
	Public     bool          `json:"public"`
	Phase      string        `json:"phase"`
	Players    int           `json:"players"`
	MaxPlayers int           `json:"maxPlayers"`
	PerPlayer  int           `json:"cardsPerPlayer"`
	ClosesAt   time.Time     `json:"closesAt"`
}

type PlayerState struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Host      bool   `json:"host"`
	Ready     bool   `json:"ready"`
	Connected bool   `json:"connected"`
	Cards     int    `json:"cards"`
}

// HandCard has no date: it stays secret until the card is played.
type HandCard struct {
	ID    string        `json:"id"`
	Text  cardset.Texts `json:"text"` // every player picks a language in the browser
	Image string        `json:"image,omitempty"`
}

type OpenCard struct {
	HandCard
	Date game.Date `json:"date"`
}

type MoveState struct {
	Player  string   `json:"player"`
	Card    OpenCard `json:"card"`
	Correct bool     `json:"correct"`
	Index   int      `json:"index"`
}

// State is everything one connection may see.
type State struct {
	Summary
	You       string        `json:"you"` // player ID, or "" for viewers
	IsHost    bool          `json:"isHost"`
	List      []PlayerState `json:"playerList"` // in turn order once playing
	Viewers   int           `json:"viewers"`
	Hand      []HandCard    `json:"hand"`
	Timeline  []OpenCard    `json:"timeline"`
	Moves     []MoveState   `json:"moves"`
	Turn      string        `json:"turn"`
	Deck      int           `json:"deck"`
	Paused    bool          `json:"paused"`
	Winners   []string      `json:"winners"`
	ServerNow time.Time     `json:"now"`
}

func (r *Room) summary() Summary {
	s := Summary{
		Code: r.code, Title: r.set.Title, Languages: r.set.Languages, Public: r.public, Phase: Lobby,
		Players: len(r.members), MaxPlayers: r.maxPlayer, PerPlayer: r.perPlayer, ClosesAt: r.closesAt,
	}
	if r.game != nil {
		s.Phase = Playing
		if r.game.Finished {
			s.Phase = Finished
		}
	}
	return s
}

func (r *Room) Summary() Summary {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.summary()
}

func hidden(c game.Card) HandCard { return HandCard{c.ID, c.Text, c.Image} }
func open(c game.Card) OpenCard   { return OpenCard{hidden(c), c.Date} }

// State returns false once the room is gone.
func (w *Watcher) State() (*State, bool) {
	r := w.room
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil, false
	}
	s := &State{
		Summary: r.summary(), IsHost: r.isHost(w), Viewers: r.viewers(), ServerNow: time.Now(),
		List: []PlayerState{}, Hand: []HandCard{}, Timeline: []OpenCard{}, Moves: []MoveState{}, Winners: []string{},
	}
	if r.member(w.memberID) != nil {
		s.You = w.memberID
	}
	add := func(m *member, cards int) {
		s.List = append(s.List, PlayerState{m.id, m.name, m.id == r.hostID, m.ready, m.conns > 0, cards})
	}
	g := r.game
	if g == nil {
		for _, m := range r.members {
			add(m, 0)
		}
		return s, true
	}
	for _, p := range g.Players {
		// Players removed after the end are still in the result.
		m := r.member(p.ID)
		if m == nil {
			m = &member{id: p.ID, name: r.names[p.ID]}
		}
		add(m, p.Cards())
		if p.ID == s.You {
			for _, c := range p.Hand {
				s.Hand = append(s.Hand, hidden(c))
			}
		}
	}
	for _, c := range g.Timeline {
		s.Timeline = append(s.Timeline, open(c))
	}
	for _, m := range g.Moves {
		s.Moves = append(s.Moves, MoveState{r.names[m.PlayerID], open(m.Card), m.Correct, m.Index})
	}
	s.Turn, s.Deck, s.Paused = g.Current(), g.DeckSize(), g.Paused
	s.Winners = append(s.Winners, g.Winners...)
	return s, true
}
