package game

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

func y(year int64) Date             { return Date{Year: year} }
func ymd(year int64, m, d int) Date { return Date{year, m, d} }
func card(id string, d Date) Card   { return Card{ID: id, Text: map[string]string{"en": id}, Date: d} }
func timeline(dates ...Date) (t []Card) {
	for i, d := range dates {
		t = append(t, card(fmt.Sprint(i), d))
	}
	return t
}

func TestValidate(t *testing.T) {
	good := []Date{y(1969), y(-44), y(-13_800_000_000), ymd(2024, 2, 29), ymd(-44, 3, 15), ymd(1500, 2, 29), {Year: 1969, Month: 7}}
	bad := []Date{y(0), y(10000), ymd(1969, 0, 5), ymd(2023, 2, 29), ymd(1900, 2, 29), ymd(2000, 4, 31), ymd(2000, 13, 1), ymd(2000, -1, 0), ymd(2000, 1, -1)}
	for _, d := range good {
		if d.Validate() != nil {
			t.Errorf("%v should be valid", d)
		}
	}
	for _, d := range bad {
		if d.Validate() == nil {
			t.Errorf("%v should be invalid", d)
		}
	}
}

func TestCompare(t *testing.T) {
	cases := []struct {
		a, b Date
		want int
	}{
		{y(1969), ymd(1969, 7, 20), 0},
		{Date{Year: 1969, Month: 7}, ymd(1969, 7, 20), 0},
		{Date{Year: 1969, Month: 6}, ymd(1969, 7, 20), -1},
		{ymd(1969, 7, 20), ymd(1969, 7, 20), 0},
		{ymd(1969, 7, 21), ymd(1969, 7, 20), 1},
		{y(-500), y(-44), -1},
		{y(-1), y(1), -1},
		{ymd(-44, 3, 15), ymd(-44, 3, 16), -1}, // months still run forward in BC
	}
	for _, c := range cases {
		if got := Compare(c.a, c.b); got != c.want {
			t.Errorf("Compare(%v, %v) = %d, want %d", c.a, c.b, got, c.want)
		}
		if got := Compare(c.b, c.a); got != -c.want {
			t.Errorf("Compare(%v, %v) = %d, want %d", c.b, c.a, got, -c.want)
		}
	}
}

func TestSlotRange(t *testing.T) {
	cases := []struct {
		name        string
		line        []Card
		d           Date
		first, last int
	}{
		{"between", timeline(y(1900), y(2000)), y(1950), 1, 1},
		{"before BC", timeline(y(-44), y(100)), y(-500), 0, 0},
		{"same year either side", timeline(y(1969)), ymd(1969, 7, 20), 0, 1},
		// The neighbours of slot 2 (year-only 1969 and the end) both allow
		// March, but the July card further left does not.
		{"looks past neighbours", timeline(ymd(1969, 7, 20), y(1969)), ymd(1969, 3, 1), 0, 0},
	}
	for _, c := range cases {
		if f, l := SlotRange(c.line, c.d); f != c.first || l != c.last {
			t.Errorf("%s: got %d..%d, want %d..%d", c.name, f, l, c.first, c.last)
		}
	}
}

func TestSlotAlwaysExists(t *testing.T) {
	for range 500 {
		var line []Card
		for range 30 {
			d := Date{Year: 1 + rand.Int64N(3), Month: rand.IntN(4)}
			if d.Month > 0 {
				d.Day = rand.IntN(4)
			}
			first, last := SlotRange(line, d)
			if first > last {
				t.Fatalf("no slot for %v in %v", d, line)
			}
			line = slices.Insert(line, first+rand.IntN(last-first+1), card("x", d))
		}
	}
}

