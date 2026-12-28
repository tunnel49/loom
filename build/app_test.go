package build_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

var session = strings.Join(threeLines, "\n")

// noSecrets checks that no warning, and no error of the flow, has a token in it.
func noSecrets(t *testing.T, f *fakeGitHub, err error) {
	t.Helper()
	texts := f.warned()
	if err != nil {
		texts = append(texts, err.Error())
	}
	for _, text := range texts {
		for _, secret := range f.app.secrets() {
			if strings.Contains(text, secret) {
				t.Errorf("%q has a token in it", text)
			}
		}
	}
}

// Scenario: An issue in dialekt (spec agent-sessions).
func TestTheSessionInDialekt(t *testing.T) {
	f := &fakeGitHub{app: &appFake{}, logs: map[int]string{101: logOf(threeLines...)}}
	_, err := runIn(t, "dialekt", f)
	if err != nil {
		t.Fatal(err)
	}
	hasSession(t, f, "dialekt", 41, []string{"implement run 101"}, session)
	noWarning(t, f)
	p := f.app
	if !slices.Equal(p.calls, []string{"identity", "installation", "token"}) || !slices.Equal(p.repos, []string{"dialekt"}) {
		t.Errorf("the calls were %q for %q", p.calls, p.repos)
	}
	if len(p.scopes) != 1 || len(p.scopes[0]) != 2 || p.scopes[0]["permissions"].(map[string]any)["issues"] != "write" ||
		len(p.scopes[0]["permissions"].(map[string]any)) != 1 {
		t.Errorf("the token was asked for %v", p.scopes)
	}
	if !slices.Equal(p.used, []string{"app-token-1"}) {
		t.Errorf("the artifacts were asked with %q", p.used)
	}
	noSecrets(t, f, err)
}

// Scenario: An issue in dialekt (spec agent-sessions), for a session of several parts and a job that is lost between two:
// the next job signs in itself, lists the artifacts with the App's token, and each part is there once.
func TestAJobThatIsLostBetweenPartsSignsInAgain(t *testing.T) {
	lines := sessionOfSize(1_400_000)
	f := &fakeGitHub{app: &appFake{}, lostAfter: 1, logs: map[int]string{101: logOf(lines...)}}
	if _, err := runIn(t, "dialekt", f); err != nil {
		t.Fatal(err)
	}
	hasSession(t, f, "dialekt", 41, []string{"implement run 101 part 1 of 2", "implement run 101 part 2 of 2"}, strings.Join(lines, "\n"))
	noWarning(t, f)
	if n := len(f.app.tokens); n != 2 || f.lists == 0 {
		t.Errorf("%d tokens and %d lists, want 2 tokens and a list", n, f.lists)
	}
	for _, token := range f.app.used {
		if !slices.Contains(f.app.tokens, token) {
			t.Errorf("an artifact was asked with %q", token)
		}
	}
}

// Scenario: A build that outlasts a token (spec agent-sessions).
func TestABuildThatOutlastsAToken(t *testing.T) {
	f := &fakeGitHub{app: &appFake{}, logs: map[int]string{101: logOf(threeLines[:1]...), 102: logOf(threeLines[1:]...)}}
	if _, err := runIn(t, "loom-e2e", f); err != nil {
		t.Fatal(err)
	}
	hasSession(t, f, "loom-e2e", 41, []string{"implement run 101", "review run 102"}, threeLines[0]+strings.Join(threeLines[1:], "\n"))
	noWarning(t, f)
	if want := []string{"app-token-1", "app-token-2"}; !slices.Equal(f.app.used, want) {
		t.Errorf("the artifacts were saved with %q, want %q", f.app.used, want)
	}
	if !slices.Equal(f.app.identities, []string{"identity-token-1", "identity-token-2"}) {
		t.Errorf("identity tokens %q", f.app.identities)
	}
}

// Scenario: An issue in loom (spec agent-sessions).
func TestTheSessionInLoomNeedsNoApp(t *testing.T) {
	f := &fakeGitHub{app: &appFake{}, logs: map[int]string{101: logOf(threeLines...)}}
	if _, err := runIn(t, "loom", f); err != nil {
		t.Fatal(err)
	}
	hasSession(t, f, "loom", 41, []string{"implement run 101"}, session)
	noWarning(t, f)
	if len(f.app.calls) != 0 {
		t.Errorf("GitHub was asked %q", f.app.calls)
	}
}

