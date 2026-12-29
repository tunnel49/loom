package designpage

import (
	"bytes"
	"fmt"
	"math"
	"strings"

	"go.yaml.in/yaml/v3"
)

// voices are the English voices of the model kokoro-multi-lang-v1_0; a voice's number is its place here.
var voices = []string{
	"af_alloy", "af_aoede", "af_bella", "af_heart", "af_jessica", "af_kore", "af_nicole", "af_nova", "af_river",
	"af_sarah", "af_sky", "am_adam", "am_echo", "am_eric", "am_fenrir", "am_liam", "am_michael", "am_onyx",
	"am_puck", "am_santa", "bf_alice", "bf_emma", "bf_isabella", "bf_lily", "bm_daniel", "bm_fable", "bm_george",
	"bm_lewis",
}

type rawVoice struct {
	Voice string   `yaml:"voice"`
	Pace  *float64 `yaml:"pace"`
}

type rawSettings struct {
	Narrator rawVoice `yaml:"narrator"`
}

// Voice is a voice of the model and the pace it speaks at.
type Voice struct {
	Sid  int
	Pace float64
}

// Settings say which voice and pace the narrator gets.
type Settings struct {
	Narrator Voice
}

func (r rawVoice) resolve(where string, defaultVoice string) (Voice, error) {
	name := r.Voice
	if name == "" {
		name = defaultVoice
	}
	if name == "" {
		return Voice{}, fmt.Errorf("%s: no voice", where)
	}
	sid := -1
	for i, v := range voices {
		if v == name {
			sid = i
		}
	}
	if sid < 0 {
		return Voice{}, fmt.Errorf("%s: voice %q is not one of the model's English voices", where, name)
	}
	pace := 1.0
	if r.Pace != nil {
		pace = *r.Pace
	}
	if !(pace > 0) || math.IsInf(pace, 0) {
		return Voice{}, fmt.Errorf("%s: pace %v is not above 0", where, pace)
	}
	return Voice{Sid: sid, Pace: pace}, nil
}

// ParseSettings reads and checks the settings file; a setting that can't be used is an error that names it.
func ParseSettings(data []byte) (*Settings, error) {
	var raw rawSettings
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&raw); err != nil && err.Error() != "EOF" {
		return nil, fmt.Errorf("settings: %s", strings.TrimPrefix(err.Error(), "yaml: "))
	}
	v, err := raw.Narrator.resolve("settings narrator", "af_heart")
	if err != nil {
		return nil, err
	}
	return &Settings{Narrator: v}, nil
}

// Utterance is one sentence with the voice that speaks it and the silence before it, in samples.
type Utterance struct {
	Text    string
	Voice   Voice
	Silence int
}

const (
	sampleRate   = 24000
	sentenceGap  = sampleRate * 3 / 10
	paragraphGap = sampleRate * 7 / 10
)

// Cast gives each sentence of the paragraphs the narrator's voice and the silence before it.
func (s *Settings) Cast(ps []Paragraph) []Utterance {
	var out []Utterance
	for pi, p := range ps {
		for si, t := range p.Sentences {
			gap := 0
			switch {
			case si > 0:
				gap = sentenceGap
			case pi > 0:
				gap = paragraphGap
			}
			out = append(out, Utterance{Text: t, Voice: s.Narrator, Silence: gap})
		}
	}
	return out
}
