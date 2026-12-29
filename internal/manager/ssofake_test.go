package manager

// A sign-in provider for the tests, with keys of its own, and a browser that
// goes there and back.

import (
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"maps"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	fakeClient = "hassfleet-client"
	fakeSecret = "the-client-secret-of-the-fake"
	fakeBase   = "http://hassfleet.example.test"
)

var b64 = base64.RawURLEncoding

type fakeGrant struct {
	nonce, challenge, redirect string
	claims                     map[string]any
}

type fakeIDP struct {
	*httptest.Server
	key, other *rsa.PrivateKey

	mu     sync.Mutex
	codes  map[string]fakeGrant
	tokens map[string]map[string]any // by access token: user info
	issued int

	// What a test changes to make it misbehave.
	algs      []string                    // of the discovery document
	noKeys    bool                        // publishes no signing key
	noInfo    bool                        // user info answers with an error
	reuseCode bool                        // takes a code more than once
	alg       string                      // of the ID token: RS256, HS256 or none
	wrongKey  bool                        // signs with a key it does not publish
	mangle    func(claims map[string]any) // of the ID token
}

func newFakeIDP(t *testing.T) *fakeIDP {
	t.Helper()
	key := func() *rsa.PrivateKey {
		k, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	p := &fakeIDP{key: key(), other: key(), codes: map[string]fakeGrant{}, tokens: map[string]map[string]any{},
		algs: []string{"RS256"}, alg: "RS256"}
	p.Server = httptest.NewServer(http.HandlerFunc(p.serve))
	t.Cleanup(p.Close)
	return p
}

// issuer ends in a slash, as Authentik's does.
func (p *fakeIDP) issuer() string { return p.URL + "/application/o/hassfleet/" }

func (p *fakeIDP) serve(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	switch r.URL.Path {
	case "/application/o/hassfleet/.well-known/openid-configuration":
		writeJSON(w, 200, map[string]any{"issuer": p.issuer(), "authorization_endpoint": p.URL + "/authorize",
			"token_endpoint": p.URL + "/token", "userinfo_endpoint": p.URL + "/userinfo", "jwks_uri": p.URL + "/keys",
			"id_token_signing_alg_values_supported": p.algs})
	case "/keys":
		keys := []any{}
		if !p.noKeys {
			keys = append(keys, map[string]string{"kty": "RSA", "kid": "k1", "use": "sig", "alg": "RS256",
				"n": b64.EncodeToString(p.key.N.Bytes()), "e": b64.EncodeToString(big.NewInt(int64(p.key.E)).Bytes())})
		}
		writeJSON(w, 200, map[string]any{"keys": keys})
	case "/token":
		id, secret, _ := r.BasicAuth()
		if id != fakeClient || secret != fakeSecret {
			writeJSON(w, 401, map[string]string{"error": "invalid_client"})
			return
		}
		code := r.PostFormValue("code")
		g, ok := p.codes[code]
		if !p.reuseCode {
			delete(p.codes, code)
		}
		sum := sha256.Sum256([]byte(r.PostFormValue("code_verifier")))
		if !ok || g.redirect != r.PostFormValue("redirect_uri") || b64.EncodeToString(sum[:]) != g.challenge {
			writeJSON(w, 400, map[string]string{"error": "invalid_grant"})
			return
		}
		p.issued++
		access := "access-" + randomToken(12)
		p.tokens[access] = g.claims
		claims := map[string]any{"iss": p.issuer(), "aud": fakeClient, "exp": time.Now().Add(time.Minute).Unix(),
			"iat": time.Now().Unix(), "nonce": g.nonce}
		for k, v := range g.claims {
			if k != "userinfo" {
				claims[k] = v
			}
		}
		if p.mangle != nil {
			p.mangle(claims)
		}
		writeJSON(w, 200, map[string]any{"access_token": access, "token_type": "Bearer", "id_token": p.sign(claims)})
	case "/userinfo":
		if p.noInfo {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		claims := p.tokens[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")]
		info, _ := claims["userinfo"].(map[string]any)
		out := map[string]any{"sub": claims["sub"]}
		maps.Copy(out, info)
		writeJSON(w, 200, out)
	default:
		http.NotFound(w, r)
	}
}

func (p *fakeIDP) sign(claims map[string]any) string {
	part := func(v any) string {
		raw, _ := json.Marshal(v)
		return b64.EncodeToString(raw)
	}
	input := part(map[string]string{"alg": p.alg, "kid": "k1", "typ": "JWT"}) + "." + part(claims)
	switch p.alg {
	case "none":
		return input + "."
	case "HS256":
		mac := hmac.New(sha256.New, []byte(fakeSecret))
		mac.Write([]byte(input))
		return input + "." + b64.EncodeToString(mac.Sum(nil))
	}
	key := p.key
	if p.wrongKey {
		key = p.other
	}
	sum := sha256.Sum256([]byte(input))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		panic(err)
	}
	return input + "." + b64.EncodeToString(sig)
}

// authorize is the person signing in at the provider: it takes the address
// HassFleet sent the browser to and returns the path the browser comes back on.
func (p *fakeIDP) authorize(t *testing.T, location string, claims map[string]any) string {
	t.Helper()
	u, err := url.Parse(location)
	if err != nil || !strings.HasPrefix(location, p.URL+"/authorize?") {
		t.Fatalf("not sent to the provider: %q", location)
	}
	q := u.Query()
	for name, want := range map[string]string{"response_type": "code", "client_id": fakeClient, "code_challenge_method": "S256",
		"redirect_uri": fakeBase + "/api/sso/callback"} {
		if q.Get(name) != want {
			t.Fatalf("%s is %q, want %q", name, q.Get(name), want)
		}
	}
	if len(q.Get("state")) < 30 || len(q.Get("nonce")) < 30 || len(q.Get("code_challenge")) != 43 {
		t.Fatalf("state, nonce or challenge missing: %s", u.RawQuery)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	code := "code-" + randomToken(12)
	p.codes[code] = fakeGrant{nonce: q.Get("nonce"), challenge: q.Get("code_challenge"), redirect: q.Get("redirect_uri"), claims: claims}
	return "/api/sso/callback?" + url.Values{"code": {code}, "state": {q.Get("state")}}.Encode()
}

// person is what the provider says of someone.
func person(sub, name string, groups ...string) map[string]any {
	list := []any{}
	for _, g := range groups {
		list = append(list, g)
	}
	return map[string]any{"sub": sub, "preferred_username": name, "email": name + "@example.com", "email_verified": false, "groups": list}
}

// ---- the browser ----------------------------------------------------------------

// webBrowser keeps cookies as a browser does, as far as that matters here.
type webBrowser struct {
	h       http.Handler
	cookies map[string]string
}

func newWebBrowser(h http.Handler) *webBrowser {
	return &webBrowser{h: h, cookies: map[string]string{}}
}

// do sends a request. The session cookie is SameSite=Strict, so it does not
// come along on the way back from the provider.
func (b *webBrowser) do(method, path, body string, headers ...string) *httptest.ResponseRecorder {
	var list []string
	for name, value := range b.cookies {
		if name == cookiePlain && strings.HasPrefix(path, ssoCallbackPath) {
			continue
		}
		list = append(list, name+"="+value)
	}
	w := from(b.h, "192.0.2.7", method, path, body, append([]string{"Cookie", strings.Join(list, "; ")}, headers...)...)
	for _, c := range w.Result().Cookies() {
		if c.MaxAge < 0 {
			delete(b.cookies, c.Name)
		} else {
			b.cookies[c.Name] = c.Value
		}
	}
	return w
}
