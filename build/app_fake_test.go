package build_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
)

const (
	requestSecret  = "request-secret-0xA"
	sessionsClient = "Iv1.sessions"
)

// appFake is the App that signs the Flow in, and the three calls that do it. Every answer it gives for a stage ("identity",
// "installation" or "token") comes first from that stage's answers.
type appFake struct {
	noClientID bool                        // the job has no SESSIONS_CLIENT_ID
	answers    map[string][]artifactAnswer // the first answers of each stage, then it answers as it should
	calls      []string                    // the stages that were asked, in order
	identities []string                    // the identity tokens that were given
	tokens     []string                    // the App's tokens that were given
	scopes     []map[string]any            // the body of each request for the App's token
	repos      []string                    // the repositories that the App was asked for
	used       []string                    // the token of each request for artifacts of another repository
	stale      int                         // the first requests for artifacts with the App's token get 401, as if it were too new
	staleSeen  int                         // how many did
	always401  bool                        // every request for artifacts gets 401
	bodies     []int                       // the length of the body of each request for the identity token
	at         []time.Time                 // when each call came, by f.clock
}

func (p *appFake) serve(f *fakeGitHub, w http.ResponseWriter, r *http.Request) bool {
	path := r.URL.Path
	parts := strings.Split(path, "/")
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	stage := ""
	switch {
	case path == "/oidc":
		stage = "identity"
	case len(parts) == 5 && parts[1] == "repos" && parts[4] == "installation":
		stage = "installation"
	case len(parts) == 5 && parts[1] == "app" && parts[4] == "access_tokens":
		stage = "token"
	case len(parts) == 7 && parts[1] == "repos" && parts[3] != "loom" && parts[6] == "artifacts":
		p.used = append(p.used, token)
		if !slices.Contains(p.tokens, token) {
			answer(w, 403, map[string]any{"message": "Resource not accessible by integration"})
			return true
		}
		if p.always401 || p.stale > p.staleSeen {
			p.staleSeen++
			answer(w, 401, map[string]any{"message": "Bad credentials"})
			return true
		}
		return f.serveSessions(w, r)
	default:
		return false
	}
	p.calls = append(p.calls, stage)
	if f.clock != nil {
		p.at = append(p.at, f.clock.now())
	}
	if q := p.answers[stage]; len(q) > 0 {
		a := q[0]
		p.answers[stage] = q[1:]
		if a.silent > 0 {
			f.mu.Unlock()
			sleepFor(a.silent)
			f.mu.Lock()
		}
		if a.retryAfter > 0 {
			w.Header().Set("Retry-After", fmt.Sprint(a.retryAfter))
		}
		answer(w, a.status, map[string]any{"message": a.message})
		return true
	}
	switch stage {
	case "identity":
		body, _ := io.ReadAll(r.Body)
		p.bodies = append(p.bodies, len(body))
		q := r.URL.Query()
		if token != requestSecret || q.Get("x") != "1" || q.Get("audience") != "https://github.com/login/oauth" || r.Method != "GET" {
			answer(w, 401, map[string]any{"message": "bad identity request"})
			return true
		}
		id := fmt.Sprint("identity-token-", len(p.identities)+1)
		p.identities = append(p.identities, id)
		answer(w, 200, map[string]any{"value": id})
	case "installation":
		if r.Method != "GET" || r.URL.Query().Get("client_id") != sessionsClient || !p.identified(token) {
			answer(w, 401, map[string]any{"message": "Bad credentials"})
			return true
		}
		answer(w, 200, map[string]any{"id": 77})
	case "token":
		var body map[string]any
		if r.Method != "POST" || parts[3] != "77" || r.URL.Query().Get("client_id") != sessionsClient || !p.identified(token) ||
			json.NewDecoder(r.Body).Decode(&body) != nil {
			answer(w, 401, map[string]any{"message": "Bad credentials"})
			return true
		}
		p.scopes = append(p.scopes, body)
		for _, repo := range body["repositories"].([]any) {
			p.repos = append(p.repos, repo.(string))
		}
		t := fmt.Sprint("app-token-", len(p.tokens)+1)
		p.tokens = append(p.tokens, t)
		answer(w, 201, map[string]any{"token": t, "expires_at": "2026-12-24T06:00:00Z"})
	}
	return true
}

// identified says whether the token is an identity token that was given and is the latest one.
func (p *appFake) identified(token string) bool {
	return len(p.identities) > 0 && token == p.identities[len(p.identities)-1]
}

// secrets are all that no log, warning or error may have.
func (p *appFake) secrets() []string {
	return append(append([]string{requestSecret}, p.identities...), p.tokens...)
}
