package bbqr

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

type vector struct {
	Name        string         `json:"name"`
	InputHex    string         `json:"input_hex"`
	InputSHA256 string         `json:"input_sha256"`
	TypeCode    string         `json:"type_code"`
	Encoding    string         `json:"encoding"`
	Opts        map[string]int `json:"opts"`
	Version     int            `json:"version"`
	Parts       []string       `json:"parts"`
}

func loadVectors(t *testing.T, path string, into any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if err := json.Unmarshal(b, into); err != nil {
		t.Fatalf("unmarshal %s: %v", path, err)
	}
}

func optsFromMap(m map[string]int) SplitOpts {
	return SplitOpts{
		MinVersion: m["min_version"],
		MaxVersion: m["max_version"],
		MinSplit:   m["min_split"],
		MaxSplit:   m["max_split"],
	}
}

// TestGoldenVectors replays vectors produced by the Python reference and
// asserts byte-identical Split output, then a full Join round-trip.
func TestGoldenVectors(t *testing.T) {
	var vs []vector
	loadVectors(t, "testdata/vectors.json", &vs)
	if len(vs) == 0 {
		t.Fatal("no vectors")
	}
	for _, v := range vs {
		t.Run(v.Name, func(t *testing.T) {
			data, err := hex.DecodeString(v.InputHex)
			if err != nil {
				t.Fatalf("bad input_hex: %v", err)
			}

			res, err := Split(data, v.TypeCode[0], v.Encoding[0], optsFromMap(v.Opts))
			if err != nil {
				t.Fatalf("Split: %v", err)
			}
			if res.Version != v.Version {
				t.Errorf("version: got %d want %d", res.Version, v.Version)
			}
			if len(res.Parts) != len(v.Parts) {
				t.Fatalf("part count: got %d want %d", len(res.Parts), len(v.Parts))
			}
			for i := range v.Parts {
				if res.Parts[i] != v.Parts[i] {
					t.Fatalf("part %d mismatch:\n got %q\nwant %q", i, res.Parts[i], v.Parts[i])
				}
			}

			// Join our own parts.
			ft, got, err := Join(res.Parts)
			if err != nil {
				t.Fatalf("Join: %v", err)
			}
			if ft != v.TypeCode[0] {
				t.Errorf("file type: got %q want %q", string(ft), v.TypeCode)
			}
			if !bytes.Equal(got, data) {
				t.Errorf("round-trip mismatch (%d vs %d bytes)", len(got), len(data))
			}

			// Join the reference's own parts (decode interop the other way).
			if _, got2, err := Join(v.Parts); err != nil || !bytes.Equal(got2, data) {
				t.Errorf("join(reference parts): err=%v equal=%v", err, bytes.Equal(got2, data))
			}
		})
	}
}

type zvector struct {
	Name     string   `json:"name"`
	InputHex string   `json:"input_hex"`
	Encoding string   `json:"encoding_emitted"`
	Version  int      `json:"version"`
	Parts    []string `json:"parts"`
}

// TestZlibDecode verifies Join decodes 'Z' (raw-deflate) parts from the
// reference even though Split does not yet emit them.
func TestZlibDecode(t *testing.T) {
	var vs []zvector
	loadVectors(t, "testdata/zvectors.json", &vs)
	if len(vs) == 0 {
		t.Fatal("no z-vectors")
	}
	for _, v := range vs {
		t.Run(v.Name, func(t *testing.T) {
			if v.Encoding != "Z" {
				t.Fatalf("expected Z-encoded vector, got %q", v.Encoding)
			}
			want, err := hex.DecodeString(v.InputHex)
			if err != nil {
				t.Fatal(err)
			}
			ft, got, err := Join(v.Parts)
			if err != nil {
				t.Fatalf("Join Z: %v", err)
			}
			if ft != 'U' {
				t.Errorf("file type: got %q want U", string(ft))
			}
			if !bytes.Equal(got, want) {
				t.Errorf("Z decode mismatch (%d vs %d bytes)", len(got), len(want))
			}
		})
	}
}

// TestSplitZRejected confirms Split refuses Z / auto encoding for now.
func TestSplitZRejected(t *testing.T) {
	for _, enc := range []byte{'Z', 0} {
		if _, err := Split([]byte("hello"), 'B', enc, SplitOpts{}); err != ErrEncodeNotImplemented {
			t.Errorf("enc %q: got err %v, want ErrEncodeNotImplemented", string(enc), err)
		}
	}
}
