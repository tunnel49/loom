package envelope_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/tunnel49/loom/internal/envelope"
)

// xorKMS stands in for Cloud KMS in tests of the envelope itself: it "wraps" a data key by
// XOR with a fixed byte, enough to tell a wrapped key from a plain one.
type xorKMS struct{}

func (xorKMS) Wrap(_ context.Context, key []byte) ([]byte, error) { return xor(key), nil }
func (xorKMS) Unwrap(_ context.Context, w []byte) ([]byte, error) { return xor(w), nil }

func xor(b []byte) []byte {
	out := make([]byte, len(b))
	for i := range b {
		out[i] = b[i] ^ 0x5a
	}
	return out
}

// Task 4.1a, scenario "Downloading a run's artifacts": a sealed file holds none of its
// plaintext and opens back to the same bytes.
func TestSealedFileHoldsNoPlaintext(t *testing.T) {
	ctx := context.Background()
	plain := bytes.Repeat([]byte("workspace.tar holds the step's commit. "), 100)
	sealed, err := envelope.Seal(ctx, xorKMS{}, plain)
	if err != nil {
		t.Fatal(err)
	}
	for _, probe := range [][]byte{plain[:16], []byte("workspace"), []byte("commit")} {
		if bytes.Contains(sealed, probe) {
			t.Errorf("sealed file holds plaintext %q", probe)
		}
	}
	opened, err := envelope.Open(ctx, xorKMS{}, sealed)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(opened, plain) {
		t.Error("opened file differs from the plaintext")
	}
}
