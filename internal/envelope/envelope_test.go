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

// Task 4.1a, scenario "Downloading a run's artifacts": a sealed file changed in any byte, or cut
// short, is refused rather than opened to something else.
func TestChangedFileIsRefused(t *testing.T) {
	ctx := context.Background()
	sealed, err := envelope.Seal(ctx, xorKMS{}, []byte("the patch"))
	if err != nil {
		t.Fatal(err)
	}
	for i := range sealed {
		changed := bytes.Clone(sealed)
		changed[i] ^= 0x01
		if _, err := envelope.Open(ctx, xorKMS{}, changed); err == nil {
			t.Errorf("a file changed at byte %d opened", i)
		}
	}
	for n := range len(sealed) {
		if _, err := envelope.Open(ctx, xorKMS{}, sealed[:n]); err == nil {
			t.Errorf("a file cut to %d bytes opened", n)
		}
	}
}

// Case: the patch and the report are encrypted with two different data keys (spec step-artifacts). A key made
// ahead is the only call to Cloud KMS, and seals once.
func TestKeysMadeAheadAreOwnAndUsedOnce(t *testing.T) {
	ctx := context.Background()
	calls := 0
	kms := &countingKMS{calls: &calls}
	k1, err1 := envelope.NewKey(ctx, kms)
	k2, err2 := envelope.NewKey(ctx, kms)
	if err1 != nil || err2 != nil {
		t.Fatal(err1, err2)
	}
	before := calls
	a, _ := k1.Seal([]byte("the patch"))
	b, _ := k2.Seal([]byte("the report"))
	if calls != before {
		t.Errorf("sealing called Cloud KMS %d times", calls-before)
	}
	// Same header length, so the wrapped keys sit at the same place.
	if n := len("LOOMENV1") + 2 + 32; bytes.Equal(a[:n], b[:n]) {
		t.Error("two keys wrapped to the same bytes")
	}
	for i, s := range [][]byte{a, b} {
		if p, err := envelope.Open(ctx, xorKMS{}, s); err != nil || len(p) == 0 {
			t.Errorf("file %d: %q, %v", i, p, err)
		}
	}
	if _, err := k1.Seal([]byte("again")); err == nil {
		t.Error("a key sealed twice")
	}
}

type countingKMS struct{ calls *int }

func (c *countingKMS) Wrap(ctx context.Context, key []byte) ([]byte, error) {
	*c.calls++
	return xorKMS{}.Wrap(ctx, key)
}
func (c *countingKMS) Unwrap(ctx context.Context, w []byte) ([]byte, error) {
	*c.calls++
	return xorKMS{}.Unwrap(ctx, w)
}
