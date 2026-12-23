package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

// Provider is one social login.
type Provider struct {
	Name     string
	Config   oauth2.Config
	UserURL  string
	header   string // Authorization scheme for UserURL
	idField  string
	nameKeys []string
}

// Identity is what we keep from the provider. Email addresses are not requested
// or stored.
type Identity struct {
	Subject string
	Name    string
}

func providers() []*Provider {
	return []*Provider{
		{
			Name:     "github",
			Config:   endpoint("https://github.com/login/oauth/authorize", "https://github.com/login/oauth/access_token"),
			UserURL:  "https://api.github.com/user",
			idField:  "id",
			nameKeys: []string{"login"},
		},
		{
			Name:     "google",
			Config:   endpoint("https://accounts.google.com/o/oauth2/v2/auth", "https://oauth2.googleapis.com/token", "openid", "profile"),
			UserURL:  "https://openidconnect.googleapis.com/v1/userinfo",
			idField:  "sub",
			nameKeys: []string{"name"},
		},
		{
			Name:     "yandex",
			Config:   endpoint("https://oauth.yandex.com/authorize", "https://oauth.yandex.com/token", "login:info"),
			UserURL:  "https://login.yandex.ru/info?format=json",
			header:   "OAuth",
			idField:  "id",
			nameKeys: []string{"display_name", "login"},
		},
		{
			Name: "microsoft",
			Config: endpoint("https://login.microsoftonline.com/common/oauth2/v2.0/authorize",
				"https://login.microsoftonline.com/common/oauth2/v2.0/token", "openid", "profile"),
			UserURL:  "https://graph.microsoft.com/oidc/userinfo",
			idField:  "sub",
			nameKeys: []string{"name"},
		},
		{
			Name:     "facebook",
			Config:   endpoint("https://www.facebook.com/v27.0/dialog/oauth", "https://graph.facebook.com/v27.0/oauth/access_token", "public_profile"),
			UserURL:  "https://graph.facebook.com/v27.0/me?fields=id,name",
			idField:  "id",
			nameKeys: []string{"name"},
		},
	}
}

func endpoint(auth, token string, scopes ...string) oauth2.Config {
	return oauth2.Config{
		Endpoint: oauth2.Endpoint{AuthURL: auth, TokenURL: token, AuthStyle: oauth2.AuthStyleInParams},
		Scopes:   scopes,
	}
}

// Providers returns those with keys in the environment: for example
// GITHUB_CLIENT_ID and GITHUB_CLIENT_SECRET.
func Providers(getenv func(string) string, publicURL string) []*Provider {
	var on []*Provider
	for _, p := range providers() {
		prefix := strings.ToUpper(p.Name)
		p.Config.ClientID = getenv(prefix + "_CLIENT_ID")
		p.Config.ClientSecret = getenv(prefix + "_CLIENT_SECRET")
		if p.Config.ClientID == "" || p.Config.ClientSecret == "" {
			continue
		}
		p.Config.RedirectURL = publicURL + "/api/auth/" + p.Name + "/callback"
		on = append(on, p)
	}
	return on
}

func (p *Provider) AuthURL(state, verifier string) string {
	return p.Config.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier))
}

var client = &http.Client{Timeout: 10 * time.Second}

// Exchange trades the code for the user's identity. The access token is used
// once and thrown away.
func (p *Provider) Exchange(ctx context.Context, code, verifier string) (*Identity, error) {
	ctx = context.WithValue(ctx, oauth2.HTTPClient, client)
	token, err := p.Config.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		var re *oauth2.RetrieveError
		if errors.As(err, &re) { // the full error quotes the response body
			return nil, fmt.Errorf("%s token: status %d %s", p.Name, re.Response.StatusCode, re.ErrorCode)
		}
		return nil, withoutURL(err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.UserURL, nil)
	if err != nil {
		return nil, err
	}
	scheme := p.header
	if scheme == "" {
		scheme = "Bearer"
	}
	req.Header.Set("Authorization", scheme+" "+token.AccessToken)
	req.Header.Set("Accept", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return nil, withoutURL(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s user info: status %d", p.Name, res.StatusCode)
	}
	return p.parse(io.LimitReader(res.Body, 1<<20))
}

func withoutURL(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}

func (p *Provider) parse(r io.Reader) (*Identity, error) {
	var m map[string]any
	dec := json.NewDecoder(r)
	dec.UseNumber() // GitHub IDs are numbers
	if err := dec.Decode(&m); err != nil {
		return nil, err
	}
	id := &Identity{}
	switch v := m[p.idField].(type) {
	case string:
		id.Subject = v
	case json.Number:
		id.Subject = v.String()
	}
	if id.Subject == "" {
		return nil, fmt.Errorf("%s user info has no id", p.Name)
	}
	for _, k := range p.nameKeys {
		if v, _ := m[k].(string); v != "" {
			id.Name = v
			break
		}
	}
	return id, nil
}
