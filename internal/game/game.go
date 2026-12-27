package game

import (
	"errors"
	"math/rand/v2"
	"slices"
)

type Card struct {
	ID    string
	Text  map[string]string // by language
	Date  Date
	Image string
}

type Player struct {
	ID   string
	Hand []Card
	// Owed counts replacement cards the empty deck could not supply. They still
	// count as cards in hand, so a wrong last card cannot win the game.
	Owed int
}

// Cards is the number of cards the player still has to get rid of.
func (p *Player) Cards() int { return len(p.Hand) + p.Owed }

// Move is a placement that has been judged.
type Move struct {
	PlayerID string
	Card     Card
	Correct  bool
	Slot     int // where the player put it
	// Index is the card's place on the timeline if correct. Otherwise it is the
	// slot where it belonged.
	Index int
}

type Game struct {
	Timeline []Card
	Players  []*Player // in turn order
	Moves    []Move
	Paused   bool
	Finished bool
	Winners  []string

	deck      []Card
	turn      int
	deckShort bool
}

var (
	ErrNotEnoughCards   = errors.New("not_enough_cards")
	ErrNotEnoughPlayers = errors.New("not_enough_players")
	ErrNotYourTurn      = errors.New("not_your_turn")
	ErrUnknownCard      = errors.New("unknown_card")
	ErrBadSlot          = errors.New("bad_slot")
	ErrFinished         = errors.New("game_finished")
	ErrPaused           = errors.New("game_paused")
	ErrUnknownPlayer    = errors.New("unknown_player")
)

const MinPlayers = 2

// New shuffles the cards and the turn order, deals, and opens the first card.
func New(cards []Card, playerIDs []string, perPlayer int) (*Game, error) {
	if len(playerIDs) < MinPlayers {
		return nil, ErrNotEnoughPlayers
	}
	if perPlayer < 1 || len(cards) < len(playerIDs)*perPlayer+1 {
		return nil, ErrNotEnoughCards
	}
	deck, order := slices.Clone(cards), slices.Clone(playerIDs)
	rand.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	rand.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	return deal(deck, order, perPlayer), nil
}

func deal(deck []Card, order []string, perPlayer int) *Game {
	g := &Game{Timeline: []Card{deck[0]}}
	deck = deck[1:]
	for _, id := range order {
		g.Players = append(g.Players, &Player{ID: id, Hand: slices.Clone(deck[:perPlayer])})
		deck = deck[perPlayer:]
	}
	g.deck = deck
	return g
}

func (g *Game) DeckSize() int { return len(g.deck) }

// Current is the ID of the player whose turn it is, or "" once finished.
func (g *Game) Current() string {
	if g.Finished {
		return ""
	}
	return g.Players[g.turn].ID
}

func (g *Game) Player(id string) *Player {
	for _, p := range g.Players {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func (g *Game) ready() error {
	if g.Finished {
		return ErrFinished
	}
	if g.Paused {
		return ErrPaused
	}
	return nil
}

func (g *Game) Place(playerID, cardID string, slot int) error {
	if err := g.ready(); err != nil {
		return err
	}
	if g.Current() != playerID {
		return ErrNotYourTurn
	}
	p := g.Players[g.turn]
	i := slices.IndexFunc(p.Hand, func(c Card) bool { return c.ID == cardID })
	if i < 0 {
		return ErrUnknownCard
	}
	if slot < 0 || slot > len(g.Timeline) {
		return ErrBadSlot
	}
	card := p.Hand[i]
	p.Hand = slices.Delete(p.Hand, i, i+1)
	first, last := SlotRange(g.Timeline, card.Date)
	m := Move{PlayerID: playerID, Card: card, Slot: slot, Index: first}
	if slot >= first && slot <= last {
		m.Correct, m.Index = true, slot
		g.Timeline = slices.Insert(g.Timeline, slot, card)
	} else if len(g.deck) > 0 {
		p.Hand = append(p.Hand, g.deck[0])
		g.deck = g.deck[1:]
	} else {
		p.Owed++
		g.deckShort = true
	}
	g.Moves = append(g.Moves, m)
	g.advance()
	return nil
}

// Skip passes the current player's turn.
func (g *Game) Skip(playerID string) error {
	if err := g.ready(); err != nil {
		return err
	}
	if g.Current() != playerID {
		return ErrNotYourTurn
	}
	g.advance()
	return nil
}

// Remove takes a player and their hand out of the game.
func (g *Game) Remove(playerID string) error {
	if g.Finished {
		return ErrFinished
	}
	i := slices.IndexFunc(g.Players, func(p *Player) bool { return p.ID == playerID })
	if i < 0 {
		return ErrUnknownPlayer
	}
	g.Players = slices.Delete(g.Players, i, i+1)
	if i < g.turn {
		g.turn--
	}
	if g.turn >= len(g.Players) {
		g.endRound()
	}
	return nil
}

func (g *Game) advance() {
	g.turn++
	if g.turn >= len(g.Players) {
		g.endRound()
	}
}

func (g *Game) endRound() {
	g.turn = 0
	if len(g.Players) == 0 {
		g.Finished = true
		return
	}
	fewest := g.Players[0].Cards()
	for _, p := range g.Players {
		fewest = min(fewest, p.Cards())
	}
	if fewest > 0 && !g.deckShort {
		return
	}
	g.Finished = true
	for _, p := range g.Players {
		if p.Cards() == fewest {
			g.Winners = append(g.Winners, p.ID)
		}
	}
}
