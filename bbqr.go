// Package bbqr implements the BBQr ("Better Bitcoin QR") protocol: splitting
// binary data into a series of QR-code text payloads and joining them back.
//
// This is a clean-room Go port of the public-domain reference implementation
// by Coinkite (github.com/coinkite/BBQr). It is byte-for-byte compatible with
// that reference for the Hex ('H') and Base32 ('2') encodings, which is
// validated by golden vectors generated from the Python reference (see
// testdata/). The Zlib ('Z') encoding is decode-only for now (Join handles it;
// Split does not yet emit it - see encode.go).
//
// Each part is an 8-character header followed by the encoded body:
//
//	B$        fixed protocol magic (2 chars)
//	<enc>     one char: '2'=Base32, 'H'=Hex, 'Z'=Zlib+Base32
//	<type>    one char file type: 'B'=Binary, 'P'=PSBT, ...
//	<NN>      two base36 digits: total number of parts (1..1295)
//	<nn>      two base36 digits: index of this part (0-based)
//
// All characters are within the QR "alphanumeric" charset so encoders can use
// the dense 5.5-bit-per-char mode.
package bbqr

import (
	"errors"
	"fmt"
)

// HeaderLen is the fixed BBQr header length in characters.
const HeaderLen = 8

const magic = "B$"

// Encoding codes.
const (
	EncBase32 byte = '2'
	EncHex    byte = 'H'
	EncZlib   byte = 'Z'
)

// File type codes (FILETYPE_NAMES in the reference).
const (
	TypePSBT    byte = 'P'
	TypeTxn     byte = 'T'
	TypeJSON    byte = 'J'
	TypeCBOR    byte = 'C'
	TypeUnicode byte = 'U'
	TypeExec    byte = 'X'
	TypeBinary  byte = 'B'
)

var knownFileTypes = map[byte]bool{
	'P': true, 'T': true, 'J': true, 'C': true, 'U': true,
	'X': true, 'B': true, 'R': true, 'S': true, 'E': true,
}

// ErrEncodeNotImplemented is returned by Split when asked to produce an
// encoding that is not yet implemented on the encode side (auto/Zlib).
var ErrEncodeNotImplemented = errors.New("bbqr: requested encoding not implemented on encode side yet (use '2' or 'H')")

// Header holds the parsed fields of a BBQr part header.
type Header struct {
	Encoding byte
	FileType byte
	NumParts int
	Which    int
}

// ParseHeader parses the 8-char header of a single BBQr part string.
func ParseHeader(part string) (Header, error) {
	if len(part) < HeaderLen {
		return Header{}, fmt.Errorf("bbqr: part too short (%d < %d)", len(part), HeaderLen)
	}
	if part[0:2] != magic {
		return Header{}, fmt.Errorf("bbqr: bad magic %q, expected %q", part[0:2], magic)
	}
	np, err := parseBase36(part[4:6])
	if err != nil {
		return Header{}, fmt.Errorf("bbqr: bad numParts: %w", err)
	}
	wh, err := parseBase36(part[6:8])
	if err != nil {
		return Header{}, fmt.Errorf("bbqr: bad part index: %w", err)
	}
	return Header{Encoding: part[2], FileType: part[3], NumParts: np, Which: wh}, nil
}

// base36Two renders n (0..1295) as exactly two uppercase base36 digits.
func base36Two(n int) (string, error) {
	if n < 0 || n > 1295 {
		return "", fmt.Errorf("bbqr: value %d out of base36-2 range 0..1295", n)
	}
	digit := func(x int) byte {
		if x < 10 {
			return byte('0' + x)
		}
		return byte('A' + x - 10)
	}
	return string([]byte{digit(n / 36), digit(n % 36)}), nil
}

// parseBase36 parses a base36 string (upper or lower case accepted).
func parseBase36(s string) (int, error) {
	if s == "" {
		return 0, errors.New("empty base36")
	}
	n := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		var d int
		switch {
		case c >= '0' && c <= '9':
			d = int(c - '0')
		case c >= 'A' && c <= 'Z':
			d = int(c-'A') + 10
		case c >= 'a' && c <= 'z':
			d = int(c-'a') + 10
		default:
			return 0, fmt.Errorf("bad base36 char %q", string(c))
		}
		n = n*36 + d
	}
	return n, nil
}
