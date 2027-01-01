// Package store keeps users, sessions and card sets in SQLite, and the images
// of saved sets on disk, one directory per set version.
package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dp9v/erastack-game/internal/cardset"
	"github.com/dp9v/erastack-game/internal/limits"
	"modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrations embed.FS

var (
	ErrNotFound = errors.New("not_found")
	ErrTaken    = errors.New("username_taken")
	ErrConflict = errors.New("conflict")
	// ErrTooManySets means the owner has as many private sets as is allowed.
	ErrTooManySets = errors.New("too_many_sets")
)

type Store struct {
	db  *sql.DB
	dir string
	lim limits.Limits
}

func Open(dir string, lim limits.Limits) (*Store, error) {
	if err := os.MkdirAll(filepath.Join(dir, "sets"), 0o700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "erastack.db")+
		"?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite has one writer; this avoids lock errors
	s := &Store{db: db, dir: dir, lim: lim}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, s.removeOrphans()
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

// migrate applies the numbered files that this database has not seen yet.
func (s *Store) migrate() error {
	var version int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	for i, name := range files {
		if i < version {
			continue
		}
		body, err := migrations.ReadFile(name)
		if err != nil {
			return err
		}
		if err := s.tx(func(tx *sql.Tx) error {
			if _, err := tx.Exec(string(body)); err != nil {
				return err
			}
			_, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", i+1))
			return err
		}); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

func (s *Store) tx(f func(*sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// Snapshot writes a consistent copy of the database to path.
func (s *Store) Snapshot(path string) error {
	_, err := s.db.Exec("VACUUM INTO ?", path)
	return err
}

func NewID() string { return strings.ToLower(rand.Text()) }

func isUnique(err error) bool {
	var e *sqlite.Error
	return errors.As(err, &e) && e.Code() == 2067 // SQLITE_CONSTRAINT_UNIQUE
}

// Users

type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Admin     bool      `json:"admin"`
	Blocked   bool      `json:"blocked"`
	CreatedAt time.Time `json:"createdAt"`
	// HasPassword is false for an account made by a social login.
	HasPassword bool `json:"hasPassword"`
	// DeleteRequestedAt is set while the user's request to delete the account
	// waits for the administrator.
	DeleteRequestedAt *time.Time `json:"deleteRequestedAt,omitempty"`

	PasswordHash string `json:"-"`
}

const userColumns = "u.id, u.username, u.password_hash, u.admin, u.blocked, u.created_at, u.delete_requested_at"

type scanner interface{ Scan(...any) error }

func scanUser(row scanner) (*User, error) {
	var u User
	var created int64
	var requested sql.NullInt64
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Admin, &u.Blocked, &created, &requested)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	u.CreatedAt = time.Unix(created, 0).UTC()
	u.HasPassword = u.PasswordHash != ""
	if requested.Valid {
		t := time.Unix(requested.Int64, 0).UTC()
		u.DeleteRequestedAt = &t
	}
	return &u, err
}

func insertUser(tx interface {
	Exec(string, ...any) (sql.Result, error)
}, username, hash string, admin bool, now time.Time) (string, error) {
	id := NewID()
	_, err := tx.Exec("INSERT INTO users (id, username, password_hash, admin, created_at) VALUES (?, ?, ?, ?, ?)",
		id, username, hash, admin, now.Unix())
	if isUnique(err) {
		return "", ErrTaken
	}
	return id, err
}

func (s *Store) CreateUser(username, hash string, admin bool, now time.Time) (*User, error) {
	id, err := insertUser(s.db, username, hash, admin, now)
	if err != nil {
		return nil, err
	}
	return s.UserByID(id)
}

func (s *Store) UserByID(id string) (*User, error) {
	return scanUser(s.db.QueryRow("SELECT "+userColumns+" FROM users u WHERE u.id = ?", id))
}

func (s *Store) UserByName(name string) (*User, error) {
	return scanUser(s.db.QueryRow("SELECT "+userColumns+" FROM users u WHERE u.username = ?", name))
}

func (s *Store) Users() ([]*User, error) {
	rows, err := s.db.Query("SELECT " + userColumns + " FROM users u ORDER BY u.created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := []*User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// UserByIdentity finds the account of a social login, creating it on first use.
// names are tried in order for a new account.
func (s *Store) UserByIdentity(provider, subject string, names []string, now time.Time) (*User, error) {
	var id string
	err := s.tx(func(tx *sql.Tx) error {
		err := tx.QueryRow("SELECT user_id FROM identities WHERE provider = ? AND subject = ?", provider, subject).Scan(&id)
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		for _, name := range names {
			if id, err = insertUser(tx, name, "", false, now); !errors.Is(err, ErrTaken) {
				break
			}
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec("INSERT INTO identities (provider, subject, user_id) VALUES (?, ?, ?)", provider, subject, id)
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.UserByID(id)
}

// SetBlocked also ends the user's sessions.
func (s *Store) SetBlocked(id string, blocked bool) error {
	return s.updateUser(id, "UPDATE users SET blocked = ? WHERE id = ?", blocked)
}

// SetPassword also ends the user's sessions.
func (s *Store) SetPassword(id, hash string) error {
	return s.updateUser(id, "UPDATE users SET password_hash = ? WHERE id = ?", hash)
}

// ChangePassword is SetPassword for the user: it fails with ErrConflict when the
// password is no longer the one that was checked, such as after a reset.
func (s *Store) ChangePassword(id, oldHash, newHash string) error {
	return s.tx(func(tx *sql.Tx) error {
		res, err := tx.Exec("UPDATE users SET password_hash = ? WHERE id = ? AND password_hash = ?", newHash, id, oldHash)
		if err != nil {
			return err
		}
		if one(res, nil) != nil {
			return ErrConflict
		}
		_, err = tx.Exec("DELETE FROM sessions WHERE user_id = ?", id)
		return err
	})
}

func (s *Store) updateUser(id, query string, value any) error {
	return s.tx(func(tx *sql.Tx) error {
		if err := one(tx.Exec(query, value, id)); err != nil {
			return err
		}
		_, err := tx.Exec("DELETE FROM sessions WHERE user_id = ?", id)
		return err
	})
}

// DeleteUser removes the account with its sessions, social logins and saved
// sets, public ones too.
func (s *Store) DeleteUser(id string) error { return s.deleteUser(id, nil, nil) }

// RequestDeletion asks for the account to be deleted. Asking again keeps the
// first date.
func (s *Store) RequestDeletion(id string, now time.Time) error {
	return one(s.db.Exec("UPDATE users SET delete_requested_at = coalesce(delete_requested_at, ?) WHERE id = ?", now.Unix(), id))
}

func (s *Store) CancelDeletion(id string) error {
	return one(s.db.Exec("UPDATE users SET delete_requested_at = NULL WHERE id = ?", id))
}

// ApproveDeletion is DeleteUser for a requested deletion. The public sets named
// in keep pass to newOwner in their public version, and everything else of them
// is dropped. It fails with ErrConflict, changing nothing, when the request was
// cancelled or one of those sets is no longer a public set of the user.
func (s *Store) ApproveDeletion(id, newOwner string, keep []string) error {
	list, err := json.Marshal(append([]string{}, keep...))
	if err != nil {
		return err
	}
	return s.deleteUser(id, keep, func(tx *sql.Tx) error {
		var requested bool
		err := tx.QueryRow("SELECT delete_requested_at IS NOT NULL FROM users WHERE id = ?", id).Scan(&requested)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if !requested {
			return ErrConflict
		}
		res, err := tx.Exec(`UPDATE sets SET owner_id = ?, current_version = public_version, review_version = NULL, reject_reason = NULL
			WHERE owner_id = ? AND public_version IS NOT NULL AND id IN (SELECT value FROM json_each(?))`, newOwner, id, string(list))
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); int(n) != len(keep) {
			return ErrConflict
		}
		return nil
	})
}

// deleteUser removes the account and everything of it, apart from the public
// versions of the sets in keep. before runs first, in the same transaction, and
// has to give those sets another owner.
func (s *Store) deleteUser(id string, keep []string, before func(*sql.Tx) error) error {
	list, err := json.Marshal(append([]string{}, keep...))
	if err != nil {
		return err
	}
	where := `set_id IN (SELECT id FROM sets WHERE owner_id = ?) AND id NOT IN (
		SELECT public_version FROM sets WHERE public_version IS NOT NULL AND id IN (SELECT value FROM json_each(?)))`
	return s.deleteVersions(where, []any{id, string(list)}, func(tx *sql.Tx) error {
		if before != nil {
			if err := before(tx); err != nil {
				return err
			}
		}
		for _, query := range []string{
			"DELETE FROM sets WHERE owner_id = ?",
			"DELETE FROM identities WHERE user_id = ?",
			"DELETE FROM sessions WHERE user_id = ?",
		} {
			if _, err := tx.Exec(query, id); err != nil {
				return err
			}
		}
		return one(tx.Exec("DELETE FROM users WHERE id = ?", id))
	})
}

// one turns "no row changed" into ErrNotFound.
func one(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// Sessions are stored by the hash of their token.

func (s *Store) CreateSession(tokenHash, userID string, expires time.Time) error {
	_, err := s.db.Exec("INSERT INTO sessions (token_hash, user_id, expires_at) VALUES (?, ?, ?)", tokenHash, userID, expires.Unix())
	return err
}

func (s *Store) SessionUser(tokenHash string, now time.Time) (*User, error) {
	return scanUser(s.db.QueryRow("SELECT "+userColumns+` FROM users u JOIN sessions s ON s.user_id = u.id
		WHERE s.token_hash = ? AND s.expires_at > ? AND NOT u.blocked`, tokenHash, now.Unix()))
}

func (s *Store) DeleteSession(tokenHash string) error {
	_, err := s.db.Exec("DELETE FROM sessions WHERE token_hash = ?", tokenHash)
	return err
}

// Card sets
//
// A set points to up to three versions: the owner's current one, the one
// waiting for review and the public one. Versions never change, so a review
// always covers exactly what the administrator saw.

type SetInfo struct {
	ID            string        `json:"id"`
	Owner         string        `json:"owner"`
	OwnerID       string        `json:"-"`
	Title         cardset.Texts `json:"title"`
	Description   cardset.Texts `json:"description"`
	Languages     []string      `json:"languages"`
	Cards         int           `json:"cards"`
	CreatedAt     time.Time     `json:"createdAt"`
	Public        bool          `json:"public"`
	Pending       bool          `json:"pending"`
	PublicCurrent bool          `json:"publicCurrent"`  // the public version is the newest one
	PendingNewest bool          `json:"pendingCurrent"` // so is the one under review
	RejectReason  string        `json:"rejectReason,omitempty"`
	Rejected      bool          `json:"rejected"`
	DeletesAt     *time.Time    `json:"deletesAt,omitempty"`
	VersionID     string        `json:"versionId"` // the version these details describe
}

// Name is the title in the main language.
func (i *SetInfo) Name() string { return i.Title[i.Languages[0]] }

// jsonColumn reads a column that holds JSON into v.
type jsonColumn struct{ v any }

func (c jsonColumn) Scan(src any) error {
	text, ok := src.(string)
	if !ok {
		return fmt.Errorf("expected JSON text, got %T", src)
	}
	return json.Unmarshal([]byte(text), c.v)
}

type Which string

const (
	Current Which = "current_version"
	Review  Which = "review_version"
	Public  Which = "public_version"
)

func (s *Store) query(which Which, where string, args ...any) ([]*SetInfo, error) {
	rows, err := s.db.Query(`SELECT s.id, u.username, s.owner_id, s.created_at,
		s.public_version IS NOT NULL, s.review_version IS NOT NULL,
		s.public_version IS s.current_version, s.review_version IS s.current_version,
		s.reject_reason, v.id, v.title, v.description, v.languages, v.card_count
		FROM sets s JOIN users u ON u.id = s.owner_id JOIN versions v ON v.id = s.`+string(which)+`
		WHERE `+where+` ORDER BY s.created_at DESC, s.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []*SetInfo{}
	for rows.Next() {
		var i SetInfo
		var created int64
		var reason sql.NullString
		if err := rows.Scan(&i.ID, &i.Owner, &i.OwnerID, &created, &i.Public, &i.Pending, &i.PublicCurrent, &i.PendingNewest,
			&reason, &i.VersionID, jsonColumn{&i.Title}, jsonColumn{&i.Description}, jsonColumn{&i.Languages}, &i.Cards); err != nil {
			return nil, err
		}
		i.CreatedAt = time.Unix(created, 0).UTC()
		i.Rejected, i.RejectReason = reason.Valid, reason.String
		if !i.Public {
			t := s.lim.PrivateSetExpiry(i.CreatedAt)
			i.DeletesAt = &t
		}
		list = append(list, &i)
	}
	return list, rows.Err()
}

func (s *Store) PublicSets() ([]*SetInfo, error)  { return s.query(Public, "TRUE") }
func (s *Store) PendingSets() ([]*SetInfo, error) { return s.query(Review, "TRUE") }
func (s *Store) AllSets() ([]*SetInfo, error)     { return s.query(Current, "TRUE") }
func (s *Store) UserSets(userID string) ([]*SetInfo, error) {
	return s.query(Current, "s.owner_id = ?", userID)
}

// PublicSetsOf lists the public sets of a user, as everybody sees them.
func (s *Store) PublicSetsOf(userID string) ([]*SetInfo, error) {
	return s.query(Public, "s.owner_id = ?", userID)
}

// Set describes one version of a set, or returns ErrNotFound if the set has no
// such version.
func (s *Store) Set(id string, which Which) (*SetInfo, error) {
	list, err := s.query(which, "s.id = ?", id)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, ErrNotFound
	}
	return list[0], nil
}

// Load reads a version's cards and the directory holding its images.
func (s *Store) Load(versionID string) (*cardset.Set, string, error) {
	var set cardset.Set
	err := s.db.QueryRow("SELECT title, description, languages, cards FROM versions WHERE id = ?", versionID).
		Scan(jsonColumn{&set.Title}, jsonColumn{&set.Description}, jsonColumn{&set.Languages}, jsonColumn{&set.Cards})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", err
	}
	set.Version = cardset.FormatVersion
	return &set, s.versionDir(versionID), nil
}

func (s *Store) versionDir(id string) string { return filepath.Join(s.dir, "sets", id) }

func insertVersion(tx *sql.Tx, id, setID string, set *cardset.Set, now time.Time) error {
	var columns [4]string
	for i, v := range []any{set.Title, set.Description, set.Languages, set.Cards} {
		text, err := json.Marshal(v)
		if err != nil {
			return err
		}
		columns[i] = string(text)
	}
	_, err := tx.Exec(`INSERT INTO versions (id, set_id, title, description, languages, card_count, cards, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, id, setID, columns[0], columns[1], columns[2], len(set.Cards), columns[3], now.Unix())
	return err
}

// save moves the imported images into place around a database change.
func (s *Store) save(images string, f func(tx *sql.Tx, version string) error) error {
	version := NewID()
	if err := os.Rename(images, s.versionDir(version)); err != nil {
		return err
	}
	err := s.tx(func(tx *sql.Tx) error { return f(tx, version) })
	if err != nil {
		os.RemoveAll(s.versionDir(version))
	}
	return err
}

// CreateSet stores a new private set and takes over the images directory. It
// fails with ErrTooManySets at the limit, which the administrator does not have.
func (s *Store) CreateSet(ownerID string, set *cardset.Set, images string, now time.Time) (string, error) {
	id := NewID()
	err := s.save(images, func(tx *sql.Tx, version string) error {
		// One statement, so that uploads in parallel cannot pass the limit.
		res, err := tx.Exec(`INSERT INTO sets (id, owner_id, created_at, current_version) SELECT ?, id, ?, ? FROM users
			WHERE id = ? AND (admin OR (SELECT COUNT(*) FROM sets WHERE owner_id = users.id AND public_version IS NULL) < ?)`,
			id, now.Unix(), version, ownerID, s.lim.PrivateSets)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return errors.Join(err, ErrTooManySets)
		}
		return insertVersion(tx, version, id, set, now)
	})
	return id, err
}

// UpdateSet replaces the owner's version. Public and pending versions stay.
func (s *Store) UpdateSet(id string, set *cardset.Set, images string, now time.Time) error {
	err := s.save(images, func(tx *sql.Tx, version string) error {
		if err := one(tx.Exec("UPDATE sets SET current_version = ? WHERE id = ?", version, id)); err != nil {
			return err
		}
		return insertVersion(tx, version, id, set, now)
	})
	if err != nil {
		return err
	}
	return s.dropUnused(id)
}

// Publish sends the owner's current version for review.
func (s *Store) Publish(id string) error {
	if err := one(s.db.Exec(`UPDATE sets SET review_version = current_version, reject_reason = NULL
		WHERE id = ? AND public_version IS NOT current_version`, id)); err != nil {
		return err
	}
	return s.dropUnused(id)
}

// Approve makes the reviewed version public. It fails with ErrConflict when the
// owner has sent a different version since.
func (s *Store) Approve(id, versionID string) error {
	return s.decide(id, `UPDATE sets SET public_version = review_version, review_version = NULL, reject_reason = NULL
		WHERE id = ? AND review_version = ?`, id, versionID)
}

func (s *Store) Reject(id, versionID, reason string) error {
	return s.decide(id, `UPDATE sets SET review_version = NULL, reject_reason = ?
		WHERE id = ? AND review_version = ?`, reason, id, versionID)
}

func (s *Store) decide(id, query string, args ...any) error {
	err := one(s.db.Exec(query, args...))
	if errors.Is(err, ErrNotFound) {
		return ErrConflict
	}
	if err != nil {
		return err
	}
	return s.dropUnused(id)
}

func (s *Store) DeleteSet(id string) error {
	return s.deleteVersions("set_id = ?", []any{id}, func(tx *sql.Tx) error {
		return one(tx.Exec("DELETE FROM sets WHERE id = ?", id))
	})
}

func (s *Store) dropUnused(setID string) error {
	return s.deleteVersions(`set_id = ? AND id NOT IN (
		SELECT current_version FROM sets UNION
		SELECT review_version FROM sets WHERE review_version IS NOT NULL UNION
		SELECT public_version FROM sets WHERE public_version IS NOT NULL)`, []any{setID}, nil)
}

func (s *Store) deleteVersions(where string, args []any, also func(*sql.Tx) error) error {
	var ids []string
	err := s.tx(func(tx *sql.Tx) error {
		rows, err := tx.Query("DELETE FROM versions WHERE "+where+" RETURNING id", args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return err
			}
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil || also == nil {
			return err
		}
		return also(tx)
	})
	if err != nil {
		return err
	}
	for _, id := range ids {
		err = errors.Join(err, os.RemoveAll(s.versionDir(id)))
	}
	return err
}

// Expire deletes old sessions, and private sets past their lifetime unless they
// are waiting for review. It returns the number of sets deleted.
func (s *Store) Expire(now time.Time) (int, error) {
	if _, err := s.db.Exec("DELETE FROM sessions WHERE expires_at <= ?", now.Unix()); err != nil {
		return 0, err
	}
	private, err := s.query(Current, "s.public_version IS NULL AND s.review_version IS NULL")
	if err != nil {
		return 0, err
	}
	n := 0
	for _, set := range private {
		if now.Before(*set.DeletesAt) {
			continue
		}
		if err := s.DeleteSet(set.ID); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// removeOrphans deletes image directories left behind by a crash.
func (s *Store) removeOrphans() error {
	entries, err := os.ReadDir(filepath.Join(s.dir, "sets"))
	if err != nil {
		return err
	}
	for _, e := range entries {
		var n int
		if err := s.db.QueryRow("SELECT count(*) FROM versions WHERE id = ?", e.Name()).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			if err := os.RemoveAll(s.versionDir(e.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}
