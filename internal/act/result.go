package act

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
)

// outcome is what Claude Code says about its run in the last line of its output.
type outcome struct {
	Type    string   `json:"type"`
	Subtype string   `json:"subtype"`
	IsError bool     `json:"is_error"`
	Turns   int      `json:"num_turns"`
	Millis  int64    `json:"duration_ms"`
	Cost    float64  `json:"total_cost_usd"`
	Errors  []string `json:"errors"`
	Result  string   `json:"result"`
	Usage   usage    `json:"usage"`
}

type usage struct {
	Input         int64 `json:"input_tokens"`
	CacheCreation int64 `json:"cache_creation_input_tokens"`
	CacheRead     int64 `json:"cache_read_input_tokens"`
	Output        int64 `json:"output_tokens"`
}

// parseOutcome reads the last line of Claude Code's output. It says false if that is not its result.
func parseOutcome(line []byte) (outcome, bool) {
	var o outcome
	if err := json.Unmarshal(line, &o); err != nil || o.Type != "result" {
		return outcome{}, false
	}
	return o, true
}

// notice is the one line that says how the run went. It holds only figures, never the agent's words.
func (o outcome) notice() string {
	return fmt.Sprintf("The agent took %d turns, %d seconds, %s input tokens and %s read from the cache, %s output tokens, $%.2f at list price.",
		o.Turns, (o.Millis+500)/1000, thousands(o.Usage.Input+o.Usage.CacheCreation), thousands(o.Usage.CacheRead),
		thousands(o.Usage.Output), o.Cost)
}

// reason is why Claude Code failed, in its own words: its errors, or else its result.
func (o outcome) reason() string {
	if len(o.Errors) > 0 {
		return strings.Join(o.Errors, "\n")
	}
	return o.Result
}

func thousands(n int64) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0 && s[i-1] != '-'; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// lastLine writes to out what it is given and keeps the last line that has something in it.
type lastLine struct {
	mu   *sync.Mutex
	out  io.Writer
	cur  []byte
	last []byte
}

func (l *lastLine) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for rest := p; len(rest) > 0; {
		line, tail, found := bytes.Cut(rest, []byte("\n"))
		l.cur = append(l.cur, line...)
		if found {
			if len(bytes.TrimSpace(l.cur)) > 0 {
				l.last = append(l.last[:0], l.cur...)
			}
			l.cur = l.cur[:0]
		}
		rest = tail
	}
	return l.out.Write(p)
}

// final is the last line that has something in it, an unfinished one included.
func (l *lastLine) final() []byte {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(bytes.TrimSpace(l.cur)) > 0 {
		return l.cur
	}
	return l.last
}

// locked writes to out one call at a time, with the same lock as the writer that keeps the last line.
type locked struct {
	mu  *sync.Mutex
	out io.Writer
}

func (l locked) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.out.Write(p)
}

// escapeCommand makes data fit in a workflow command, on one line, as the runner reads it back. The old
// form of a command, which the runner reads anywhere in a line, is broken up.
func escapeCommand(data string) string {
	data = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A").Replace(data)
	return strings.ReplaceAll(data, "##[", "# #[")
}
