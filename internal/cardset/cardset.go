// Package cardset reads, validates and writes ZIP card sets. Uploaded files are
// untrusted.
package cardset

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/dp9v/erastack-game/internal/game"
	"github.com/dp9v/erastack-game/internal/limits"
)

const FormatVersion = 1

const (
	maxTitle       = 100
	maxDescription = 1000
	maxLanguage    = 35
	maxText        = 300
	maxSetJSON     = 4 << 20
)

type Card struct {
	Text  string    `json:"text"`
	Date  game.Date `json:"date"`
	Image string    `json:"image,omitempty"`
}

type Set struct {
	Version     int    `json:"version"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Language    string `json:"language,omitempty"`
	Cards       []Card `json:"cards"`
}

// Error is a problem with the uploaded file that its author can fix.
type Error struct {
	Code string
	Card int // 1-based, 0 when it is not about one card
}

func (e *Error) Error() string {
	if e.Card > 0 {
		return fmt.Sprintf("%s (card %d)", e.Code, e.Card)
	}
	return e.Code
}

func fail(code string) error            { return &Error{Code: code} }
func failCard(code string, i int) error { return &Error{Code: code, Card: i + 1} }

// Import validates the ZIP and writes its images, re-encoded and renamed, into
// dir, which must exist. The returned set refers to the new names. The caller
// removes dir on error.
func Import(r io.ReaderAt, size int64, dir string, lim limits.Limits) (*Set, error) {
	if size > lim.ZipBytes {
		return nil, fail("zip_too_large")
	}
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return nil, fail("not_a_zip")
	}
	if len(zr.File) > 2*lim.Cards+10 {
		return nil, fail("too_many_files")
	}
	files := map[string]*zip.File{}
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, "/") {
			continue
		}
		if !safeName(f.Name) {
			return nil, fail("bad_path")
		}
		files[f.Name] = f
	}
	left := lim.UnpackedBytes
	raw, err := unpack(files["set.json"], min(maxSetJSON, left))
	if err != nil {
		return nil, err
	}
	left -= int64(len(raw))
	var set Set
	if err := json.Unmarshal(raw, &set); err != nil {
		return nil, fail("bad_set_json")
	}
	if err := set.validate(lim); err != nil {
		return nil, err
	}
	done := map[string]string{}
	for i := range set.Cards {
		c := &set.Cards[i]
		if c.Image == "" {
			continue
		}
		if name, ok := done[c.Image]; ok {
			c.Image = name
			continue
		}
		f := files[c.Image]
		if f == nil || !strings.HasPrefix(c.Image, "images/") {
			return nil, failCard("missing_image", i)
		}
		data, err := unpack(f, min(lim.ImageBytes, left))
		if err != nil {
			return nil, withCard(err, i)
		}
		left -= int64(len(data))
		name, err := saveImage(data, dir, len(done))
		if err != nil {
			return nil, withCard(err, i)
		}
		done[c.Image] = name
		c.Image = name
	}
	return &set, nil
}

func withCard(err error, i int) error {
	var e *Error
	if errors.As(err, &e) {
		return failCard(e.Code, i)
	}
	return err
}

func safeName(name string) bool {
	return name != "" && !strings.ContainsAny(name, "\\\x00:") &&
		!path.IsAbs(name) && path.Clean(name) == name && filepath.IsLocal(name)
}

// unpack reads at most limit bytes, whatever size the ZIP header claims.
func unpack(f *zip.File, limit int64) ([]byte, error) {
	if f == nil {
		return nil, fail("missing_set_json")
	}
	if !f.Mode().IsRegular() {
		return nil, fail("bad_path")
	}
	rc, err := f.Open()
	if err != nil {
		return nil, fail("not_a_zip")
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil {
		return nil, fail("not_a_zip")
	}
	if int64(len(data)) > limit {
		return nil, fail("file_too_large")
	}
	return data, nil
}

func (s *Set) validate(lim limits.Limits) error {
	s.Title = strings.TrimSpace(s.Title)
	s.Description = strings.TrimSpace(s.Description)
	s.Language = strings.TrimSpace(s.Language)
	switch {
	case s.Version != FormatVersion:
		return fail("unsupported_version")
	case s.Title == "" || tooLong(s.Title, maxTitle):
		return fail("bad_title")
	case tooLong(s.Description, maxDescription) || tooLong(s.Language, maxLanguage):
		return fail("bad_description")
	case len(s.Cards) == 0:
		return fail("no_cards")
	case len(s.Cards) > lim.Cards:
		return fail("too_many_cards")
	}
	for i := range s.Cards {
		c := &s.Cards[i]
		c.Text = strings.TrimSpace(c.Text)
		if c.Text == "" || tooLong(c.Text, maxText) {
			return failCard("bad_card_text", i)
		}
		if c.Date.Validate() != nil {
			return failCard("bad_card_date", i)
		}
	}
	return nil
}

func tooLong(s string, n int) bool { return utf8.RuneCountInString(s) > n }

// Export writes the set as a ZIP. Card images are read from dir.
func Export(w io.Writer, set *Set, dir string) error {
	zw := zip.NewWriter(w)
	out := *set
	out.Version = FormatVersion
	out.Cards = make([]Card, len(set.Cards))
	written := map[string]bool{}
	for i, c := range set.Cards {
		if c.Image != "" {
			name := "images/" + c.Image
			if !written[name] {
				written[name] = true
				if err := addFile(zw, name, filepath.Join(dir, c.Image)); err != nil {
					return err
				}
			}
			c.Image = name
		}
		out.Cards[i] = c
	}
	f, err := zw.Create("set.json")
	if err != nil {
		return err
	}
	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		return err
	}
	return zw.Close()
}

func addFile(zw *zip.Writer, name, src string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	f, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
	if err != nil {
		return err
	}
	_, err = io.Copy(f, in)
	return err
}
