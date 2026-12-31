package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dp9v/erastack-game/internal/cardset"
	"github.com/dp9v/erastack-game/internal/game"
	"github.com/dp9v/erastack-game/internal/limits"
)

var start = time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)

type fixture struct {
	*Store
	t     *testing.T
	dir   string
	owner *User
}

func setup(t *testing.T) *fixture {
	dir := t.TempDir()
	s, err := Open(dir, limits.Default())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	u, err := s.CreateUser("Ann", "hash", false, start)
	if err != nil {
		t.Fatal(err)
	}
	return &fixture{s, t, dir, u}
}

func (f *fixture) ok(err error) {
	f.t.Helper()
	if err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) images() string {
	dir, err := os.MkdirTemp(f.dir, "up")
	f.ok(err)
	f.ok(os.WriteFile(filepath.Join(dir, "0.jpg"), []byte("x"), 0o600))
	return dir
}

func deck(title string) *cardset.Set {
	return &cardset.Set{Languages: []string{"en"}, Title: cardset.Texts{"en": title}, Cards: []cardset.Card{{Text: cardset.Texts{"en": "A"}, Date: game.Date{Year: 1}, Image: "0.jpg"}}}
}

func (f *fixture) create() string {
	f.t.Helper()
	id, err := f.CreateSet(f.owner.ID, deck("one"), f.images(), start)
	f.ok(err)
	return id
}

func (f *fixture) dirs() int {
	e, err := os.ReadDir(filepath.Join(f.dir, "sets"))
	f.ok(err)
	return len(e)
}

func (f *fixture) title(id string, w Which) string {
	i, err := f.Set(id, w)
	if errors.Is(err, ErrNotFound) {
		return "-"
	}
	f.ok(err)
	return i.Name()
}

func TestPublishingKeepsOldVersionUntilApproval(t *testing.T) {
	f := setup(t)
	id := f.create()
	if f.title(id, Public) != "-" {
		t.Fatal("a new set must be private")
	}
	f.ok(f.Publish(id))
	first, err := f.Set(id, Review)
	f.ok(err)
	f.ok(f.Approve(id, first.VersionID))
	if err := f.Publish(id); !errors.Is(err, ErrNotFound) {
		t.Errorf("publishing an unchanged public set: %v", err)
	}

	f.ok(f.UpdateSet(id, deck("two"), f.images(), start))
	f.ok(f.Publish(id))
	if f.title(id, Public) != "one" || f.title(id, Review) != "two" || f.dirs() != 2 {
		t.Fatalf("public %s review %s dirs %d", f.title(id, Public), f.title(id, Review), f.dirs())
	}
	if err := f.Approve(id, first.VersionID); !errors.Is(err, ErrConflict) {
		t.Errorf("approving another version: %v", err)
	}
	second, _ := f.Set(id, Review)
	f.ok(f.Reject(id, second.VersionID, "blurry"))
	info, _ := f.Set(id, Current)
	if !info.Public || info.Pending || info.RejectReason != "blurry" || f.title(id, Public) != "one" {
		t.Errorf("after rejection: %+v", info)
	}
	f.ok(f.Publish(id))
	second, _ = f.Set(id, Review)
	f.ok(f.Approve(id, second.VersionID))
	if f.title(id, Public) != "two" || f.dirs() != 1 {
		t.Errorf("public %s dirs %d", f.title(id, Public), f.dirs())
	}
	f.ok(f.DeleteSet(id))
	if f.dirs() != 0 {
		t.Error("images left behind")
	}
}

func TestPrivateSetExpiry(t *testing.T) {
	f := setup(t)
	private, pending, public := f.create(), f.create(), f.create()
	f.ok(f.Publish(pending))
	f.ok(f.Publish(public))
	v, _ := f.Set(public, Review)
	f.ok(f.Approve(public, v.VersionID))
	f.ok(f.UpdateSet(private, deck("edited"), f.images(), start.AddDate(0, 5, 0))) // does not restart

	end := start.AddDate(0, 6, 0)
	if n, err := f.Expire(end.Add(-time.Second)); n != 0 || err != nil {
		t.Fatalf("too early: %d %v", n, err)
	}
	if n, err := f.Expire(end); n != 1 || err != nil {
		t.Fatalf("got %d %v", n, err)
	}
	if f.title(private, Current) != "-" || f.dirs() != 2 {
		t.Error("the private set must be gone with its images")
	}
	v, _ = f.Set(pending, Review)
	f.ok(f.Reject(pending, v.VersionID, ""))
	if n, _ := f.Expire(end); n != 1 {
		t.Error("a rejected old set must expire")
	}
	if n, _ := f.Expire(end.AddDate(10, 0, 0)); n != 0 || f.title(public, Public) != "one" {
		t.Error("public sets must not expire")
	}
}

