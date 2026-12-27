package cardset

import (
	"archive/zip"
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dp9v/erastack-game/internal/limits"
)

func makeZip(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write(data)
	}
	zw.Close()
	return buf.Bytes()
}

func pic(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, color.RGBA{200, 30, 30, 255})
		}
	}
	return img
}

func pngBytes(w, h int) []byte {
	var b bytes.Buffer
	png.Encode(&b, pic(w, h))
	return b.Bytes()
}

const twoLanguages = `{"version":2,"languages":["ru","en"],"title":{"en":"T","ru":"Т","fr":"x"},
	"cards":[{"text":{"en":"A","ru":"А"},"date":{"year":1969},"image":"images/moon-1969.png"}]}`

const oneCard = `{"version":1,"title":"T","cards":[{"text":"A","date":{"year":1969}%s}]}`

func setJSON(extra string) []byte { return []byte(strings.Replace(oneCard, "%s", extra, 1)) }

func doImport(t *testing.T, data []byte, lim limits.Limits) (*Set, string, error) {
	t.Helper()
	dir := t.TempDir()
	s, err := Import(bytes.NewReader(data), int64(len(data)), dir, lim)
	return s, dir, err
}

func TestRoundTrip(t *testing.T) {
	data := makeZip(t, map[string][]byte{
		"set.json":             []byte(twoLanguages),
		"images/":              nil,
		"images/moon-1969.png": pngBytes(2000, 1000),
	})
	set, dir, err := doImport(t, data, limits.Default())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(set.Cards[0].Image, "1969") {
		t.Error("the original file name must not survive")
	}
	f, err := os.Open(filepath.Join(dir, set.Cards[0].Image))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if cfg, _, err := image.DecodeConfig(f); err != nil || cfg.Width != 1000 || cfg.Height != 500 {
		t.Errorf("got %v %v", cfg, err)
	}
	var out bytes.Buffer
	if err := Export(&out, set, dir); err != nil {
		t.Fatal(err)
	}
	again, _, err := doImport(t, out.Bytes(), limits.Default())
	if err != nil || again.Title["en"] != "T" || again.Cards[0].Date.Year != 1969 || again.Cards[0].Image == "" ||
		again.Languages[0] != "ru" || len(again.Title) != 2 || again.Cards[0].Text["ru"] != "А" {
		t.Errorf("got %+v %v", again, err)
	}
}

func TestRejects(t *testing.T) {
	small := limits.Default()
	small.ImageBytes = 100
	tiny := limits.Default()
	tiny.ZipBytes = 10
	few := limits.Default()
	few.Cards = 0
	bomb := limits.Default()
	bomb.UnpackedBytes = 1000
	img := `,"image":"images/a.png"`
	def := limits.Default()
	cases := []struct {
		name, code string
		files      map[string][]byte
		lim        limits.Limits
	}{
		{"zip size", "zip_too_large", map[string][]byte{"set.json": setJSON("")}, tiny},
		{"no set.json", "missing_set_json", map[string][]byte{"x": nil}, def},
		{"bad json", "bad_set_json", map[string][]byte{"set.json": []byte("{")}, def},
		{"version", "unsupported_version", map[string][]byte{"set.json": []byte(`{"version":3}`)}, def},
		{"title", "bad_title", map[string][]byte{"set.json": []byte(`{"version":1,"title":" "}`)}, def},
		{"no cards", "no_cards", map[string][]byte{"set.json": []byte(`{"version":1,"title":"T"}`)}, def},
		{"too many cards", "too_many_cards", map[string][]byte{"set.json": setJSON("")}, few},
		{"date", "bad_card_date", map[string][]byte{"set.json": []byte(`{"version":1,"title":"T","cards":[{"text":"A","date":{"year":0}}]}`)}, def},
		{"text", "bad_card_text", map[string][]byte{"set.json": []byte(`{"version":1,"title":"T","cards":[{"date":{"year":1}}]}`)}, def},
		{"parent path", "bad_path", map[string][]byte{"set.json": setJSON(""), "../evil": nil}, def},
		{"absolute path", "bad_path", map[string][]byte{"set.json": setJSON(""), "/etc/x": nil}, def},
		{"backslash", "bad_path", map[string][]byte{"set.json": setJSON(""), `..\evil`: nil}, def},
		{"missing image", "missing_image", map[string][]byte{"set.json": setJSON(img)}, def},
		{"image outside images", "missing_image", map[string][]byte{"set.json": setJSON(`,"image":"set.json"`)}, def},
		{"not an image", "bad_image", map[string][]byte{"set.json": setJSON(img), "images/a.png": []byte("<svg/>")}, def},
		{"image size", "file_too_large", map[string][]byte{"set.json": setJSON(img), "images/a.png": pngBytes(300, 300)}, small},
		{"unpacked size", "file_too_large", map[string][]byte{"set.json": append(setJSON(""), bytes.Repeat([]byte(" "), 5000)...)}, bomb},
	}
	for _, c := range cases {
		_, _, err := doImport(t, makeZip(t, c.files), c.lim)
		var e *Error
		if !errors.As(err, &e) || e.Code != c.code {
			t.Errorf("%s: got %v, want %s", c.name, err, c.code)
		}
	}
	if _, _, err := doImport(t, []byte("hello"), def); err == nil || err.Error() != "not_a_zip" {
		t.Errorf("got %v", err)
	}
}