// Scenario: No App in the settings (spec agent-sessions).
func TestNoAppInTheSettings(t *testing.T) {
	f := &fakeGitHub{app: &appFake{noClientID: true}, logs: map[int]string{101: logOf(threeLines...)}}
	if _, err := runIn(t, "loom-e2e", f); err != nil {
		t.Fatal(err)
	}
	warnedWith(t, f, "implement", "loom-e2e#41", "Resource not accessible by integration", runURL(101))
	if len(f.app.calls) != 0 || !slices.Equal(f.app.used, []string{"a-token"}) {
		t.Errorf("GitHub was asked %q, artifacts with %q", f.app.calls, f.app.used)
	}
}

// Scenario: An issue in dialekt (spec agent-sessions): a log without a session doesn't sign in.
func TestNoSessionNoSignIn(t *testing.T) {
	f := &fakeGitHub{app: &appFake{}, logs: map[int]string{101: logOf()}}
	if _, err := runIn(t, "loom-e2e", f); err != nil {
		t.Fatal(err)
	}
	noWarning(t, f)
	if len(f.app.calls) != 0 {
		t.Errorf("GitHub was asked %q", f.app.calls)
	}
}

// Scenario: The App isn't installed (spec agent-sessions), and a refusal of each other call.
func TestASignInThatIsRefused(t *testing.T) {
	for _, stage := range []string{"identity", "installation", "token"} {
		f := &fakeGitHub{app: &appFake{answers: map[string][]artifactAnswer{stage: {{status: 404, message: "Not Found"}}}},
			logs: map[int]string{101: logOf(threeLines...)}}
		_, err := runIn(t, "loom-e2e", f)
		if err != nil {
			t.Fatalf("%s: %v", stage, err)
		}
		warnedWith(t, f, "implement", "loom-e2e#41", runURL(101), "sign-in", "Not Found")
		if n := strings.Count(strings.Join(f.app.calls, " "), stage); n != 1 {
			t.Errorf("%s was asked %d times, want once", stage, n)
		}
		if names, _ := f.saved("loom-e2e", 41); len(names) != 0 {
			t.Errorf("%s: saved %q", stage, names)
		}
		noSecrets(t, f, err)
	}
}

// Scenario: GitHub throttles the sign-in (spec agent-sessions), and a 503 to each of the three calls, each of which begins
// anew with an identity token.
func TestAThrottledSignIn(t *testing.T) {
	for _, stage := range []string{"identity", "installation", "token"} {
		for _, a := range []artifactAnswer{{status: 429, message: "slow down", retryAfter: 60}, {status: 503, message: "Unavailable"}} {
			f := &fakeGitHub{clock: new(virtualClock), app: &appFake{answers: map[string][]artifactAnswer{stage: {a}}},
				logs: map[int]string{101: logOf(threeLines...)}}
			if _, err := runIn(t, "loom-e2e", f); err != nil {
				t.Fatal(err)
			}
			hasSession(t, f, "loom-e2e", 41, []string{"implement run 101"}, session)
			noWarning(t, f)
			p := f.app
			var times []time.Time
			for i, c := range p.calls {
				if c == stage {
					times = append(times, p.at[i])
				}
			}
			if len(times) != 2 || a.retryAfter > 0 && times[1].Sub(times[0]) < 60*time.Second {
				t.Errorf("%s was asked at %v, want twice and 60 seconds apart", stage, times)
			}
			if want := map[bool]int{false: 1, true: 2}[stage != "identity"]; len(p.identities) != want {
				t.Errorf("%s: %d identity tokens, want %d: a new try begins with a new one", stage, len(p.identities), want)
			}
			if len(p.tokens) != 1 {
				t.Errorf("%s: %d tokens", stage, len(p.tokens))
			}
		}
	}
}

// Scenario: GitHub throttles the sign-in (spec agent-sessions): a GitHub that says nothing is asked again, in one try of
// the Activity, so Temporal doesn't take the job for lost.
func TestASignInGitHubIsSilentAbout(t *testing.T) {
	for _, stage := range []string{"identity", "installation", "token"} {
		f := &fakeGitHub{patience: 300 * time.Millisecond,
			app:  &appFake{answers: map[string][]artifactAnswer{stage: {{status: 200, silent: 3 * time.Second}}}},
			logs: map[int]string{101: logOf(threeLines...)}}
		tries := 0
		began := time.Now()
		_, err := runIn(t, "loom-e2e", f, func(env *testsuite.TestWorkflowEnvironment) {
			env.SetOnActivityStartedListener(func(info *activity.Info, _ context.Context, args converter.EncodedValues) {
				var s build.Session
				if info.ActivityType.Name == "Save the session" && args.Get(&s) == nil && s.Run == 101 {
					tries++
				}
			})
		})
		if err != nil {
			t.Fatal(err)
		}
		if tries != 1 || time.Since(began) >= 3*time.Second {
			t.Errorf("%s: %d tries, took %v", stage, tries, time.Since(began))
		}
		hasSession(t, f, "loom-e2e", 41, []string{"implement run 101"}, session)
		noWarning(t, f)
	}
}

