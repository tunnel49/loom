package designpage

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	speechProgram = "sherpa-onnx-offline-tts"
	mp3Program    = "ffmpeg"
	settingsFile  = "config/design-page.yaml"
)

// Main runs the command from a checkout of loom: args are the design, the pull request's address, the
// page to write and, if wanted, the pull request's title. It returns the exit code and writes its messages to stderr.
func Main(args []string, getenv func(string) string, stderr io.Writer) int {
	if err := Run(args, getenv, settingsFile); err != nil {
		fmt.Fprintln(stderr, "design-page:", err)
		return 1
	}
	return 0
}

// Run makes the page. The programs are looked up on getenv("PATH"). It writes the page only when the whole
// recording is made.
func Run(args []string, getenv func(string) string, settingsPath string) error {
	if len(args) != 3 && len(args) != 4 {
		return errors.New("usage: design-page <design.md> <the pull request's address> <the page to write> [<the pull request's title>]")
	}
	designPath, pr, pagePath := args[0], args[1], args[2]
	title := ""
	if len(args) == 4 {
		title = args[3]
	}
	name, err := nameOf(pr, title)
	if err != nil {
		return err
	}
	model := getenv("KOKORO_MODEL")
	if model == "" {
		return errors.New("KOKORO_MODEL is not set: it is the folder of the model kokoro-multi-lang-v1_0")
	}
	speech, err := lookPath(speechProgram, getenv("PATH"))
	if err != nil {
		return err
	}
	ffmpeg, err := lookPath(mp3Program, getenv("PATH"))
	if err != nil {
		return err
	}
	sdata, err := os.ReadFile(settingsPath)
	if err != nil {
		return err
	}
	settings, err := ParseSettings(sdata)
	if err != nil {
		return err
	}
	md, err := os.ReadFile(designPath)
	if err != nil {
		return err
	}
	paragraphs, err := Parse(string(md))
	if err != nil {
		return err
	}
	utts := settings.Cast(paragraphs)

	dir, err := os.MkdirTemp("", "design-page-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	var pcm []byte
	for i, ut := range utts {
		out := filepath.Join(dir, fmt.Sprintf("s%d.wav", i))
		cmd := exec.Command(speech,
			"--kokoro-model="+filepath.Join(model, "model.onnx"),
			"--kokoro-voices="+filepath.Join(model, "voices.bin"),
			"--kokoro-tokens="+filepath.Join(model, "tokens.txt"),
			"--kokoro-data-dir="+filepath.Join(model, "espeak-ng-data"),
			"--kokoro-lexicon="+filepath.Join(model, "lexicon-us-en.txt"),
			"--kokoro-length-scale="+strconv.FormatFloat(1/ut.Voice.Pace, 'g', -1, 64),
			"--sid="+strconv.Itoa(ut.Voice.Sid),
			"--output-filename="+out,
			ut.Text)
		msg, runErr := cmd.CombinedOutput()
		if runErr != nil {
			return fmt.Errorf("the speech program failed at sentence %d (%q): %v\n%s", i+1, ut.Text, runErr, bytes.TrimSpace(msg))
		}
		b, rerr := os.ReadFile(out)
		var samples []byte
		if rerr == nil {
			samples, rerr = readWAV(b)
		}
		if rerr != nil {
			return fmt.Errorf("the speech program left no sound for sentence %d (%q): %v\n%s", i+1, ut.Text, rerr, bytes.TrimSpace(msg))
		}
		pcm = append(pcm, make([]byte, ut.Silence*2)...)
		pcm = append(pcm, samples...)
	}

	wav, mp3 := filepath.Join(dir, "recording.wav"), filepath.Join(dir, "recording.mp3")
	if err := os.WriteFile(wav, writeWAV(pcm), 0o600); err != nil {
		return err
	}
	msg, err := exec.Command(ffmpeg, "-nostdin", "-hide_banner", "-loglevel", "error", "-y", "-i", wav,
		"-codec:a", "libmp3lame", "-b:a", "64k", mp3).CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg failed: %v\n%s", err, bytes.TrimSpace(msg))
	}
	sound, err := os.ReadFile(mp3)
	if err != nil || len(sound) == 0 {
		return fmt.Errorf("ffmpeg made no MP3\n%s", bytes.TrimSpace(msg))
	}
	page, err := renderPage(sound, pr, name, paragraphs)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(pagePath), ".design-page-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(page); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), pagePath)
}

// pullAddress is the address of a pull request on GitHub: https://github.com/<owner>/<repository>/pull/<number>.
var pullAddress = regexp.MustCompile(`^https://github\.com/[A-Za-z0-9_.-]+/([A-Za-z0-9_.-]+)/pull/([0-9]+)$`)

// nameOf gives the words of the link to the pull request at address, which are also the page's title: the pull
// request's title and number, or its repository and number when title is empty. It refuses another address.
func nameOf(address, title string) (string, error) {
	m := pullAddress.FindStringSubmatch(address)
	if m == nil {
		return "", fmt.Errorf("the address %q isn't a pull request's on GitHub (https://github.com/<owner>/<repository>/pull/<number>)", address)
	}
	if strings.TrimSpace(title) == "" {
		return m[1] + "#" + m[2], nil
	}
	return strings.TrimSpace(title) + " (#" + m[2] + ")", nil
}

func lookPath(name, path string) (string, error) {
	for _, d := range filepath.SplitList(path) {
		if d == "" {
			continue
		}
		p := filepath.Join(d, name)
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() && fi.Mode()&0o111 != 0 {
			return p, nil
		}
	}
	return "", fmt.Errorf("%s is not installed (not found on the PATH)", name)
}