func TestUsersAndSessions(t *testing.T) {
	f := setup(t)
	if _, err := f.CreateUser("ANN", "h", false, start); !errors.Is(err, ErrTaken) {
		t.Errorf("got %v", err)
	}
	f.ok(f.CreateSession("tok", f.owner.ID, start.Add(time.Hour)))
	if u, err := f.SessionUser("tok", start); err != nil || u.Username != "Ann" {
		t.Errorf("got %v %v", u, err)
	}
	if _, err := f.SessionUser("tok", start.Add(time.Hour)); !errors.Is(err, ErrNotFound) {
		t.Errorf("expired session: %v", err)
	}
	f.ok(f.SetBlocked(f.owner.ID, true))
	f.ok(f.SetBlocked(f.owner.ID, false))
	if _, err := f.SessionUser("tok", start); !errors.Is(err, ErrNotFound) {
		t.Errorf("blocking must end sessions: %v", err)
	}
}

func TestIdentity(t *testing.T) {
	f := setup(t)
	a, err := f.UserByIdentity("github", "1", []string{"ann", "ann2"}, start)
	f.ok(err)
	if a.Username != "ann2" || a.ID == f.owner.ID {
		t.Errorf("a taken name must not reach the existing account: %+v", a)
	}
	b, err := f.UserByIdentity("github", "1", []string{"other"}, start)
	f.ok(err)
	if b.ID != a.ID {
		t.Error("the same identity must give the same user")
	}
	c, err := f.UserByIdentity("google", "1", []string{"x"}, start)
	f.ok(err)
	if c.ID == a.ID {
		t.Error("subjects are per provider")
	}
}

func TestReopenRemovesOrphans(t *testing.T) {
	f := setup(t)
	id := f.create()
	f.ok(os.Mkdir(filepath.Join(f.dir, "sets", "orphan"), 0o700))
	f.Close()
	s, err := Open(f.dir, limits.Default())
	f.ok(err)
	f.Store = s
	if f.dirs() != 1 || f.title(id, Current) != "one" {
		t.Error("the set must survive, the orphan must not")
	}
}

func TestMigrationKeepsOldSets(t *testing.T) {
	f := setup(t)
	// Take the database back to the first version, with sets as it stored them.
	first, err := migrations.ReadFile("migrations/001_init.sql")
	f.ok(err)
	for _, table := range []string{"versions", "sets", "sessions", "identities", "users"} {
		_, err := f.db.Exec("DROP TABLE " + table)
		f.ok(err)
	}
	_, err = f.db.Exec(string(first) + `
		PRAGMA user_version = 1;
		INSERT INTO users VALUES ('u', 'Ann', '', 0, 0, 0);`)
	f.ok(err)
	cards := `[{"text":"It's \"A\"","date":{"year":-66000000}},{"text":"Б","date":{"year":1969,"month":7,"day":20},"image":"0.jpg"}`
	for i := range 10 {
		cards += fmt.Sprintf(`,{"text":"%d","date":{"year":%d}}`, i, i+1)
	}
	cards += "]"
	labels := map[string]string{"en": "en", "Русский": "ru", "ru-RU": "ru", "Čeština": "en", "": "en"}
	for label := range labels {
		_, err := f.db.Exec("INSERT INTO sets VALUES (?1, 'u', 0, ?1, NULL, NULL, NULL)", "s"+label)
		f.ok(err)
		_, err = f.db.Exec("INSERT INTO versions VALUES (?1, ?1, 'T', '', ?2, 12, ?3, 0)", "s"+label, label, cards)
		f.ok(err)
	}
	f.ok(f.migrate())

	for label, lang := range labels {
		info, err := f.Set("s"+label, Current)
		f.ok(err)
		set, _, err := f.Load("s" + label)
		f.ok(err)
		if info.Name() != "T" || len(info.Description) != 0 || info.Languages[0] != lang || len(set.Cards) != 12 {
			t.Fatalf("%q: got %+v %+v", label, info, set)
		}
		a, b, last := set.Cards[0], set.Cards[1], set.Cards[11]
		if a.Text[lang] != `It's "A"` || a.Date.Year != -66000000 || b.Text[lang] != "Б" || b.Date.Day != 20 || b.Image != "0.jpg" || last.Text[lang] != "9" {
			t.Errorf("%q: got %+v", label, set.Cards)
		}
	}
}

func TestChangePasswordAfterReset(t *testing.T) {
	f := setup(t)
	u, err := f.CreateUser("cat", "old", false, start)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.SetPassword(u.ID, "reset"); err != nil {
		t.Fatal(err)
	}
	if err := f.ChangePassword(u.ID, "old", "new"); !errors.Is(err, ErrConflict) {
		t.Errorf("got %v, want a conflict", err)
	}
}