// Scenario: GitHub throttles the sign-in (spec agent-sessions): after 10 minutes of failures the flow goes on, and the
// warning has GitHub's last message.
func TestASignInThatFailsForTenMinutes(t *testing.T) {
	var fails []artifactAnswer
	for range 100 {
		fails = append(fails, artifactAnswer{status: 503, message: "still down"})
	}
	f := &fakeGitHub{clock: new(virtualClock), app: &appFake{answers: map[string][]artifactAnswer{"installation": fails}},
		logs: map[int]string{101: logOf(threeLines...)}}
	_, err := runIn(t, "loom-e2e", f)
	if err != nil {
		t.Fatal(err)
	}
	warnedWith(t, f, "sign-in", "still down", "loom-e2e#41")
	if n := len(f.app.calls); n < 10 || n >= 100 {
		t.Errorf("%d calls", n)
	}
	noSecrets(t, f, err)
}

// Scenario: Nobody can read the tokens (spec agent-sessions): a session that is saved, a sign-in that is refused and an
// artifact that is refused.
func TestNobodyCanReadTheTokens(t *testing.T) {
	f := &fakeGitHub{app: &appFake{}, logs: map[int]string{101: logOf(threeLines...)},
		answers: []artifactAnswer{{status: 422, message: "Validation Failed"}}}
	_, err := runIn(t, "loom-e2e", f)
	warnedWith(t, f, "Validation Failed")
	noSecrets(t, f, err)
	if len(f.app.secrets()) < 3 {
		t.Errorf("no tokens were made")
	}
	g := &fakeGitHub{app: &appFake{}, logs: map[int]string{101: logOf(threeLines...)}}
	_, err = runIn(t, "loom-e2e", g)
	noWarning(t, g)
	noSecrets(t, g, err)
}

// Scenario: A sign-in that fails is a warning (spec agent-sessions): a token that GitHub has just made may get a 401 for a
// few seconds, so it is tried again.
func TestANewTokenThatIsNotKnownYet(t *testing.T) {
	f := &fakeGitHub{clock: new(virtualClock), app: &appFake{stale: 3}, logs: map[int]string{101: logOf(threeLines...)}}
	if _, err := runIn(t, "loom-e2e", f); err != nil {
		t.Fatal(err)
	}
	hasSession(t, f, "loom-e2e", 41, []string{"implement run 101"}, session)
	noWarning(t, f)
	if f.app.staleSeen != 3 || len(f.app.tokens) != 1 {
		t.Errorf("%d refusals, %d tokens", f.app.staleSeen, len(f.app.tokens))
	}
}

// A 401 that lasts is final after a few seconds, and the warning has GitHub's message.
func TestANewTokenThatIsRefusedForGood(t *testing.T) {
	f := &fakeGitHub{clock: new(virtualClock), app: &appFake{always401: true}, logs: map[int]string{101: logOf(threeLines...)}}
	if _, err := runIn(t, "loom-e2e", f); err != nil {
		t.Fatal(err)
	}
	warnedWith(t, f, "implement", "loom-e2e#41", "Bad credentials")
	if n := f.app.staleSeen; n < 2 || n > 6 {
		t.Errorf("%d tries, want a few within 5 seconds", n)
	}
}

// A 401 to the job's own token is final at once.
func TestAnOwnTokenThatIsRefusedIsFinal(t *testing.T) {
	f := &fakeGitHub{clock: new(virtualClock), app: &appFake{noClientID: true, always401: true}, logs: map[int]string{101: logOf(threeLines...)}}
	if _, err := runIn(t, "loom-e2e", f); err != nil {
		t.Fatal(err)
	}
	if n := len(f.app.used); n != 1 {
		t.Errorf("%d requests with the job's token, want 1", n)
	}
}

// The request for the identity token has no body.
func TestTheIdentityRequestHasNoBody(t *testing.T) {
	f := &fakeGitHub{app: &appFake{}, logs: map[int]string{101: logOf(threeLines...)}}
	if _, err := runIn(t, "loom-e2e", f); err != nil {
		t.Fatal(err)
	}
	if len(f.app.bodies) != 1 || f.app.bodies[0] != 0 {
		t.Errorf("body lengths %v, want one of 0", f.app.bodies)
	}
}
