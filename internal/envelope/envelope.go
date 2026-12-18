// Package envelope encrypts the sandbox's run artifacts before upload (docs/sandbox.md, "Every
// artifact is encrypted"; design.md D8): AES-256-GCM with a fresh data key and nonce per file,
// the data key wrapped by a key the pipeline's trusted jobs reach, Cloud KMS in production.
package envelope

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
)

// KMS wraps and unwraps a data key. CloudKMS is the production one.
type KMS interface {
	Wrap(ctx context.Context, key []byte) ([]byte, error)
	Unwrap(ctx context.Context, wrapped []byte) ([]byte, error)
}

// magic starts every sealed file and names its format.
const magic = "LOOMENV1"

// A sealed file is magic, the wrapped key's length (2 bytes, big-endian), the wrapped key, the
// nonce and the ciphertext with GCM's tag. Everything before the nonce is authenticated as
// additional data, so a file with another wrapped key or format is refused.

// Seal encrypts plain under a fresh data key, which kms wraps.
func Seal(ctx context.Context, kms KMS, plain []byte) ([]byte, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	wrapped, err := kms.Wrap(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("envelope: wrapping the data key: %w", err)
	}
	if len(wrapped) > 0xffff {
		return nil, errors.New("envelope: wrapped data key too long")
	}
	aead, err := gcm(key)
	if err != nil {
		return nil, err
	}
	header := make([]byte, 0, len(magic)+2+len(wrapped))
	header = append(header, magic...)
	header = binary.BigEndian.AppendUint16(header, uint16(len(wrapped)))
	header = append(header, wrapped...)
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	out := append(header, nonce...)
	return aead.Seal(out, nonce, plain, header), nil
}

// Open decrypts a file Seal made, with kms unwrapping its data key. A file changed in any byte
// is refused.
func Open(ctx context.Context, kms KMS, sealed []byte) ([]byte, error) {
	if len(sealed) < len(magic)+2 || string(sealed[:len(magic)]) != magic {
		return nil, errors.New("envelope: not a sealed file")
	}
	n := int(binary.BigEndian.Uint16(sealed[len(magic):]))
	end := len(magic) + 2 + n
	if len(sealed) < end+12 {
		return nil, errors.New("envelope: sealed file cut short")
	}
	header := sealed[:end]
	key, err := kms.Unwrap(ctx, sealed[len(magic)+2:end])
	if err != nil {
		return nil, fmt.Errorf("envelope: unwrapping the data key: %w", err)
	}
	aead, err := gcm(key)
	if err != nil {
		return nil, err
	}
	nonce := sealed[end : end+aead.NonceSize()]
	plain, err := aead.Open(nil, nonce, sealed[end+aead.NonceSize():], header)
	if err != nil {
		return nil, errors.New("envelope: sealed file changed or not sealed with this key")
	}
	return plain, nil
}

func gcm(key []byte) (cipher.AEAD, error) {
	if len(key) != 32 {
		return nil, errors.New("envelope: data key is not 256 bits")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
