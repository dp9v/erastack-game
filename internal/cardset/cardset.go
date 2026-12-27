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

// FormatVersion is the one written. Version 1, with a single language, can
// still be read.
const FormatVersion = 2

const (
	maxTitle       = 100
	maxDescription = 1000
	maxLanguage    = 35
	maxText        = 300
	maxSetJSON     = 4 << 20
)

type Card struct {
	Text  Texts     `json:"text"`
	Date  game.Date `json:"date"`
	Image string    `json:"image,omitempty"`
}

// Set is translated in full: every text exists in each of its languages. Only
// the description may be missing, and then it is missing in all of them.
type Set struct {
	Version     int      `json:"version"`
	Languages   []string `json:"languages"` // the main one first
	Title       Texts    `json:"title"`
	Description Texts    `json:"description,omitempty"`
	Cards       []Card   `json:"cards"`
}

// setV1 is a set of format version 1.
type setV1 struct {
	Version     int      `json:"version"`
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Language    string   `json:"language,omitempty"`
	Cards       []cardV1 `json:"cards"`
}

type cardV1 struct {
	Text  string    `json:"text"`
	Date  game.Date `json:"date"`
	Image string    `json:"image,omitempty"`
}

func (o *setV1) upgrade() *Set {
	lang := legacyLanguage(o.Language)
	s := &Set{Version: FormatVersion, Languages: []string{lang}, Title: Texts{lang: o.Title}, Description: Texts{lang: o.Description}}
	for _, c := range o.Cards {
		s.Cards = append(s.Cards, Card{Texts{lang: c.Text}, c.Date, c.Image})
	}
	return s
}

func (s *Set) downgrade() *setV1 {
	lang := s.Languages[0]
	o := &setV1{Version: 1, Title: s.Title[lang], Description: s.Description[lang], Language: lang}
	if lang == unknownLanguage {
		o.Language = ""
	}
	for _, c := range s.Cards {
		o.Cards = append(o.Cards, cardV1{c.Text[lang], c.Date, c.Image})
	}
	return o
}

// parse reads and validates a set.json of any known version.
func parse(raw []byte, lim limits.Limits) (*Set, error) {
	var head struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(raw, &head); err != nil {
		return nil, fail("bad_set_json")
	}
	set := &Set{}
	switch head.Version {
	case 1:
		var old setV1
		if err := json.Unmarshal(raw, &old); err != nil {
			return nil, fail("bad_set_json")
		}
		if tooLong(old.Language, maxLanguage) {
			return nil, fail("bad_languages")
		}
		set = old.upgrade()
	case FormatVersion:
		if err := json.Unmarshal(raw, set); err != nil {
			return nil, fail("bad_set_json")
		}
		if !validLanguages(set.Languages) {
			return nil, fail("bad_languages")
		}
	default:
		return nil, fail("unsupported_version")
	}
	return set, set.validate(lim)
}

func validLanguages(list []string) bool {
	seen := map[string]bool{}
	for _, l := range list {
		if supported[l] == "" || seen[l] {
			return false
		}
		seen[l] = true
	}
	return len(list) > 0
}

// Error is a problem with the uploaded file that its author can fix.
type Error struct {
	Code string
	Card int // 1-based, 0 when it is not about one card
	// Language is set when only this translation has the problem.
	Language string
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
	set, err := parse(raw, lim)
	if err != nil {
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
	return set, nil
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
	var code, lang string
	s.Title, code, lang = s.clean(s.Title, maxTitle)
	if code != "" {
		return &Error{Code: "bad_title", Language: lang}
	}
	described := false
	for _, l := range s.Languages {
		described = described || strings.TrimSpace(s.Description[l]) != ""
	}
	if !described {
		s.Description = Texts{}
	} else if s.Description, code, lang = s.clean(s.Description, maxDescription); code == "empty" {
		return &Error{Code: "missing_description", Language: lang}
	} else if code != "" {
		return &Error{Code: "bad_description", Language: lang}
	}
	switch {
	case len(s.Cards) == 0:
		return fail("no_cards")
	case len(s.Cards) > lim.Cards:
		return fail("too_many_cards")
	}
	for i := range s.Cards {
		c := &s.Cards[i]
		if c.Text, code, lang = s.clean(c.Text, maxText); code != "" {
			return &Error{Code: "bad_card_text", Card: i + 1, Language: lang}
		}
		if c.Date.Validate() != nil {
			return failCard("bad_card_date", i)
		}
	}
	return nil
}

// clean keeps the texts in the languages of the set. If one is empty or too
// long, it says so, and names the language if there are several.
func (s *Set) clean(in Texts, limit int) (out Texts, problem, lang string) {
	out = Texts{}
	for _, l := range s.Languages {
		out[l] = strings.TrimSpace(in[l])
		if out[l] != "" && !tooLong(out[l], limit) {
			continue
		}
		if len(s.Languages) > 1 {
			lang = l
		}
		if out[l] == "" {
			return nil, "empty", lang
		}
		return nil, "too_long", lang
	}
	return out, "", ""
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
	var file any = out
	if out.legacy() {
		file = out.downgrade()
	}
	if err := enc.Encode(file); err != nil {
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
