package designpage_test

import (
	"encoding/base64"
	"encoding/binary"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/designpage"
)

const (
	prURL        = "https://github.com/tunnel49/loom/pull/632"
	soundSamples = 2400 // each stand-in sentence is 0.1 s
)

const defaultSettings = `
others:
  - {voice: am_michael}
  - {voice: bm_george}
`

type call struct {
	sid, scale, text string
	args             []string
}

type env struct {
	t        *testing.T
	dir      string
	log      string
	settings string
	page     string
	args     []string // after the page to write: the title, if one is given
}

// wavFixture is a valid WAV of soundSamples samples.
func wavFixture() []byte {
	pcm := make([]byte, soundSamples*2)
	h := make([]byte, 44)
	copy(h, "RIFF")
	binary.LittleEndian.PutUint32(h[4:], uint32(36+len(pcm)))
	copy(h[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(h[16:], 16)
	binary.LittleEndian.PutUint16(h[20:], 1)
	binary.LittleEndian.PutUint16(h[22:], 1)
	binary.LittleEndian.PutUint32(h[24:], 24000)
	binary.LittleEndian.PutUint32(h[28:], 48000)
	binary.LittleEndian.PutUint16(h[32:], 2)
	binary.LittleEndian.PutUint16(h[34:], 16)
	copy(h[36:], "data")
	binary.LittleEndian.PutUint32(h[40:], uint32(len(pcm)))
	return append(h, pcm...)
}

// newEnv makes stand-ins for the two programs on a PATH of their own. The speech stand-in logs its
// arguments, one a line and ended by a line "--", and copies a WAV; the ffmpeg stand-in copies its input.
func newEnv(t *testing.T, settings string) *env {
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	os.MkdirAll(bin, 0o755)
	e := &env{t: t, dir: dir, log: filepath.Join(dir, "calls.log"), settings: settings, page: filepath.Join(dir, "page.html")}
	os.WriteFile(filepath.Join(dir, "fixture.wav"), wavFixture(), 0o644)
	e.program("sherpa-onnx-offline-tts", `
printf '%s\n' "$@" >> '`+e.log+`'; echo -- >> '`+e.log+`'
for a; do case "$a" in --output-filename=*) out="${a#--output-filename=}";; esac; done
cp '`+dir+`/fixture.wav' "$out"
`)
	e.program("ffmpeg", `
while [ $# -gt 0 ]; do case "$1" in -i) in="$2";; esac; last="$1"; shift; done
cp "$in" "$last"
`)
	return e
}

func (e *env) program(name, body string) {
	if err := os.WriteFile(filepath.Join(e.dir, "bin", name), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) run(design string, extra ...string) error {
	e.t.Helper()
	dp := filepath.Join(e.dir, "design.md")
	os.WriteFile(dp, []byte(design), 0o644)
	sp := filepath.Join(e.dir, "settings.yaml")
	os.WriteFile(sp, []byte(e.settings), 0o644)
	getenv := func(k string) string {
		switch k {
		case "KOKORO_MODEL":
			return "/model"
		case "PATH":
			return filepath.Join(e.dir, "bin")
		}
		return ""
	}
	return designpage.Run(append([]string{dp, prURL, e.page}, e.args...), getenv, sp)
}

func (e *env) calls() []call {
	b, _ := os.ReadFile(e.log)
	var out []call
	for _, rec := range strings.Split(string(b), "\n--\n") {
		if strings.TrimSpace(rec) == "" {
			continue
		}
		args := strings.Split(rec, "\n")
		c := call{args: args, text: args[len(args)-1]}
		for _, a := range args {
			if v, ok := strings.CutPrefix(a, "--sid="); ok {
				c.sid = v
			}
			if v, ok := strings.CutPrefix(a, "--kokoro-length-scale="); ok {
				c.scale = v
			}
		}
		out = append(out, c)
	}
	return out
}

func (e *env) texts() []string {
	var out []string
	for _, c := range e.calls() {
		out = append(out, c.text)
	}
	return out
}

// samples reads the recording from the page (the ffmpeg stand-in leaves the WAV as it is) and gives its length.
func (e *env) samples() int {
	b, err := os.ReadFile(e.page)
	if err != nil {
		e.t.Fatal(err)
	}
	m := regexp.MustCompile(`data:audio/mpeg;base64,([A-Za-z0-9+/=]+)`).FindSubmatch(b)
	if m == nil {
		e.t.Fatal("no recording in the page")
	}
	raw, _ := base64.StdEncoding.DecodeString(string(m[1]))
	return (len(raw) - 44) / 2
}

func eq(t *testing.T, got, want []string) {
	t.Helper()
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

const wholeDesign = `# Design

## Summary
First summary paragraph.

Second summary paragraph.

## Script
The setting is a build.

- Narrator
- Reviewer

### Scene 1: The reviewer finds a fault
**Narrator:** The build has ended.

**Reviewer:** No.

### Scene 2: It is fixed
**Narrator:** Done.

## Decisions
Not heard.
`

// Scenario: A whole design (spec design-page).
func TestAWholeDesign(t *testing.T) {
	e := newEnv(t, defaultSettings)
	if err := e.run(wholeDesign); err != nil {
		t.Fatal(err)
	}
	eq(t, e.texts(), []string{"First summary paragraph.", "Second summary paragraph.",
		"Scene 1: The reviewer finds a fault", "The build has ended.", "No.", "Scene 2: It is fixed", "Done."})
}

// Scenario: Parts that aren't heard (spec design-page).
func TestPartsThatArentHeard(t *testing.T) {
	e := newEnv(t, defaultSettings)
	design := "## Summary\nSum.\n\n## Script\n### Scene 1: Parts\n" +
		"**Narrator:** Some *slanted* words and `code()` and _under_ here.\n\n" +
		"```mermaid\ngraph TD\n## not a heading\n```\n\n" +
		"Plain words.\n\n*Only italics here.*\n\n_Also italics._\n\n**Narrator:** `just code`.\n\n## Decisions\n"
	if err := e.run(design); err != nil {
		t.Fatal(err)
	}
	eq(t, e.texts(), []string{"Sum.", "Scene 1: Parts", "Some words and and here.", "Plain words."})
}

// Scenario: Parts that aren't heard (spec design-page): a sentence with only punctuation left isn't spoken.
func TestPunctuationOnlyIsNotSpoken(t *testing.T) {
	e := newEnv(t, defaultSettings)
	if err := e.run("## Summary\nSum. `x`. Again.\n\n## Script\n### Scene 1: A\nWord. ... Next.\n"); err != nil {
		t.Fatal(err)
	}
	eq(t, e.texts(), []string{"Sum.", "Again.", "Scene 1: A", "Word.", "Next."})
}

// Scenario: Words with other markup (spec design-page).
func TestWordsWithOtherMarkup(t *testing.T) {
	e := newEnv(t, defaultSettings)
	if err := e.run("## Summary\nA **bold** [link words](https://example.com/x) and snake_case_name here.\n\n## Script\n### Scene 1: A\nB.\n"); err != nil {
		t.Fatal(err)
	}
	eq(t, e.texts()[:1], []string{"A bold link words and snake_case_name here."})
}

// Scenario: A sentence that looks like an option (spec design-page).
func TestASentenceThatLooksLikeAnOption(t *testing.T) {
	e := newEnv(t, defaultSettings)
	if err := e.run("## Summary\n--output-filename=elsewhere.wav\n\n## Script\n### Scene 1: A\nB.\n"); err != nil {
		t.Fatal(err)
	}
	c := e.calls()[0]
	if c.text != "output-filename=elsewhere.wav" {
		t.Errorf("text = %q", c.text)
	}
	n := 0
	for _, a := range c.args {
		if strings.HasPrefix(a, "--output-filename=") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d output options", n)
	}
}

// Case (spec design-page, "A sentence that looks like an option"): in a list.
func TestAnOptionInAList(t *testing.T) {
	e := newEnv(t, defaultSettings)
	if err := e.run("## Summary\n- --output-filename=elsewhere.wav\n\n## Script\n### Scene 1: A\nB.\n"); err != nil {
		t.Fatal(err)
	}
	eq(t, e.texts()[:1], []string{"output-filename=elsewhere.wav"})
}

// Case (spec design-page, "Parts that aren't heard"): italics that start or end with code.
func TestCodeInItalicsIsNotHeard(t *testing.T) {
	e := newEnv(t, defaultSettings)
	if err := e.run("## Summary\nSum.\n\n## Script\n### Scene 1: A\nB.\n\n*A review that uses `gh`*\n\n_`gh` and more_\n"); err != nil {
		t.Fatal(err)
	}
	eq(t, e.texts(), []string{"Sum.", "Scene 1: A", "B."})
}

// Case (spec design-page, "A whole design"): a part of the script that is no scene comes after one.
func TestAPartThatIsNoScene(t *testing.T) {
	e := newEnv(t, defaultSettings)
	if err := e.run("## Summary\nSum.\n\n## Script\n### Scene 1: A\nB.\n\n#### Later\nC.\n\n### Notes\nNot heard.\n"); err != nil {
		t.Fatal(err)
	}
	eq(t, e.texts(), []string{"Sum.", "Scene 1: A", "B.", "C."})
}

// Case (spec design-page, "A design without a summary or script"): a scene's heading in another form.
func TestASceneWithAnotherHeading(t *testing.T) {
	e := newEnv(t, defaultSettings)
	err := e.run("## Summary\nSum.\n\n## Script\n### Scene 1: A\nB.\n\n### Scene 2 - C\nD.\n")
	if err == nil || !strings.Contains(err.Error(), "Scene 2 - C") || len(e.calls()) > 0 {
		t.Errorf("error %v, %d calls; want none and the heading named", err, len(e.calls()))
	}
}

// Case (spec design-page, "A setting that can't be used"): the narrator among the actors.
func TestTheNarratorAmongTheActors(t *testing.T) {
	e := newEnv(t, "actors:\n  Narrator: {voice: bf_emma}\nothers:\n  - {voice: am_michael}\n")
	if err := e.run(wholeDesign); err == nil || !strings.Contains(err.Error(), "actors.Narrator") {
		t.Errorf("error %v, want one that names actors.Narrator", err)
	}
}

// Case (spec design-page, "Actors in two scenes"): two actors without an empty line between them.
func TestActorsOnLinesNextToEachOther(t *testing.T) {
	e := newEnv(t, defaultSettings)
	if err := e.run("## Summary\nSum.\n\n## Script\n### Scene 1: A\n**Agent:** One\nand more.\n**Reviewer:** Two.\n"); err != nil {
		t.Fatal(err)
	}
	c := e.calls()
	eq(t, e.texts()[2:], []string{"One and more.", "Two."})
	if c[2].sid != "16" || c[3].sid != "26" {
		t.Errorf("voices %s and %s, want 16 and 26", c[2].sid, c[3].sid)
	}
}

// Scenario: Two short sentences (spec design-page): and 0.7 seconds before the next paragraph.
func TestTwoShortSentences(t *testing.T) {
	e := newEnv(t, defaultSettings)
	design := "## Summary\nNo. A second run took 2.5 minutes, e.g. this one.\n\n## Script\n### Scene 1: A\nOk.\n"
	if err := e.run(design); err != nil {
		t.Fatal(err)
	}
	eq(t, e.texts(), []string{"No.", "A second run took 2.5 minutes, e.g. this one.", "Scene 1: A", "Ok."})
	want := 4*soundSamples + 7200 + 2*16800
	if got := e.samples(); got != want {
		t.Errorf("samples = %d, want %d", got, want)
	}
}

const twoScenes = `## Summary
S.

## Script
### Scene 1: One
**Narrator:** N1.

**Agent:** A1.

**Reviewer:** R1.

### Scene 2: Two
**Reviewer:** R2.

**Agent:** A2.

**Narrator:** N2.

Unnamed.
`

// Scenario: Actors in two scenes (spec design-page); A paragraph without a name (spec design-page).
func TestActorsInTwoScenes(t *testing.T) {
	e := newEnv(t, defaultSettings)
	if err := e.run(twoScenes); err != nil {
		t.Fatal(err)
	}
	sid := map[string]string{}
	for _, c := range e.calls() {
		sid[c.text] = c.sid
	}
	// am_michael 16, bm_george 26, af_heart 3
	want := map[string]string{"S.": "3", "Scene 1: One": "3", "Scene 2: Two": "3", "N1.": "3", "N2.": "3", "Unnamed.": "3",
		"A1.": "16", "A2.": "16", "R1.": "26", "R2.": "26"}
	for k, v := range want {
		if sid[k] != v {
			t.Errorf("%s: voice %q, want %q", k, sid[k], v)
		}
	}
}

// Scenario: More actors than voices (spec design-page).
func TestMoreActorsThanVoices(t *testing.T) {
	e := newEnv(t, defaultSettings)
	if err := e.run("## Summary\nS.\n\n## Script\n### Scene 1: A\n**X:** x.\n\n**Y:** y.\n\n**Z:** z.\n"); err != nil {
		t.Fatal(err)
	}
	sid := map[string]string{}
	for _, c := range e.calls() {
		sid[c.text] = c.sid
	}
	if sid["z."] != sid["x."] || sid["x."] == sid["y."] {
		t.Errorf("voices %v", sid)
	}
}

// Scenario: An actor in the settings (spec design-page).
func TestAnActorInTheSettings(t *testing.T) {
	e := newEnv(t, "actors:\n  Reviewer: {voice: bf_emma, pace: 1.25}\nothers:\n  - {voice: am_michael}\n")
	if err := e.run("## Summary\nS.\n\n## Script\n### Scene 1: A\n**Reviewer:** One. Two.\n\n**Agent:** Three.\n\n**Reviewer:** Four.\n"); err != nil {
		t.Fatal(err)
	}
	for _, c := range e.calls() {
		switch c.text {
		case "One.", "Two.", "Four.":
			if c.sid != "21" || c.scale != "0.8" {
				t.Errorf("%s: sid %s scale %s", c.text, c.sid, c.scale)
			}
		case "Three.":
			if c.sid != "16" || c.scale != "1" {
				t.Errorf("%s: sid %s scale %s", c.text, c.sid, c.scale)
			}
		}
	}
}

// Scenario: Nothing about the narrator (spec design-page).
func TestNothingAboutTheNarrator(t *testing.T) {
	e := newEnv(t, defaultSettings)
	if err := e.run(wholeDesign); err != nil {
		t.Fatal(err)
	}
	if c := e.calls()[0]; c.sid != "3" || c.scale != "1" {
		t.Errorf("sid %s scale %s", c.sid, c.scale)
	}
}

// Scenario: Loom's own settings (spec design-page).
func TestLoomsOwnSettings(t *testing.T) {
	e := newEnv(t, "")
	own, err := os.ReadFile("../../config/design-page.yaml")
	if err != nil {
		t.Fatal(err)
	}
	e.settings = string(own)
	if err := e.run("## Summary\nS.\n\n## Script\n### Scene 1: A\n**A:** a.\n\n**B:** b.\n\n**C:** c.\n\n**D:** d.\n\n**E:** e.\n"); err != nil {
		t.Fatal(err)
	}
	sid := map[string]string{}
	for _, c := range e.calls() {
		sid[c.text] = c.sid
	}
	if sid["S."] != "3" {
		t.Errorf("narrator %s", sid["S."])
	}
	seen := map[string]bool{"3": true}
	for _, k := range []string{"a.", "b.", "c.", "d.", "e."} {
		if seen[sid[k]] {
			t.Errorf("%s repeats voice %s", k, sid[k])
		}
		seen[sid[k]] = true
	}
}

// Scenario: A setting that can't be used (spec design-page).
func TestASettingThatCantBeUsed(t *testing.T) {
	for name, c := range map[string]struct{ yaml, mention string }{
		"foreign voice": {"narrator: {voice: zf_xiaobei}\nothers: [{voice: am_michael}]\n", "zf_xiaobei"},
		"other voice":   {"others: [{voice: nobody}]\n", "others[0]"},
		"pace zero":     {"narrator: {pace: 0}\nothers: [{voice: am_michael}]\n", "narrator"},
		"pace negative": {"actors: {Rev: {voice: bf_emma, pace: -1}}\nothers: [{voice: am_michael}]\n", "actors.Rev"},
		"unknown":       {"narrater: {voice: af_heart}\nothers: [{voice: am_michael}]\n", "narrater"},
		"no others":     {"narrator: {voice: af_heart}\n", "others"},
		"empty others":  {"others: []\n", "others"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t, c.yaml)
			err := e.run(wholeDesign)
			if err == nil || !strings.Contains(err.Error(), c.mention) {
				t.Fatalf("error %v, want one that names %s", err, c.mention)
			}
			if _, serr := os.Stat(e.page); serr == nil {
				t.Error("a page was made")
			}
			if len(e.calls()) != 0 {
				t.Error("a program was started")
			}
		})
	}
}

const hostile = `</script><script>alert(1)</script><img src=x onerror=alert(1)>`

func pageFor(t *testing.T, design string) string {
	e := newEnv(t, defaultSettings)
	if err := e.run(design); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(e.page)
	return string(b)
}

// Scenario: A page for a pull request (spec design-page).
func TestAPageForAPullRequest(t *testing.T) {
	page := pageFor(t, wholeDesign)
	for _, want := range []string{"<button", `type="range"`, `<audio`, "data:audio/mpeg;base64,", `href="` + prURL + `"`} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %s", want)
		}
	}
	for _, n := range []string{"<button", `type="range"`} {
		if strings.Count(page, n) != 1 {
			t.Errorf("%s not once", n)
		}
	}
	// Every address in the page but the pull request's.
	rest := regexp.MustCompile(`data:audio/mpeg;base64,[A-Za-z0-9+/=]*`).ReplaceAllString(page, "")
	rest = strings.ReplaceAll(rest, prURL, "")
	if regexp.MustCompile(`(?i)https?:|//[a-z]`).MatchString(rest) {
		t.Errorf("the page leads somewhere else: %q", regexp.MustCompile(`(?i)https?:|//[a-z]`).FindString(rest))
	}
	order := []string{"<button", `type="range"`, `<a href="` + prURL + `">loom#632</a>`, "First summary paragraph.", "Scene 1: The reviewer finds a fault", "The build has ended.", "Reviewer</span> No.", "Scene 2: It is fixed"}
	pos := 0
	for _, o := range order {
		i := strings.Index(page[pos:], o)
		if i < 0 {
			t.Fatalf("%q not found in order", o)
		}
		pos += i
	}
	if strings.Contains(page, "Not heard") {
		t.Error("text of Decisions is in the page")
	}
}

