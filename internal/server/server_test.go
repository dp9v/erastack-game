package server

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/dp9v/erastack-game/internal/auth"
	"github.com/dp9v/erastack-game/internal/limits"
	"github.com/dp9v/erastack-game/internal/store"
)

type app struct {
	t   *testing.T
	srv *Server
	url string
	dir string
}

func start(t *testing.T, change func(*Config)) *app {
	t.Helper()
	cfg := Config{DataDir: t.TempDir(), PublicURL: "http://x.test", Limits: limits.Default(),
		Web: fstest.MapFS{"index.html": {Data: []byte("home")}, "assets/a.js": {Data: []byte("js")}}}
	if change != nil {
		change(&cfg)
	}
	st, err := store.Open(cfg.DataDir, cfg.Limits)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if _, err := st.CreateUser("admin", auth.HashPassword("adminpass"), true, time.Now()); err != nil {
		t.Fatal(err)
	}
	s, err := New(cfg, st)
	if err != nil {
		t.Fatal(err)
	}
	h := httptest.NewServer(s.Handler())
	t.Cleanup(h.Close)
	return &app{t, s, h.URL, cfg.DataDir}
}

type browser struct {
	*app
	c *http.Client
}

func (a *app) browser() *browser {
	jar, _ := cookiejar.New(nil)
	return &browser{a, &http.Client{Jar: jar}}
}

// call sends JSON, or raw bytes, and expects the status.
func (b *browser) call(method, path string, in any, status int, out any) {
	b.t.Helper()
	var r io.Reader
	switch v := in.(type) {
	case nil:
	case []byte:
		r = bytes.NewReader(v)
	default:
		data, _ := json.Marshal(v)
		r = bytes.NewReader(data)
	}
	req, _ := http.NewRequest(method, b.url+path, r)
	res, err := b.c.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	if res.StatusCode != status {
		b.t.Fatalf("%s %s: status %d, want %d: %s", method, path, res.StatusCode, status, data)
	}
	if raw, ok := out.(*[]byte); ok {
		*raw = data
	} else if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			b.t.Fatalf("%s: %v", data, err)
		}
	}
}

func (b *browser) login(name, password string, register bool) *browser {
	b.t.Helper()
	path := "/api/auth/login"
	if register {
		path = "/api/auth/register"
	}
	b.call("POST", path, credentials{name, password}, 200, nil)
	return b
}

