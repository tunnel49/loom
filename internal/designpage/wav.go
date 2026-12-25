package designpage

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// readWAV returns the samples of a WAV file of one channel, 16 bits and 24,000 samples a second.
func readWAV(b []byte) ([]byte, error) {
	if len(b) < 12 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return nil, errors.New("not a WAV file")
	}
	var pcm []byte
	haveFmt := false
	for p := 12; p+8 <= len(b); {
		id, n := string(b[p:p+4]), int(binary.LittleEndian.Uint32(b[p+4:p+8]))
		body := b[p+8:]
		if n > len(body) || n < 0 {
			n = len(body) // a writer that left the size unfinished
		}
		body = body[:n]
		switch id {
		case "fmt ":
			if n < 16 {
				return nil, errors.New("WAV format chunk too short")
			}
			f, ch := binary.LittleEndian.Uint16(body[0:]), binary.LittleEndian.Uint16(body[2:])
			rate, bits := binary.LittleEndian.Uint32(body[4:]), binary.LittleEndian.Uint16(body[14:])
			if f != 1 || ch != 1 || rate != sampleRate || bits != 16 {
				return nil, fmt.Errorf("WAV is not 1 channel, 16 bits, %d samples a second", sampleRate)
			}
			haveFmt = true
		case "data":
			pcm = body
			if !haveFmt {
				return nil, errors.New("WAV has no format before its data")
			}
			if len(pcm) == 0 {
				return nil, errors.New("WAV holds no sound")
			}
			return pcm, nil
		}
		p += 8 + n + n%2
	}
	return nil, errors.New("WAV has no data")
}

// writeWAV makes a WAV file of the samples.
func writeWAV(pcm []byte) []byte {
	h := make([]byte, 44)
	copy(h, "RIFF")
	binary.LittleEndian.PutUint32(h[4:], uint32(36+len(pcm)))
	copy(h[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(h[16:], 16)
	binary.LittleEndian.PutUint16(h[20:], 1)
	binary.LittleEndian.PutUint16(h[22:], 1)
	binary.LittleEndian.PutUint32(h[24:], sampleRate)
	binary.LittleEndian.PutUint32(h[28:], sampleRate*2)
	binary.LittleEndian.PutUint16(h[32:], 2)
	binary.LittleEndian.PutUint16(h[34:], 16)
	copy(h[36:], "data")
	binary.LittleEndian.PutUint32(h[40:], uint32(len(pcm)))
	return append(h, pcm...)
}