// Scenario: A design that holds HTML (spec design-page).
func TestADesignThatHoldsHTML(t *testing.T) {
	h := hostile
	design := "## Summary\n" + h + "\n\n## Script\n### Scene 1: " + h + "\n**" + h + ":** " + h + "\n\n" + h + "\n"
	page := pageFor(t, design)
	plain := pageFor(t, "## Summary\nS.\n\n## Script\n### Scene 1: A\n**B:** c.\n")
	if got := strings.Count(page, "&lt;/script&gt;&lt;script&gt;alert(1)&lt;/script&gt;&lt;img src=x onerror=alert(1)&gt;"); got < 4 {
		t.Errorf("escaped text found %d times", got)
	}
	strip := regexp.MustCompile(`data:audio/mpeg;base64,[A-Za-z0-9+/=]*`)
	for _, tag := range []string{"<script", "<img"} {
		if a, b := strings.Count(strip.ReplaceAllString(page, ""), tag), strings.Count(strip.ReplaceAllString(plain, ""), tag); a != b {
			t.Errorf("%s: %d tags, %d for another design", tag, a, b)
		}
	}
}

// Scenario: A design without a summary or script (spec design-page).
func TestADesignWithoutASummaryOrScript(t *testing.T) {
	for name, c := range map[string]struct{ design, mention string }{
		"no summary":      {"## Script\n### Scene 1: A\nB.\n", "Summary"},
		"no script":       {"## Summary\nS.\n", "Script"},
		"empty summary":   {"## Summary\n*Only italics.*\n\n## Script\n### Scene 1: A\nB.\n", "summary"},
		"no scene":        {"## Summary\nS.\n\n## Script\nJust a setting.\n", "script"},
		"scene is silent": {"## Summary\nS.\n\n## Script\n### Scene 1: A\n*Silent.*\n", "script"},
		"fenced heading":  {"## Summary\nS.\n\n```\n## Script\n### Scene 1: A\nB.\n```\n", "Script"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t, defaultSettings)
			err := e.run(c.design)
			if err == nil || !strings.Contains(err.Error(), c.mention) {
				t.Fatalf("error %v, want one that names %s", err, c.mention)
			}
			if len(e.calls()) != 0 {
				t.Error("a program was started")
			}
			if _, serr := os.Stat(e.page); serr == nil {
				t.Error("a page was made")
			}
		})
	}
}