func setZip(title string, cards int) []byte {
	var list []string
	for i := range cards {
		list = append(list, fmt.Sprintf(`{"text":{"en":"card %d"},"date":{"year":%d}}`, i, 1000+i))
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	f, _ := zw.Create("set.json")
	fmt.Fprintf(f, `{"version":2,"languages":["en"],"title":{"en":%q},"cards":[%s]}`, title, strings.Join(list, ","))
	zw.Close()
	return buf.Bytes()
}

func roomPath(options, set string) string {
	return "/api/rooms?" + url.Values{"options": {options}, "set": {set}}.Encode()
}

const twoPlayers = `{"maxPlayers":2,"cardsPerPlayer":1,"name":"Ann","public":true}`

func TestRoles(t *testing.T) {
	a := start(t, nil)
	guest, user, admin := a.browser(), a.browser().login("ann", "password1", true), a.browser().login("admin", "adminpass", false)
	for _, p := range []string{"users", "sets", "review", "rooms"} {
		guest.call("GET", "/api/admin/"+p, nil, 401, nil)
		user.call("GET", "/api/admin/"+p, nil, 403, nil)
		admin.call("GET", "/api/admin/"+p, nil, 200, nil)
	}
	guest.call("POST", "/api/sets", setZip("x", 3), 401, nil)
	guest.call("GET", "/api/my/sets", nil, 401, nil)

	var users []store.User
	admin.call("GET", "/api/admin/users", nil, 200, &users)
	var ann, root string
	for _, u := range users {
		if u.Admin {
			root = u.ID
		} else {
			ann = u.ID
		}
	}
	admin.call("POST", "/api/admin/users/"+root+"/block", map[string]bool{"blocked": true}, 403, nil)
	admin.call("POST", "/api/admin/users/"+ann+"/block", map[string]bool{"blocked": true}, 200, nil)
	user.call("GET", "/api/my/sets", nil, 401, nil)
	user.call("POST", "/api/auth/login", credentials{"ann", "password1"}, 403, nil)
	admin.call("POST", "/api/admin/users/"+ann+"/block", map[string]bool{"blocked": false}, 200, nil)
	var reset struct{ Password string }
	admin.call("POST", "/api/admin/users/"+ann+"/password", nil, 200, &reset)
	user.call("POST", "/api/auth/login", credentials{"ann", "password1"}, 401, nil)
	user.login("Ann", reset.Password, false)
	user.call("POST", "/api/auth/logout", nil, 200, nil)
	user.call("GET", "/api/my/sets", nil, 401, nil)
}

type logBuffer struct {
	sync.Mutex
	bytes.Buffer
}

func (b *logBuffer) Write(p []byte) (int, error) {
	b.Lock()
	defer b.Unlock()
	return b.Buffer.Write(p)
}

// take returns what was logged since the last call.
func (b *logBuffer) take() string {
	b.Lock()
	defer b.Unlock()
	s := b.String()
	b.Reset()
	return s
}

func TestSecurityLog(t *testing.T) {
	var out logBuffer
	old := log.Writer()
	log.SetOutput(&out)
	t.Cleanup(func() { log.SetOutput(old) })
	a := start(t, nil)
	ann, admin := a.browser().login("ann", "password1", true), a.browser().login("admin", "adminpass", false)
	var made struct{ ID string }
	ann.call("POST", "/api/sets", setZip("One", 5), 200, &made)
	var own struct{ ID string }
	ann.call("POST", "/api/sets", setZip("Own", 5), 200, &own)
	var users []store.User
	admin.call("GET", "/api/admin/users", nil, 200, &users)
	user := "/api/admin/users/"
	for _, u := range users {
		if !u.Admin {
			user += u.ID
		}
	}
	set := "/api/admin/sets/" + made.ID
	review := func() decision {
		ann.call("POST", "/api/sets/"+made.ID+"/publish", nil, 200, nil)
		var queue []store.SetInfo
		admin.call("GET", "/api/admin/review", nil, 200, &queue)
		return decision{VersionID: queue[0].VersionID}
	}
	var room struct{ Code string }
	ann.call("POST", roomPath(twoPlayers, made.ID), nil, 200, &room)
	if s := out.take(); s != "" {
		t.Errorf("ordinary use was logged: %s", s)
	}
	expect := func(want string) {
		t.Helper()
		if s := out.take(); strings.Count(s, "\n") != 1 || !strings.Contains(s, want) {
			t.Errorf("got %q, want %q", s, want)
		}
	}

	guest := a.browser()
	guest.call("POST", "/api/auth/login", credentials{"ANN", "secret-typo"}, 401, nil)
	expect("WARN login failed account=ann\n")
	guest.call("POST", "/api/auth/login", credentials{"my-password", "x"}, 401, nil)
	expect("WARN login failed account=\"\"\n")

	admin.call("POST", set+"/reject", review(), 200, nil)
	expect("INFO admin: set rejected admin=admin set=" + made.ID)
	d := review()
	admin.call("POST", set+"/approve", decision{VersionID: "stale"}, 409, nil)
	admin.call("POST", set+"/approve", d, 200, nil)
	expect("INFO admin: set approved admin=admin set=" + made.ID)
	admin.call("POST", "/api/admin/rooms/"+room.Code+"/extend", nil, 200, nil)
	expect("INFO admin: room extended admin=admin")
	ann.call("DELETE", "/api/sets/"+own.ID, nil, 200, nil)
	admin.call("DELETE", "/api/sets/"+made.ID, nil, 200, nil)
	expect("INFO admin: set deleted admin=admin set=" + made.ID + " title=One")
	var reset struct{ Password string }
	admin.call("POST", user+"/password", nil, 200, &reset)
	expect("INFO admin: password reset admin=admin user=ann\n") // and not the password
	admin.call("POST", user+"/block", map[string]bool{"blocked": true}, 200, nil)
	expect("INFO admin: user blocked admin=admin user=ann")
	admin.call("POST", user+"/block", map[string]bool{"blocked": false}, 200, nil)
	expect("INFO admin: user unblocked admin=admin user=ann")
	admin.call("DELETE", "/api/admin/rooms/"+room.Code, nil, 200, nil)
	expect("INFO admin: room closed admin=admin\n")
	admin.call("DELETE", user, nil, 200, nil)
	expect("INFO admin: user deleted admin=admin user=ann\n")
	admin.call("POST", "/api/admin/users/unknown/block", map[string]bool{"blocked": true}, 404, nil)
	admin.call("POST", "/api/admin/users/unknown/password", nil, 404, nil)
	admin.call("DELETE", "/api/admin/users/unknown", nil, 404, nil)
	admin.call("DELETE", "/api/admin/rooms/AAAAAA", nil, 404, nil)
	if s := out.take(); s != "" {
		t.Errorf("a failed action was logged: %s", s)
	}
}

func TestChangePassword(t *testing.T) {
	a := start(t, nil)
	here := a.browser().login("ann", "password1", true)
	there := a.browser().login("ann", "password1", false)
	change := func(b *browser, old, new string, status int) {
		b.t.Helper()
		b.call("POST", "/api/auth/password", map[string]string{"oldPassword": old, "newPassword": new}, status, nil)
	}
	change(a.browser(), "password1", "password2", 401)
	change(here, "password1", "short", 400)
	change(here, "wrong-password", "password2", 403)
	there.call("GET", "/api/my/sets", nil, 200, nil)

	change(here, "password1", "password2", 200)
	here.call("GET", "/api/my/sets", nil, 200, nil)
	there.call("GET", "/api/my/sets", nil, 401, nil)
	a.browser().call("POST", "/api/auth/login", credentials{"ann", "password1"}, 401, nil)
	a.browser().login("ann", "password2", false)
}

func TestPublishAndPlay(t *testing.T) {
	a := start(t, nil)
	ann, bob, guest, admin := a.browser().login("ann", "password1", true), a.browser().login("bob", "password1", true),
		a.browser(), a.browser().login("admin", "adminpass", false)
	var made struct{ ID string }
	ann.call("POST", "/api/sets", setZip("One", 5), 200, &made)
	path := "/api/sets/" + made.ID

	// A private set exists for its owner only.
	bob.call("PUT", path, setZip("Hack", 5), 404, nil)
	bob.call("DELETE", path, nil, 404, nil)
	bob.call("GET", path+"/zip", nil, 404, nil)
	bob.call("POST", path+"/publish", nil, 404, nil)
	bob.call("POST", roomPath(twoPlayers, made.ID), nil, 404, nil)
	ann.call("POST", roomPath(twoPlayers, made.ID), nil, 200, nil)

	ann.call("POST", path+"/publish", nil, 200, nil)
	guest.call("POST", roomPath(twoPlayers, made.ID), nil, 404, nil)
	var queue []store.SetInfo
	admin.call("GET", "/api/admin/review", nil, 200, &queue)
	if len(queue) != 1 || queue[0].Name() != "One" {
		t.Fatalf("got %+v", queue)
	}
	var data []byte
	admin.call("GET", path+"/zip?version=review", nil, 200, &data)
	if _, err := zip.NewReader(bytes.NewReader(data), int64(len(data))); err != nil {
		t.Error(err)
	}
	admin.call("POST", "/api/admin/sets/"+made.ID+"/approve", decision{VersionID: "stale"}, 409, nil)
	admin.call("POST", "/api/admin/sets/"+made.ID+"/approve", decision{VersionID: queue[0].VersionID}, 200, nil)
	var public []store.SetInfo
	guest.call("GET", "/api/sets", nil, 200, &public)
	if len(public) != 1 {
		t.Fatalf("got %+v", public)
	}
	guest.call("POST", roomPath(twoPlayers, made.ID), nil, 200, nil)
	admin.call("DELETE", path, nil, 200, nil)
	guest.call("POST", roomPath(twoPlayers, made.ID), nil, 404, nil)
}

func TestRoomOverWebSocket(t *testing.T) {
	a := start(t, nil)
	b := a.browser()
	b.call("POST", roomPath(twoPlayers, ""), setZip("x", 2), 400, nil)
	b.call("POST", roomPath(twoPlayers, ""), []byte("junk"), 400, nil)
	var tok struct{ Code, HostToken, PlayerToken string }
	b.call("POST", roomPath(twoPlayers, ""), setZip("x", 3), 200, &tok)
	var list []struct{ Code string }
	b.call("GET", "/api/rooms", nil, 200, &list)
	if len(list) != 1 || list[0].Code != tok.Code {
		t.Fatalf("got %+v", list)
	}
	c, _, err := websocket.Dial(t.Context(), a.url+"/api/rooms/"+tok.Code+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseNow()
	wsjson.Write(t.Context(), c, map[string]string{"playerToken": tok.PlayerToken, "hostToken": tok.HostToken})
	var m struct {
		Type, Error string
		State       struct {
			You    string
			IsHost bool
			Phase  string
		}
	}
	read := func() {
		t.Helper()
		if err := wsjson.Read(t.Context(), c, &m); err != nil {
			t.Fatal(err)
		}
	}
	if read(); m.Type != "state" || !m.State.IsHost || m.State.You == "" {
		t.Fatalf("got %+v", m)
	}
	wsjson.Write(t.Context(), c, map[string]string{"type": "start"})
	if read(); m.Type != "error" || m.Error != "not_enough_players" {
		t.Fatalf("got %+v", m)
	}
	a.srv.rooms.Expire(time.Now().Add(4 * time.Hour))
	if read(); m.Type != "closed" {
		t.Fatalf("got %+v", m)
	}
}

func TestLimits(t *testing.T) {
	a := start(t, func(c *Config) {
		c.TrustProxy = true
		c.Limits.ZipBytes = 1000
		c.Limits.Rates = map[limits.Action]int{limits.Login: 2, limits.RoomCode: 2, limits.Upload: 9, limits.CreateRoom: 9, limits.Register: 1}
	})
	b := a.browser()
	bad := credentials{"nobody", "password1"}
	b.call("POST", "/api/auth/login", bad, 401, nil)
	b.call("POST", "/api/auth/login", bad, 401, nil)
	b.call("POST", "/api/auth/login", bad, 429, nil)
	b.call("POST", roomPath(twoPlayers, ""), setZip("x", 500), 413, nil)
	var tok struct{ Code string }
	b.call("POST", roomPath(twoPlayers, ""), setZip("x", 3), 200, &tok)
	for range 5 { // a right code costs nothing
		b.call("GET", "/api/rooms/"+tok.Code, nil, 200, nil)
	}
	b.call("GET", "/api/rooms/AAAAAA", nil, 404, nil)
	b.call("GET", "/api/rooms/AAAAAB", nil, 404, nil)
	b.call("GET", "/api/rooms/AAAAAC", nil, 429, nil)

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Forwarded-For", "6.6.6.6, 2001:db8::1")
	if got := a.srv.ip(req); got != "2001:db8::/64" {
		t.Errorf("got %s", got)
	}
	a.srv.cfg.TrustProxy = false
	if got := a.srv.ip(req); got != "192.0.2.1" {
		t.Errorf("a forged header was believed: %s", got)
	}

	full := start(t, func(c *Config) { c.Limits.UploadDisk = c.Limits.UnpackedBytes })
	full.browser().call("POST", roomPath(twoPlayers, ""), setZip("x", 3), 507, nil)
}

// Uploads in progress count against the disk cap, and give their space back.
func TestUploadsReserveSpace(t *testing.T) {
	a := start(t, func(c *Config) {
		c.Limits.UnpackedBytes = 10 << 20
		c.Limits.UploadDisk = 15 << 20 // room for one upload at a time
	})
	admin := a.browser().login("admin", "adminpass", false)
	zipped := setZip("x", 3)
	body, feed := io.Pipe()
	defer feed.Close()
	first := make(chan int, 1)
	go func() {
		res, err := admin.c.Post(a.url+"/api/sets", "application/zip", body)
		if err != nil {
			first <- 0
			return
		}
		res.Body.Close()
		first <- res.StatusCode
	}()
	if _, err := feed.Write(zipped[:10]); err != nil {
		t.Fatal(err)
	}
	reserved := func() int64 {
		a.srv.diskMu.Lock()
		defer a.srv.diskMu.Unlock()
		return a.srv.reserved
	}
	for end := time.Now().Add(5 * time.Second); reserved() == 0; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("nothing was reserved")
		}
	}
	admin.call("POST", "/api/sets", zipped, 507, nil)
	feed.Write(zipped[10:])
	feed.Close()
	if status := <-first; status != 200 {
		t.Fatalf("the first upload got %d", status)
	}
	admin.call("POST", "/api/sets", zipped, 200, nil)
	admin.call("POST", "/api/sets", []byte("not a ZIP"), 400, nil)
	admin.call("POST", roomPath(twoPlayers, ""), zipped, 200, nil)
	if n := reserved(); n != 0 {
		t.Errorf("%d bytes are still reserved", n)
	}
}

