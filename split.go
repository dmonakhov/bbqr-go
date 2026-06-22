package bbqr

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// SplitOpts bounds the version/part-count search. Zero fields take the
// reference defaults: MinVersion=5, MaxVersion=40, MinSplit=1, MaxSplit=1295.
type SplitOpts struct {
	MinVersion int
	MaxVersion int
	MinSplit   int
	MaxSplit   int
}

func (o SplitOpts) resolve() (minV, maxV, minS, maxS int) {
	minV, maxV, minS, maxS = o.MinVersion, o.MaxVersion, o.MinSplit, o.MaxSplit
	if minV == 0 {
		minV = 5
	}
	if maxV == 0 {
		maxV = 40
	}
	if minS == 0 {
		minS = 1
	}
	if maxS == 0 {
		maxS = 1295
	}
	return
}

// Result is the outcome of Split.
type Result struct {
	Version  int
	Encoding byte
	FileType byte
	Parts    []string
}

func ceilDiv(a, b int) int { return (a + b - 1) / b }

// numQRNeeded reports how many QRs of version ver are needed to hold ll encoded
// chars when non-runt parts must be a multiple of splitMod, and the per-part
// (non-runt) char count. Mirrors the reference num_qr_needed().
func numQRNeeded(ver, ll, splitMod int) (count, perEach int, err error) {
	chars, err := versionToChars(ver)
	if err != nil {
		return 0, 0, err
	}
	capacity := chars - HeaderLen
	if capacity <= 0 {
		return 0, 0, fmt.Errorf("bbqr: version %d too small for header", ver)
	}
	cap2 := capacity - (capacity % splitMod)
	if cap2 <= 0 {
		return 0, 0, fmt.Errorf("bbqr: version %d too small for split modulus %d", ver, splitMod)
	}
	need := ceilDiv(ll, cap2)
	if need == 1 {
		// Single QR: no alignment concern, the runt is the whole payload.
		return 1, ll, nil
	}
	actual := (need-1)*cap2 + capacity
	if actual >= ll {
		return need, cap2, nil
	}
	return need + 1, cap2, nil
}

// findBestVersion picks the fewest QRs, then the lowest version, matching the
// reference find_best_version().
func findBestVersion(ll, splitMod int, opts SplitOpts) (ver, count, perEach int, err error) {
	minV, maxV, minS, maxS := opts.resolve()
	if minV > maxV {
		minV = maxV
	}
	if !(minV >= 1 && minV <= maxV && maxV <= 40) {
		return 0, 0, 0, fmt.Errorf("bbqr: version range out of bounds (min=%d max=%d)", minV, maxV)
	}
	if !(minS >= 1 && minS <= maxS && maxS <= 1295) {
		return 0, 0, 0, fmt.Errorf("bbqr: split range out of bounds (min=%d max=%d)", minS, maxS)
	}

	type option struct{ ver, count, per int }
	var options []option
	for v := minV; v <= maxV; v++ {
		c, pe, e := numQRNeeded(v, ll, splitMod)
		if e != nil {
			continue
		}
		if c < minS || c > maxS {
			continue
		}
		options = append(options, option{v, c, pe})
	}
	if len(options) == 0 {
		return 0, 0, 0, errors.New("bbqr: cannot make it fit")
	}
	sort.Slice(options, func(i, j int) bool {
		if options[i].count != options[j].count {
			return options[i].count < options[j].count
		}
		return options[i].ver < options[j].ver
	})
	o := options[0]
	return o.ver, o.count, o.per, nil
}

// Split encodes data into a set of BBQr part strings. fileType must be a known
// type code; encoding must be '2' (Base32) or 'H' (Hex) for now.
func Split(data []byte, fileType, encoding byte, opts SplitOpts) (Result, error) {
	if len(data) == 0 {
		return Result{}, errors.New("bbqr: empty data")
	}
	if !knownFileTypes[fileType] {
		return Result{}, fmt.Errorf("bbqr: invalid file type %q", string(fileType))
	}

	enc, encoded, splitMod, err := encodeData(data, encoding)
	if err != nil {
		return Result{}, err
	}
	ll := len(encoded)

	ver, numQR, perEach, err := findBestVersion(ll, splitMod, opts)
	if err != nil {
		return Result{}, err
	}
	if perEach*numQR < ll {
		return Result{}, fmt.Errorf("bbqr: internal split error (per=%d num=%d ll=%d)", perEach, numQR, ll)
	}

	npStr, err := base36Two(numQR)
	if err != nil {
		return Result{}, err
	}

	parts := make([]string, 0, numQR)
	idx := 0
	for off := 0; off < ll; off += perEach {
		end := off + perEach
		if end > ll {
			end = ll
		}
		whStr, err := base36Two(idx)
		if err != nil {
			return Result{}, err
		}
		var b strings.Builder
		b.WriteString(magic)
		b.WriteByte(enc)
		b.WriteByte(fileType)
		b.WriteString(npStr)
		b.WriteString(whStr)
		b.WriteString(encoded[off:end])
		parts = append(parts, b.String())
		idx++
	}
	if idx != numQR {
		return Result{}, fmt.Errorf("bbqr: produced %d parts, expected %d", idx, numQR)
	}

	return Result{Version: ver, Encoding: enc, FileType: fileType, Parts: parts}, nil
}