// Scenario: The speech program fails (spec design-page).
func TestTheSpeechProgramFails(t *testing.T) {
	e := newEnv(t, defaultSettings)
	e.program("sherpa-onnx-offline-tts", `
n=$(cat '`+e.dir+`/n' 2>/dev/null || echo 0); n=$((n+1)); echo $n > '`+e.dir+`/n'
if [ $n -eq 3 ]; then echo "voices.bin does not exist" >&2; exit 1; fi
for a; do case "$a" in --output-filename=*) out="${a#--output-filename=}";; esac; done
cp '`+e.dir+`/fixture.wav' "$out"
`)
	os.WriteFile(e.page, []byte("old page"), 0o644)
	err := e.run(wholeDesign)
	if err == nil || !strings.Contains(err.Error(), "voices.bin does not exist") {
		t.Fatalf("error %v", err)
	}
	if b, _ := os.ReadFile(e.page); string(b) != "old page" {
		t.Error("the earlier page changed")
	}
}

// Scenario: The speech program makes no sound (spec design-page).
func TestTheSpeechProgramMakesNoSound(t *testing.T) {
	for name, body := range map[string]string{"no file": "echo 'nothing said'", "garbage": "echo 'nothing said'; for a; do case \"$a\" in --output-filename=*) echo junk > \"${a#--output-filename=}\";; esac; done"} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t, defaultSettings)
			e.program("sherpa-onnx-offline-tts", body+"\n")
			err := e.run(wholeDesign)
			if err == nil || !strings.Contains(err.Error(), "nothing said") || !strings.Contains(err.Error(), "First summary paragraph.") {
				t.Fatalf("error %v", err)
			}
			if _, serr := os.Stat(e.page); serr == nil {
				t.Error("a page was made")
			}
		})
	}
}