func TestDeleteUserLeavesNothing(t *testing.T) {
	f := setup(t)
	social, err := f.UserByIdentity("github", "1", []string{"bea"}, start)
	f.ok(err)
	f.ok(f.CreateSession("tok", social.ID, start.Add(time.Hour)))
	// Three versions of one set: public, waiting for review and current.
	id, err := f.CreateSet(social.ID, deck("public"), f.images(), start)
	f.ok(err)
	f.ok(f.Publish(id))
	v, err := f.Set(id, Review)
	f.ok(err)
	f.ok(f.Approve(id, v.VersionID))
	f.ok(f.UpdateSet(id, deck("pending"), f.images(), start))
	f.ok(f.Publish(id))
	f.ok(f.UpdateSet(id, deck("current"), f.images(), start))
	_, err = f.CreateSet(social.ID, deck("private"), f.images(), start)
	f.ok(err)
	kept := f.create() // somebody else's
	if n := f.dirs(); n != 5 {
		t.Fatalf("got %d image directories", n)
	}

	f.ok(f.DeleteUser(social.ID))

	for table, want := range map[string]int{"users": 1, "identities": 0, "sessions": 0, "sets": 1, "versions": 1} {
		var n int
		f.ok(f.db.QueryRow("SELECT count(*) FROM " + table).Scan(&n))
		if n != want {
			t.Errorf("%s: %d rows, want %d", table, n, want)
		}
	}
	if f.dirs() != 1 || f.title(kept, Current) != "one" {
		t.Error("only the other set and its files must stay")
	}
	if err := f.DeleteUser(social.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v", err)
	}
	again, err := f.UserByIdentity("github", "1", []string{"bea"}, start)
	f.ok(err)
	if again.ID == social.ID || again.Username != "bea" {
		t.Errorf("the social login must start over: %+v", again)
	}
}

func TestApproveDeletion(t *testing.T) {
	f := setup(t)
	bea, err := f.CreateUser("bea", "x", false, start)
	f.ok(err)
	admin, err := f.CreateUser("root", "x", true, start)
	f.ok(err)
	publish := func(title string) string {
		id, err := f.CreateSet(bea.ID, deck(title), f.images(), start)
		f.ok(err)
		f.ok(f.Publish(id))
		v, err := f.Set(id, Review)
		f.ok(err)
		f.ok(f.Approve(id, v.VersionID))
		return id
	}
	keep, drop := publish("keep"), publish("drop")
	// Changes that were never approved must not pass to the administrator.
	f.ok(f.UpdateSet(keep, deck("waiting"), f.images(), start))
	f.ok(f.Publish(keep))
	f.ok(f.UpdateSet(keep, deck("unpublished"), f.images(), start))
	private, err := f.CreateSet(bea.ID, deck("private"), f.images(), start)
	f.ok(err)
	unchanged := func(err, want error) {
		t.Helper()
		if !errors.Is(err, want) {
			t.Fatalf("got %v, want %v", err, want)
		}
		sets, err := f.UserSets(bea.ID)
		f.ok(err)
		if len(sets) != 3 || f.dirs() != 5 {
			t.Fatalf("got %d sets and %d image directories", len(sets), f.dirs())
		}
	}

	unchanged(f.ApproveDeletion(bea.ID, admin.ID, []string{keep}), ErrConflict) // not asked for
	f.ok(f.RequestDeletion(bea.ID, start))
	f.ok(f.RequestDeletion(bea.ID, start.Add(time.Hour)))
	u, err := f.UserByID(bea.ID)
	f.ok(err)
	if u.DeleteRequestedAt == nil || !u.DeleteRequestedAt.Equal(start) {
		t.Errorf("asked at %v", u.DeleteRequestedAt)
	}
	f.ok(f.CancelDeletion(bea.ID))
	unchanged(f.ApproveDeletion(bea.ID, admin.ID, []string{keep}), ErrConflict) // cancelled
	f.ok(f.RequestDeletion(bea.ID, start))
	unchanged(f.ApproveDeletion(bea.ID, admin.ID, []string{keep, private}), ErrConflict)

	f.ok(f.ApproveDeletion(bea.ID, admin.ID, []string{keep}))

	if _, err := f.UserByID(bea.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("the account must be gone: %v", err)
	}
	for _, id := range []string{drop, private} {
		if _, err := f.Set(id, Current); !errors.Is(err, ErrNotFound) {
			t.Errorf("got %v", err)
		}
	}
	set, err := f.Set(keep, Current)
	f.ok(err)
	if set.Owner != "root" || !set.PublicCurrent || set.Pending || f.title(keep, Public) != "keep" || f.dirs() != 1 {
		t.Errorf("only the public version must stay, with its new owner: %+v, %d directories", set, f.dirs())
	}
}
