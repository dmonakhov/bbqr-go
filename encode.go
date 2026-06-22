package bbqr

import (
	"bytes"
	"compress/flate"
	"encoding/base32"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
)

// encodeData mirrors the reference encode_data() for the implemented encodings.
// It returns the resolved encoding byte, the encoded character string, and the
// split modulus (the granularity at which non-runt parts may be cut so each
// part decodes to whole bytes): 2 for Hex (whole bytes = even hex digits), 8
// for Base32 (5 bytes per 8 chars).
//
// Auto-encoding (enc==0) and Zlib ('Z') encode are not yet implemented; they
// return ErrEncodeNotImplemented. Decode of 'Z' IS supported (see decodeData).
func encodeData(raw []byte, enc byte) (resolved byte, encoded string, splitMod int, err error) {
	switch enc {
	case EncHex:
		return EncHex, strings.ToUpper(hex.EncodeToString(raw)), 2, nil
	case EncBase32:
		return EncBase32, strings.TrimRight(base32.StdEncoding.EncodeToString(raw), "="), 8, nil
	case 0, EncZlib:
		return 0, "", 0, ErrEncodeNotImplemented
	default:
		return 0, "", 0, fmt.Errorf("bbqr: invalid encoding %q", string(enc))
	}
}

// decodeData reverses encodeData for an ordered, complete set of part bodies.
// Hex and Base32 ('2') and Zlib ('Z') are all supported on the decode side.
func decodeData(parts []string, enc byte) ([]byte, error) {
	switch enc {
	case EncHex:
		var out []byte
		for _, p := range parts {
			b, err := hex.DecodeString(p)
			if err != nil {
				return nil, fmt.Errorf("bbqr: hex decode: %w", err)
			}
			out = append(out, b...)
		}
		return out, nil

	case EncBase32, EncZlib:
		var out []byte
		for _, p := range parts {
			// Reinsert the padding the encoder stripped so each part is a
			// whole base32 group, exactly as the reference does.
			pad := (8 - (len(p) % 8)) % 8
			b, err := base32.StdEncoding.DecodeString(p + strings.Repeat("=", pad))
			if err != nil {
				return nil, fmt.Errorf("bbqr: base32 decode: %w", err)
			}
			out = append(out, b...)
		}
		if enc == EncZlib {
			// Reference compresses with zlib wbits=-10 (raw DEFLATE, no header,
			// 1 KB window). Go's flate reader handles raw DEFLATE of any window
			// <= 32 KB, so a 1 KB-window stream is a valid subset.
			r := flate.NewReader(bytes.NewReader(out))
			defer r.Close()
			dec, err := io.ReadAll(r)
			if err != nil {
				return nil, fmt.Errorf("bbqr: zlib(raw deflate) decompress: %w", err)
			}
			out = dec
		}
		return out, nil

	default:
		return nil, fmt.Errorf("bbqr: invalid encoding %q", string(enc))
	}
}
