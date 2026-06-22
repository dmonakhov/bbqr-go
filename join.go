package bbqr

import (
	"fmt"
	"sort"
)

// Join reassembles BBQr part strings (in any order, duplicates allowed) into
// the original bytes and reports the file type. Mirrors the reference
// join_qrs(): all parts must share the same first 6 header chars, every index
// in 0..NumParts-1 must be present, and duplicate indices must agree.
func Join(parts []string) (fileType byte, data []byte, err error) {
	if len(parts) == 0 {
		return 0, nil, fmt.Errorf("bbqr: no parts")
	}

	prefix := ""
	for i, p := range parts {
		if len(p) < HeaderLen {
			return 0, nil, fmt.Errorf("bbqr: part %d too short", i)
		}
		if i == 0 {
			prefix = p[0:6]
		} else if p[0:6] != prefix {
			return 0, nil, fmt.Errorf("bbqr: conflicting headers %q vs %q", prefix, p[0:6])
		}
	}

	hdr, err := ParseHeader(parts[0])
	if err != nil {
		return 0, nil, err
	}
	if hdr.NumParts < 1 {
		return 0, nil, fmt.Errorf("bbqr: zero parts declared")
	}
	switch hdr.Encoding {
	case EncHex, EncBase32, EncZlib:
	default:
		return 0, nil, fmt.Errorf("bbqr: bad encoding %q", string(hdr.Encoding))
	}

	bodies := make(map[int]string, hdr.NumParts)
	for _, p := range parts {
		idx, err := parseBase36(p[6:8])
		if err != nil {
			return 0, nil, fmt.Errorf("bbqr: bad part index: %w", err)
		}
		if idx >= hdr.NumParts {
			return 0, nil, fmt.Errorf("bbqr: part index %d >= declared count %d", idx, hdr.NumParts)
		}
		body := p[HeaderLen:]
		if prev, ok := bodies[idx]; ok {
			if prev != body {
				return 0, nil, fmt.Errorf("bbqr: duplicate part %d has differing content", idx)
			}
			continue
		}
		bodies[idx] = body
	}

	if len(bodies) != hdr.NumParts {
		var missing []int
		for i := 0; i < hdr.NumParts; i++ {
			if _, ok := bodies[i]; !ok {
				missing = append(missing, i)
			}
		}
		sort.Ints(missing)
		return 0, nil, fmt.Errorf("bbqr: missing parts: %v", missing)
	}

	ordered := make([]string, hdr.NumParts)
	for i := 0; i < hdr.NumParts; i++ {
		ordered[i] = bodies[i]
	}

	raw, err := decodeData(ordered, hdr.Encoding)
	if err != nil {
		return 0, nil, err
	}
	return hdr.FileType, raw, nil
}