// Scenario: The MP3 can't be made (spec design-page).
func TestTheMP3CantBeMade(t *testing.T) {
	e := newEnv(t, defaultSettings)
	e.program("ffmpeg", "echo 'no libmp3lame' >&2; exit 1\n")
	err := e.run(wholeDesign)
	if err == nil || !strings.Contains(err.Error(), "no libmp3lame") {
		t.Fatalf("error %v", err)
	}
	if _, serr := os.Stat(e.page); serr == nil {
		t.Error("a page was made")
	}
}

// Scenario: Something is missing at the start (spec design-page).
func TestSomethingIsMissingAtTheStart(t *testing.T) {
	e := newEnv(t, defaultSettings)
	dp := filepath.Join(e.dir, "design.md")
	os.WriteFile(dp, []byte(wholeDesign), 0o644)
	sp := filepath.Join(e.dir, "settings.yaml")
	os.WriteFile(sp, []byte(defaultSettings), 0o644)
	bin := filepath.Join(e.dir, "bin")
	empty := t.TempDir()
	cases := map[string]struct {
		args        []string
		model, path string
		mention     string
	}{
		"no design":     {nil, "/m", bin, "usage"},
		"no address":    {[]string{dp}, "/m", bin, "usage"},
		"no page":       {[]string{dp, prURL}, "/m", bin, "usage"},
		"no model":      {[]string{dp, prURL, e.page}, "", bin, "KOKORO_MODEL"},
		"no speech":     {[]string{dp, prURL, e.page}, "/m", empty, "sherpa-onnx-offline-tts"},
		"no ffmpeg":     {[]string{dp, prURL, e.page}, "/m", speechOnly(t, e), "ffmpeg"},
		"other address": {[]string{dp, "javascript:alert(1)", e.page}, "/m", bin, "address"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			err := designpage.Run(c.args, func(k string) string {
				if k == "KOKORO_MODEL" {
					return c.model
				}
				return c.path
			}, sp)
			if err == nil || !strings.Contains(err.Error(), c.mention) {
				t.Fatalf("error %v, want one that names %s", err, c.mention)
			}
			if len(e.calls()) != 0 {
				t.Error("a program was started")
			}
		})
	}
}