// newGame deals a known deck: the open card, then the hands, then the rest.
func newGame(perPlayer int, players []string, years ...int64) *Game {
	var deck []Card
	for _, v := range years {
		deck = append(deck, card(fmt.Sprint(v), y(v)))
	}
	return deal(deck, players, perPlayer)
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestNewDeals(t *testing.T) {
	g, err := New(timeline(y(1), y(2), y(3), y(4), y(5), y(6)), []string{"a", "b"}, 2)
	must(t, err)
	if len(g.Timeline) != 1 || g.DeckSize() != 1 || len(g.Players[0].Hand) != 2 || len(g.Players[1].Hand) != 2 {
		t.Fatalf("bad deal: %+v", g)
	}
	if _, err := New(timeline(y(1), y(2), y(3), y(4)), []string{"a", "b"}, 2); !errors.Is(err, ErrNotEnoughCards) {
		t.Errorf("got %v", err)
	}
	if _, err := New(timeline(y(1), y(2)), []string{"a"}, 1); !errors.Is(err, ErrNotEnoughPlayers) {
		t.Errorf("got %v", err)
	}
}

func TestWrongPlacementDrawsReplacement(t *testing.T) {
	g := newGame(1, []string{"a", "b"}, 1900, 1800, 2000, 1950)
	must(t, g.Place("a", "1800", 1))
	m := g.Moves[0]
	if m.Correct || m.Index != 0 || len(g.Timeline) != 1 {
		t.Fatalf("move %+v timeline %v", m, g.Timeline)
	}
	if h := g.Player("a").Hand; len(h) != 1 || h[0].ID != "1950" {
		t.Fatalf("hand %v", h)
	}
	if err := g.Place("a", "1950", 1); !errors.Is(err, ErrNotYourTurn) {
		t.Errorf("got %v", err)
	}
	if err := g.Place("b", "1950", 1); !errors.Is(err, ErrUnknownCard) {
		t.Errorf("got %v", err)
	}
	if err := g.Place("b", "2000", 9); !errors.Is(err, ErrBadSlot) {
		t.Errorf("got %v", err)
	}
}

func TestRoundIsFinishedAndWinShared(t *testing.T) {
	g := newGame(1, []string{"a", "b", "c"}, 1900, 1800, 2000, 1950, 1)
	must(t, g.Place("a", "1800", 0))
	if g.Finished {
		t.Fatal("finished before the round ended")
	}
	must(t, g.Place("b", "2000", 2))
	must(t, g.Place("c", "1950", 0)) // wrong
	if !g.Finished || !slices.Equal(g.Winners, []string{"a", "b"}) {
		t.Fatalf("finished %v winners %v", g.Finished, g.Winners)
	}
	if err := g.Place("a", "1", 0); !errors.Is(err, ErrFinished) {
		t.Errorf("got %v", err)
	}
}

func TestEmptyDeck(t *testing.T) {
	g := newGame(2, []string{"a", "b"}, 1900, 1800, 1801, 2000, 2001)
	must(t, g.Place("a", "1800", 1)) // wrong, nothing to draw
	must(t, g.Place("b", "2000", 1))
	if !g.Finished || !slices.Equal(g.Winners, []string{"b"}) {
		t.Fatalf("finished %v winners %v", g.Finished, g.Winners)
	}

	// A wrong last card must not count as an empty hand.
	g = newGame(1, []string{"a", "b"}, 1900, 1800, 2000)
	must(t, g.Place("a", "1800", 1))
	must(t, g.Place("b", "2000", 1))
	if !slices.Equal(g.Winners, []string{"b"}) {
		t.Fatalf("winners %v", g.Winners)
	}
}

func TestSkipRemovePause(t *testing.T) {
	g := newGame(1, []string{"a", "b", "c"}, 1900, 1800, 2000, 1950, 1)
	g.Paused = true
	if err := g.Place("a", "1800", 0); !errors.Is(err, ErrPaused) {
		t.Errorf("got %v", err)
	}
	g.Paused = false
	must(t, g.Skip("a"))
	must(t, g.Remove("a")) // earlier in the order: still b's turn
	if g.Current() != "b" {
		t.Fatalf("current %s", g.Current())
	}
	must(t, g.Remove("b"))
	if g.Current() != "c" {
		t.Fatalf("current %s", g.Current())
	}
	must(t, g.Remove("c"))
	if !g.Finished || len(g.Winners) != 0 {
		t.Fatal("a game without players must end without winners")
	}
}

func TestRemovingLastInRoundEndsIt(t *testing.T) {
	g := newGame(1, []string{"a", "b"}, 1900, 1800, 2000, 1950)
	must(t, g.Place("a", "1800", 0))
	must(t, g.Remove("b"))
	if !g.Finished || !slices.Equal(g.Winners, []string{"a"}) {
		t.Fatalf("finished %v winners %v", g.Finished, g.Winners)
	}
}