// Only sets that are not public count, and the administrator has no limit.
func TestPrivateSetLimit(t *testing.T) {
	a := start(t, func(c *Config) { c.Limits.PrivateSets = 2 })
	admin := a.browser().login("admin", "adminpass", false)
	ann := a.browser().login("ann", "password1", true)
	var first, second struct{ ID string }
	ann.call("POST", "/api/sets", setZip("one", 3), 200, &first)
	ann.call("POST", "/api/sets", setZip("two", 3), 200, &second)
	refused := func() {
		t.Helper()
		var got struct{ Error string }
		ann.call("POST", "/api/sets", setZip("more", 3), 409, &got)
		if got.Error != "too_many_sets" {
			t.Errorf("got %q", got.Error)
		}
	}
	refused()
	ann.call("PUT", "/api/sets/"+first.ID, setZip("one again", 3), 200, nil)

	// Waiting for review is still private, and so is a rejected set.
	ann.call("POST", "/api/sets/"+first.ID+"/publish", nil, 200, nil)
	refused()
	var queue []store.SetInfo
	admin.call("GET", "/api/admin/review", nil, 200, &queue)
	version := map[string]string{"versionId": queue[0].VersionID, "reason": "no"}
	admin.call("POST", "/api/admin/sets/"+first.ID+"/reject", version, 200, nil)
	refused()

	ann.call("POST", "/api/sets/"+first.ID+"/publish", nil, 200, nil)
	admin.call("GET", "/api/admin/review", nil, 200, &queue)
	admin.call("POST", "/api/admin/sets/"+first.ID+"/approve", map[string]string{"versionId": queue[0].VersionID}, 200, nil)
	// An unpublished change to a public set does not make it private.
	ann.call("PUT", "/api/sets/"+first.ID, setZip("changed", 3), 200, nil)
	ann.call("POST", "/api/sets", setZip("three", 3), 200, nil)
	refused()
	ann.call("DELETE", "/api/sets/"+second.ID, nil, 200, nil)
	ann.call("POST", "/api/sets", setZip("four", 3), 200, nil)
	if dirs, err := os.ReadDir(filepath.Join(a.dir, "sets")); err != nil || len(dirs) != 4 {
		t.Errorf("images of refused sets are left: %d %v", len(dirs), err)
	}

	for range 3 {
		admin.call("POST", "/api/sets", setZip("mine", 3), 200, nil)
	}
}