func speechOnly(t *testing.T, e *env) string {
	d := t.TempDir()
	if err := os.Symlink(filepath.Join(e.dir, "bin", "sherpa-onnx-offline-tts"), filepath.Join(d, "sherpa-onnx-offline-tts")); err != nil {
		t.Fatal(err)
	}
	return d
}

const plainDesign = "## Summary\nS.\n\n## Script\n### Scene 1: A\n**B:** c.\n"

// named runs the command with the given arguments after the page to write, and gives the page.
func named(t *testing.T, args ...string) string {
	t.Helper()
	e := newEnv(t, defaultSettings)
	e.args = args
	if err := e.run(plainDesign); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(e.page)
	return string(b)
}

// Scenario: A page that names its pull request (spec design-page).
func TestAPageThatNamesItsPullRequest(t *testing.T) {
	page := named(t, "docs: designs can be heard")
	const name = "docs: designs can be heard (#632)"
	for _, want := range []string{"<title>" + name + "</title>", `<a href="` + prURL + `">` + name + `</a>`} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %s", want)
		}
	}
}

// Scenario: A page without a title (spec design-page).
func TestAPageWithoutATitle(t *testing.T) {
	for name, args := range map[string][]string{"left out": nil, "empty": {""}} {
		t.Run(name, func(t *testing.T) {
			page := named(t, args...)
			for _, want := range []string{"<title>loom#632</title>", `<a href="` + prURL + `">loom#632</a>`} {
				if !strings.Contains(page, want) {
					t.Errorf("page lacks %s", want)
				}
			}
		})
	}
}