func TestSamplesHaveEveryLanguage(t *testing.T) {
	files, _ := filepath.Glob("../../samples/*.zip")
	if len(files) == 0 {
		t.Fatal("no samples")
	}
	for _, name := range files {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		set, _, err := doImport(t, data, limits.Default())
		if err != nil {
			t.Errorf("%s: %v", name, err)
		} else if len(set.Languages) != len(supported) {
			t.Errorf("%s: only in %v", name, set.Languages)
		}
	}
}

func TestTranslationMustBeComplete(t *testing.T) {
	const ok = `"title":{"en":"T","ru":"Т"},`
	const cards = `"cards":[{"text":{"en":"A","ru":"А"},"date":{"year":1}}]`
	both := `"languages":["en","ru"],`
	cases := []struct {
		body string
		want Error
	}{
		{both + `"title":{"en":"T"},` + cards, Error{"bad_title", 0, "ru"}},
		{both + ok + `"description":{"ru":"Д"},` + cards, Error{"missing_description", 0, "en"}},
		{both + ok + `"cards":[{"text":{"en":"A","ru":" "},"date":{"year":1}}]`, Error{"bad_card_text", 1, "ru"}},
		{`"languages":["en"],"title":{"en":"T"},"cards":[{"text":{"ru":"А"},"date":{"year":1}}]`, Error{"bad_card_text", 1, ""}},
		{ok + cards, Error{"bad_languages", 0, ""}},
		{`"languages":["en","en"],` + ok + cards, Error{"bad_languages", 0, ""}},
		{`"languages":["en","xx"],` + ok + cards, Error{"bad_languages", 0, ""}},
		{both + `"title":"T",` + cards, Error{"bad_set_json", 0, ""}},
	}
	for _, c := range cases {
		_, err := parse([]byte(`{"version":2,`+c.body+`}`), limits.Default())
		var e *Error
		if !errors.As(err, &e) || *e != c.want {
			t.Errorf("%s: got %+v, want %+v", c.body, e, c.want)
		}
	}
}

func TestOldSetsStayPlayable(t *testing.T) {
	for label, want := range map[string]string{"en": "en", "EN-us": "en", " Русский ": "ru", "Čeština": "Čeština", "": "und"} {
		data := makeZip(t, map[string][]byte{"set.json": []byte(`{"version":1,"title":"T","description":"D","language":"` + label +
			`","cards":[{"text":"A","date":{"year":1}}]}`)})
		set, dir, err := doImport(t, data, limits.Default())
		if err != nil {
			t.Fatal(err)
		}
		// A download must be accepted again, whatever the language.
		var out bytes.Buffer
		if err := Export(&out, set, dir); err != nil {
			t.Fatal(err)
		}
		if set, _, err = doImport(t, out.Bytes(), limits.Default()); err != nil {
			t.Fatalf("%q: %v", label, err)
		}
		if set.Languages[0] != want || set.Title[want] != "T" || set.Description[want] != "D" || set.Cards[0].Text[want] != "A" {
			t.Errorf("%q: got %+v", label, set)
		}
	}
}

func TestExifOrientationAppliedAndRemoved(t *testing.T) {
	var b bytes.Buffer
	jpeg.Encode(&b, pic(40, 20), nil)
	exif := append([]byte("Exif\x00\x00MM\x00\x2a\x00\x00\x00\x08\x00\x01"),
		0x01, 0x12, 0, 3, 0, 0, 0, 1, 0, 6, 0, 0, 0, 0, 0, 0)
	seg := append([]byte{0xFF, 0xE1, 0, byte(len(exif) + 2)}, exif...)
	data := append(append(append([]byte{}, b.Bytes()[:2]...), seg...), b.Bytes()[2:]...)
	dir := t.TempDir()
	name, err := saveImage(data, dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	out, _ := os.ReadFile(filepath.Join(dir, name))
	cfg, _, err := image.DecodeConfig(bytes.NewReader(out))
	if err != nil || cfg.Width != 20 || cfg.Height != 40 {
		t.Errorf("got %dx%d %v", cfg.Width, cfg.Height, err)
	}
	if bytes.Contains(out, []byte("Exif")) {
		t.Error("metadata kept")
	}
}