func TestCrossSiteAndPages(t *testing.T) {
	a := start(t, nil)
	req, _ := http.NewRequest("POST", a.url+"/api/auth/logout", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	res, _ := http.DefaultClient.Do(req)
	if res.StatusCode != 403 {
		t.Errorf("cross-site POST: %d", res.StatusCode)
	}
	var page []byte
	b := a.browser()
	b.call("GET", "/room/ABC", nil, 200, &page)
	if string(page) != "home" {
		t.Errorf("got %s", page)
	}
	b.call("GET", "/assets/gone.js", nil, 404, nil)
	b.call("GET", "/api/nope", nil, 404, nil)
}

func TestBuildInfo(t *testing.T) {
	want := Build{Version: "0.2.1-SNAPSHOT", Commit: "0123abc", BuiltAt: "2026-01-02T03:04:05Z"}
	a := start(t, func(c *Config) { c.Build = want })
	guest := a.browser() // it is public
	var got map[string]string
	guest.call("GET", "/api/version", nil, 200, &got)
	if len(got) != 3 || got["version"] != want.Version ||
		got["commit"] != want.Commit || got["builtAt"] != want.BuiltAt {
		t.Errorf("got %v", got)
	}
	var cfg struct{ Version string }
	guest.call("GET", "/api/config", nil, 200, &cfg)
	if cfg.Version != want.Version {
		t.Errorf("the footer gets %q", cfg.Version)
	}
}

// userID finds an account in the administrator's list.
func userID(admin *browser, name string) string {
	admin.t.Helper()
	var users []store.User
	admin.call("GET", "/api/admin/users", nil, 200, &users)
	for _, u := range users {
		if u.Username == name {
			return u.ID
		}
	}
	return ""
}

func TestAdminDeletesUser(t *testing.T) {
	a := start(t, nil)
	ann, bob := a.browser().login("ann", "password1", true), a.browser().login("bob", "password1", true)
	guest, admin := a.browser(), a.browser().login("admin", "adminpass", false)
	var public, private, kept struct{ ID string }
	ann.call("POST", "/api/sets", setZip("Public", 5), 200, &public)
	ann.call("POST", "/api/sets/"+public.ID+"/publish", nil, 200, nil)
	var queue []store.SetInfo
	admin.call("GET", "/api/admin/review", nil, 200, &queue)
	admin.call("POST", "/api/admin/sets/"+public.ID+"/approve", decision{VersionID: queue[0].VersionID}, 200, nil)
	ann.call("POST", "/api/sets", setZip("Private", 5), 200, &private)
	bob.call("POST", "/api/sets", setZip("Bob's", 5), 200, &kept)

	annPath := "/api/admin/users/" + userID(admin, "ann")
	guest.call("DELETE", annPath, nil, 401, nil)
	bob.call("DELETE", annPath, nil, 403, nil)
	admin.call("DELETE", "/api/admin/users/"+userID(admin, "admin"), nil, 403, nil)
	admin.call("DELETE", "/api/admin/users/unknown", nil, 404, nil)
	admin.call("DELETE", annPath, nil, 200, nil)
	admin.call("DELETE", annPath, nil, 404, nil)

	ann.call("GET", "/api/my/sets", nil, 401, nil)
	ann.call("POST", "/api/auth/login", credentials{"ann", "password1"}, 401, nil)
	if userID(admin, "ann") != "" || userID(admin, "admin") == "" {
		t.Error("the wrong account is gone")
	}
	var left []store.SetInfo
	admin.call("GET", "/api/admin/sets", nil, 200, &left)
	if len(left) != 1 || left[0].ID != kept.ID {
		t.Errorf("got %+v", left)
	}
	guest.call("GET", "/api/sets", nil, 200, &left)
	if len(left) != 0 {
		t.Errorf("still public: %+v", left)
	}
	bob.call("GET", "/api/my/sets", nil, 200, nil)
	a.browser().login("ann", "password1", true) // the name is free again
}

func TestAdminClosesRoom(t *testing.T) {
	a := start(t, nil)
	guest, user, admin := a.browser(), a.browser().login("ann", "password1", true), a.browser().login("admin", "adminpass", false)
	var tok struct{ Code, PlayerToken string }
	guest.call("POST", roomPath(strings.Replace(twoPlayers, "true", "false", 1), ""), setZip("x", 3), 200, &tok)
	c, _, err := websocket.Dial(t.Context(), a.url+"/api/rooms/"+tok.Code+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseNow()
	wsjson.Write(t.Context(), c, map[string]string{"playerToken": tok.PlayerToken})
	var m struct{ Type string }
	if err := wsjson.Read(t.Context(), c, &m); err != nil || m.Type != "state" {
		t.Fatalf("got %+v %v", m, err)
	}
	path := "/api/admin/rooms/" + tok.Code
	guest.call("DELETE", path, nil, 401, nil)
	user.call("DELETE", path, nil, 403, nil)
	var refused struct{ Error string }
	admin.call("DELETE", path, nil, 409, &refused)
	if refused.Error != "room_in_use" {
		t.Errorf("got %q", refused.Error)
	}
	guest.call("GET", "/api/rooms/"+tok.Code, nil, 200, nil)

	// The server notices a closed connection a moment later.
	c.Close(websocket.StatusNormalClosure, "")
	rm, err := a.srv.rooms.Get(tok.Code)
	if err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(5 * time.Second); rm.Connected(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("still connected")
		}
	}
	admin.call("DELETE", path, nil, 200, nil)
	guest.call("GET", "/api/rooms/"+tok.Code, nil, 404, nil)
	admin.call("DELETE", path, nil, 404, nil)
	if dirs, err := os.ReadDir(filepath.Join(a.dir, "rooms")); err != nil || len(dirs) != 0 {
		t.Errorf("the uploaded set is left: %v %v", dirs, err)
	}
}

func TestSocialLogin(t *testing.T) {
	idp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/token" {
			w.Write([]byte(`{"access_token":"t","token_type":"bearer"}`))
			return
		}
		w.Write([]byte(`{"id":7,"login":"octo"}`))
	}))
	defer idp.Close()
	a := start(t, func(c *Config) {
		c.Providers = auth.Providers(func(k string) string {
			if strings.HasPrefix(k, "GITHUB") {
				return "k"
			}
			return ""
		}, c.PublicURL)
		c.Providers[0].Config.Endpoint.TokenURL = idp.URL + "/token"
		c.Providers[0].UserURL = idp.URL + "/user"
	})
	b := a.browser()
	b.c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	follow := func(path string) *url.URL {
		t.Helper()
		res, err := b.c.Get(a.url + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		u, err := res.Location()
		if err != nil {
			t.Fatal(res.Status)
		}
		return u
	}
	follow("/api/auth/github/start")
	if u := follow("/api/auth/github/callback?code=c&state=forged"); u.Path != "/login" {
		t.Errorf("forged state accepted: %s", u)
	}
	state := follow("/api/auth/github/start").Query().Get("state")
	if u := follow("/api/auth/github/callback?code=c&state=" + state); u.Path != "/" {
		t.Errorf("got %s", u)
	}
	var cfg struct{ User *store.User }
	b.call("GET", "/api/config", nil, 200, &cfg)
	if cfg.User == nil || cfg.User.Username != "octo" {
		t.Errorf("got %+v", cfg.User)
	}
	b.call("GET", "/api/auth/google/start", nil, 404, nil)
}