// Scenario: A title that holds HTML (spec design-page).
func TestATitleThatHoldsHTML(t *testing.T) {
	const title = "</title><script>alert(1)</script>"
	page := named(t, title)
	plain := named(t, "docs: another")
	if !strings.Contains(page, "&lt;/title&gt;&lt;script&gt;alert(1)&lt;/script&gt; (#632)") {
		t.Errorf("the title isn't shown as text")
	}
	if strings.Contains(page, title) {
		t.Error("the title is in the page unescaped")
	}
	strip := regexp.MustCompile(`data:audio/mpeg;base64,[A-Za-z0-9+/=]*`)
	for _, tag := range []string{"<script", "</title", "<title"} {
		if a, b := strings.Count(strip.ReplaceAllString(page, ""), tag), strings.Count(strip.ReplaceAllString(plain, ""), tag); a != b {
			t.Errorf("%s: %d times, %d for another title", tag, a, b)
		}
	}
}

// Scenario: An address that isn't a pull request's (spec design-page).
func TestAnAddressThatIsNoPullRequests(t *testing.T) {
	for _, address := range []string{
		"https://github.com/tunnel49/loom/issues/632", "https://example.com/tunnel49/loom/pull/632",
		"https://github.com.evil.example/tunnel49/loom/pull/632", "https://github.com/tunnel49/loom/pull/632/files",
	} {
		e := newEnv(t, defaultSettings)
		dp, sp := filepath.Join(e.dir, "design.md"), filepath.Join(e.dir, "settings.yaml")
		os.WriteFile(dp, []byte(plainDesign), 0o644)
		os.WriteFile(sp, []byte(defaultSettings), 0o644)
		err := designpage.Run([]string{dp, address, e.page, "A title"}, func(k string) string {
			if k == "KOKORO_MODEL" {
				return "/m"
			}
			return filepath.Join(e.dir, "bin")
		}, sp)
		if err == nil || !strings.Contains(err.Error(), "isn't a pull request's") {
			t.Errorf("%s: error %v, want one that says it isn't a pull request's", address, err)
		}
		if _, statErr := os.Stat(e.page); statErr == nil || len(e.calls()) != 0 {
			t.Errorf("%s: a page was made or a program started", address)
		}
	}
}
