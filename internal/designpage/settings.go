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
	Narrator rawVoice            `yaml:"narrator"`
	Actors   map[string]rawVoice `yaml:"actors"`
	Others   []rawVoice          `yaml:"others"`
}

// Voice is a voice of the model and the pace it speaks at.
type Voice struct {
	Sid  int
	Pace float64
}

// Settings say which voice each actor gets.
type Settings struct {
	Narrator Voice
	Actors   map[string]Voice
	Others   []Voice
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
	s := &Settings{Actors: map[string]Voice{}}
	var err error
	if s.Narrator, err = raw.Narrator.resolve("settings narrator", "af_heart"); err != nil {
		return nil, err
	}
	for name, r := range raw.Actors {
		if name == Narrator {
			return nil, fmt.Errorf("settings actors.%s: the narrator's voice is set under narrator", name)
		}
		v, err := r.resolve("settings actors."+name, "")
		if err != nil {
			return nil, err
		}
		s.Actors[name] = v
	}
	if len(raw.Others) == 0 {
		return nil, fmt.Errorf("settings others: no entry")
	}
	for i, r := range raw.Others {
		v, err := r.resolve(fmt.Sprintf("settings others[%d]", i), "")
		if err != nil {
			return nil, err
		}
		s.Others = append(s.Others, v)
	}
	return s, nil
}

// Utterance is one sentence with the voice that speaks it and the silence before it, in samples.
type Utterance struct {
	Actor   string
	Text    string
	Voice   Voice
	Silence int
}

const (
	sampleRate    = 24000
	sentenceGap   = sampleRate * 3 / 10
	paragraphGap  = sampleRate * 7 / 10
	narratorLabel = Narrator
)

// Cast gives each paragraph's sentences their voices: the narrator for the summary, headings and
// Narrator, the named actors theirs, and the others the entries of Others in the order they first speak.
func (s *Settings) Cast(ps []Paragraph) []Utterance {
	assigned := map[string]Voice{}
	next := 0
	var out []Utterance
	for pi, p := range ps {
		var v Voice
		switch {
		case p.Heading || p.Actor == narratorLabel:
			v = s.Narrator
		default:
			if a, ok := s.Actors[p.Actor]; ok {
				v = a
			} else if a, ok := assigned[p.Actor]; ok {
				v = a
			} else {
				v = s.Others[next%len(s.Others)]
				next++
				assigned[p.Actor] = v
			}
		}
		for si, t := range p.Sentences {
			gap := 0
			switch {
			case si > 0:
				gap = sentenceGap
			case pi > 0:
				gap = paragraphGap
			}
			out = append(out, Utterance{Actor: p.Actor, Text: t, Voice: v, Silence: gap})
		}
	}
	return out
}