func TestBackup(t *testing.T) {
	a := start(t, nil)
	a.browser().login("ann", "password1", true).call("POST", "/api/sets", setZip("x", 3), 200, nil)
	var buf bytes.Buffer
	if err := store.Backup(a.dir, &buf); err != nil {
		t.Fatal(err)
	}
	gz, err := gzip.NewReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	h, err := tar.NewReader(gz).Next()
	if err != nil || h.Name != "erastack.db" || h.Size == 0 {
		t.Errorf("got %+v %v", h, err)
	}
}

func TestAccountDeletionRequest(t *testing.T) {
	a := start(t, nil)
	admin := a.browser().login("admin", "adminpass", false)
	ann := a.browser().login("ann", "password-1", true)
	var list []struct {
		User struct{ ID, Username string }
		Sets []struct{ ID string }
	}

	a.browser().call("POST", "/api/account/deletion", nil, 401, nil)
	admin.call("POST", "/api/account/deletion", nil, 403, nil)
	ann.call("GET", "/api/admin/deletions", nil, 403, nil)

	ann.call("POST", "/api/account/deletion", nil, 200, nil)
	var config struct {
		User struct{ DeleteRequestedAt string }
	}
	ann.call("GET", "/api/config", nil, 200, &config)
	admin.call("GET", "/api/admin/deletions", nil, 200, &list)
	if config.User.DeleteRequestedAt == "" || len(list) != 1 || list[0].User.Username != "ann" || len(list[0].Sets) != 0 {
		t.Fatalf("%+v %+v", config, list)
	}
	approve := "/api/admin/deletions/" + list[0].User.ID + "/approve"
	ann.call("POST", approve, map[string]any{}, 403, nil)

	ann.call("DELETE", "/api/account/deletion", nil, 200, nil)
	admin.call("POST", approve, map[string]any{}, 409, nil)

	ann.call("POST", "/api/account/deletion", nil, 200, nil)
	admin.call("POST", approve, map[string]any{}, 200, nil)
	ann.call("GET", "/api/my/sets", nil, 401, nil)
	admin.call("POST", approve, map[string]any{}, 404, nil)
}
