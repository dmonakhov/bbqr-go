package bbqr

import (
	"bytes"
	"strings"
	"testing"
)

func TestBase36TwoRoundTrip(t *testing.T) {
	for n := 0; n <= 1295; n++ {
		s, err := base36Two(n)
		if err != nil {
			t.Fatalf("base36Two(%d): %v", n, err)
		}
		if len(s) != 2 {
			t.Fatalf("base36Two(%d)=%q not 2 chars", n, s)
		}
		got, err := parseBase36(s)
		if err != nil {
			t.Fatalf("parseBase36(%q): %v", s, err)
		}
		if got != n {
			t.Fatalf("round-trip %d -> %q -> %d", n, s, got)
		}
	}
	if _, err := base36Two(1296); err == nil {
		t.Error("base36Two(1296) should fail")
	}
	if _, err := base36Two(-1); err == nil {
		t.Error("base36Two(-1) should fail")
	}
}

func TestParseBase36Lenient(t *testing.T) {
	// Reference int(s,36) accepts lowercase; we mirror that for robustness.
	up, _ := parseBase36("ZZ")
	lo, _ := parseBase36("zz")
	if up != 1295 || lo != 1295 {
		t.Errorf("ZZ=%d zz=%d, want 1295/1295", up, lo)
	}
}

func TestParseHeader(t *testing.T) {
	h, err := ParseHeader("B$2B0A05DATA")
	if err != nil {
		t.Fatal(err)
	}
	if h.Encoding != '2' || h.FileType != 'B' {
		t.Errorf("enc/type = %q/%q", string(h.Encoding), string(h.FileType))
	}
	if h.NumParts != 10 || h.Which != 5 { // 0A base36 = 10, 05 = 5
		t.Errorf("numParts=%d which=%d, want 10/5", h.NumParts, h.Which)
	}

	for _, bad := range []string{"", "B$2B01", "X$2B0100", "1234567"} {
		if _, err := ParseHeader(bad); err == nil {
			t.Errorf("ParseHeader(%q) should fail", bad)
		}
	}
}

func TestSplitRoundTripBothEncodings(t *testing.T) {
	data := bytes.Repeat([]byte{0xde, 0xad, 0xbe, 0xef, 0x01}, 137) // 685 bytes
	for _, enc := range []byte{'2', 'H'} {
		res, err := Split(data, 'B', enc, SplitOpts{})
		if err != nil {
			t.Fatalf("enc %q Split: %v", string(enc), err)
		}
		if res.Encoding != enc {
			t.Errorf("enc %q: resolved to %q", string(enc), string(res.Encoding))
		}
		// All non-runt parts share length; headers share first 6 chars.
		prefix := res.Parts[0][:6]
		for i, p := range res.Parts {
			if p[:6] != prefix {
				t.Errorf("part %d prefix %q != %q", i, p[:6], prefix)
			}
		}
		ft, got, err := Join(res.Parts)
		if err != nil {
			t.Fatalf("enc %q Join: %v", string(enc), err)
		}
		if ft != 'B' || !bytes.Equal(got, data) {
			t.Errorf("enc %q round-trip failed", string(enc))
		}
	}
}

func TestSplitShuffledAndDuped(t *testing.T) {
	data := bytes.Repeat([]byte{0x11, 0x22, 0x33}, 500)
	res, err := Split(data, 'B', '2', SplitOpts{MaxVersion: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Parts) < 3 {
		t.Fatalf("expected several parts, got %d", len(res.Parts))
	}
	// Reverse order + duplicate first part; Join must still succeed.
	shuffled := append([]string{res.Parts[0]}, res.Parts...)
	for i, j := 0, len(shuffled)-1; i < j; i, j = i+1, j-1 {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	}
	_, got, err := Join(shuffled)
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("shuffled+duped join failed: err=%v equal=%v", err, bytes.Equal(got, data))
	}
}

func TestJoinErrors(t *testing.T) {
	data := bytes.Repeat([]byte{0xab}, 600)
	res, _ := Split(data, 'B', '2', SplitOpts{MaxVersion: 10})
	if len(res.Parts) < 2 {
		t.Skip("need multi-part")
	}

	// Missing a part.
	if _, _, err := Join(res.Parts[:len(res.Parts)-1]); err == nil {
		t.Error("missing part should fail")
	}
	// Conflicting headers (different declared count).
	bad := []string{res.Parts[0], "B$2B0100AA"}
	if _, _, err := Join(bad); err == nil {
		t.Error("conflicting headers should fail")
	}
	// Duplicate index, different content.
	p0 := res.Parts[0]
	tampered := p0[:HeaderLen] + strings.Repeat("A", len(p0)-HeaderLen)
	if _, _, err := Join([]string{p0, tampered}); err == nil {
		t.Error("dup index with differing content should fail")
	}
	// Empty.
	if _, _, err := Join(nil); err == nil {
		t.Error("empty parts should fail")
	}
}

func TestSplitInvalidArgs(t *testing.T) {
	if _, err := Split(nil, 'B', '2', SplitOpts{}); err == nil {
		t.Error("empty data should fail")
	}
	if _, err := Split([]byte("x"), 'Q', '2', SplitOpts{}); err == nil {
		t.Error("invalid file type should fail")
	}
	if _, err := Split([]byte("x"), 'B', 'Q', SplitOpts{}); err == nil {
		t.Error("invalid encoding should fail")
	}
}
