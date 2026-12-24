package auth

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestPassword(t *testing.T) {
	h := HashPassword("correct horse")
	if !strings.HasPrefix(h, "$argon2id$") || !CheckPassword(h, "correct horse") {
		t.Error("the right password must pass")
	}
	if CheckPassword(h, "wrong") || CheckPassword("", "dummy") || CheckPassword("junk", "x") {
		t.Error("wrong, missing and broken hashes must fail")
	}
}

func TestUsernames(t *testing.T) {
	for _, s := range []string{"Ann", "Анна", "a.b-c_1"} {
		if !ValidUsername(s) {
			t.Errorf("%q should be valid", s)
		}
	}
	for _, s := range []string{"", "ab", "_abc", "a b c", "<script>", strings.Repeat("a", 31)} {
		if ValidUsername(s) {
			t.Errorf("%q should be invalid", s)
		}
	}
	if got := Usernames("Ann Lee"); got[0] != "Ann_Lee" {
		t.Errorf("got %v", got)
	}
	for _, from := range []string{"", "李", strings.Repeat("long name ", 9), "...."} {
		for _, n := range Usernames(from) {
			if !ValidUsername(n) {
				t.Errorf("%q suggested %q", from, n)
			}
		}
	}
}

func TestProvidersNeedBothKeys(t *testing.T) {
	env := map[string]string{"GITHUB_CLIENT_ID": "a", "GITHUB_CLIENT_SECRET": "b", "GOOGLE_CLIENT_ID": "a"}
	got := Providers(func(k string) string { return env[k] }, "https://x.test")
	if len(got) != 1 || got[0].Name != "github" || got[0].Config.RedirectURL != "https://x.test/api/auth/github/callback" {
		t.Fatalf("got %+v", got)
	}
}

func TestExchangeEveryProvider(t *testing.T) {
	replies := map[string]string{
		"github":    `{"id":42,"login":"ann"}`,
		"google":    `{"sub":"42","name":"ann"}`,
		"yandex":    `{"id":"42","login":"zzz","display_name":"ann"}`,
		"microsoft": `{"sub":"42","name":"ann"}`,
		"facebook":  `{"id":"42","name":"ann"}`,
	}
	all := Providers(func(string) string { return "key" }, "https://x.test")
	if len(all) != len(replies) {
		t.Fatalf("got %d providers", len(all))
	}
	for _, p := range all {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Path == "/token" {
				if r.FormValue("code") != "code" || r.FormValue("code_verifier") != "verifier" || r.FormValue("client_secret") != "key" {
					t.Errorf("%s: bad token request %v", p.Name, r.Form)
				}
				w.Write([]byte(`{"access_token":"tok","token_type":"bearer"}`))
				return
			}
			want := "Bearer tok"
			if p.Name == "yandex" {
				want = "OAuth tok"
			}
			if got := r.Header.Get("Authorization"); got != want {
				t.Errorf("%s: Authorization %q", p.Name, got)
			}
			w.Write([]byte(replies[p.Name]))
		}))
		p.Config.Endpoint.TokenURL, p.UserURL = srv.URL+"/token", srv.URL+"/user"
		id, err := p.Exchange(t.Context(), "code", "verifier")
		if err != nil || id.Subject != "42" || id.Name != "ann" {
			t.Errorf("%s: got %+v %v", p.Name, id, err)
		}
		u, _ := url.Parse(p.AuthURL("st", "verifier"))
		if q := u.Query(); q.Get("state") != "st" || q.Get("code_challenge_method") != "S256" {
			t.Errorf("%s: auth URL %s", p.Name, u)
		}
		srv.Close()
	}
}
