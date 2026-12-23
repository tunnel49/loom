package tally

import (
	"errors"
	"io"
	"strings"
	"testing"
)

type failingReader struct{ s string }

func (f *failingReader) Read(p []byte) (int, error) {
	if f.s != "" {
		n := copy(p, f.s)
		f.s = f.s[n:]
		return n, nil
	}
	return 0, errors.New("disk on fire")
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("no space left") }

func run(t *testing.T, in string, args ...string) (string, string, int) {
	t.Helper()
	var out, errb strings.Builder
	code := Main(args, strings.NewReader(in), &out, &errb)
	return out.String(), errb.String(), code
}

func expect(t *testing.T, in, want string, code int, args ...string) {
	t.Helper()
	out, _, c := run(t, in, args...)
	if out != want || c != code {
		t.Fatalf("got %q, %d; want %q, %d", out, c, want, code)
	}
}

// Scenario: Repeated lines are counted together (spec tally).
func TestRepeatedLines(t *testing.T) { expect(t, "warp\nweft\nwarp\n", "2 warp\n1 weft\n", 0) }

// Scenario: The last line has no line ending (spec tally).
func TestNoFinalLineEnding(t *testing.T) { expect(t, "warp\nwarp", "2 warp\n", 0) }

// Scenario: Empty input (spec tally).
func TestEmptyInput(t *testing.T) { expect(t, "", "", 0) }

// Scenario: Different counts (spec tally).
func TestDifferentCounts(t *testing.T) { expect(t, "reed\nweft\nweft\n", "2 weft\n1 reed\n", 0) }

// Scenario: Equal counts (spec tally).
func TestEqualCounts(t *testing.T) {
	expect(t, "weft\nreed\nwarp\n", "1 reed\n1 warp\n1 weft\n", 0)
}

// Scenario: An argument is given (spec tally).
func TestArgumentGiven(t *testing.T) {
	out, e, c := run(t, "warp\n", "--loud")
	if out != "" || !strings.Contains(e, "--loud") || c != 2 {
		t.Fatalf("got %q, %q, %d", out, e, c)
	}
}

// Scenario: The input can't be read (spec tally).
func TestInputFails(t *testing.T) {
	var out, e strings.Builder
	c := Main(nil, &failingReader{"warp\n"}, &out, &e)
	if out.String() != "" || !strings.Contains(e.String(), "disk on fire") || c != 1 {
		t.Fatalf("got %q, %q, %d", out.String(), e.String(), c)
	}
}

// Scenario: The output can't be written (spec tally).
func TestOutputFails(t *testing.T) {
	var e strings.Builder
	c := Main(nil, strings.NewReader("warp\n"), failingWriter{}, &e)
	if !strings.Contains(e.String(), "no space left") || c != 1 {
		t.Fatalf("got %q, %d", e.String(), c)
	}
	_ = io.EOF
}

const mixed = "reed\nweft\nwarp\nweft\nwarp\nwarp\n"

// Scenario: Only the most frequent lines (spec tally).
func TestTop(t *testing.T) { expect(t, mixed, "3 warp\n2 weft\n", 0, "--top", "2") }

// Scenario: Only lines that occur often enough (spec tally).
func TestMin(t *testing.T) { expect(t, mixed, "3 warp\n2 weft\n", 0, "--min", "2") }
