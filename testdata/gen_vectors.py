#!/usr/bin/env python3
# Generate golden BBQr vectors from the public-domain Coinkite reference
# implementation (https://github.com/coinkite/BBQr). Install the reference and
# regenerate with:
#
#   pip install bbqr                       # the Coinkite reference package
#   python3 gen_vectors.py > vectors.json
#
# The Go test (vectors_test.go) replays every case through bbqr.Split and
# asserts identical (version, parts), then Join(parts) == input. Deterministic:
# inputs come from a SHA-256 keystream so regenerating yields identical bytes.

import hashlib
import json
import sys

from bbqr import split_qrs


def stream(n: int) -> bytes:
    """Deterministic pseudo-random bytes: sha256(counter) concatenated."""
    out = bytearray()
    ctr = 0
    while len(out) < n:
        out += hashlib.sha256(ctr.to_bytes(8, "big")).digest()
        ctr += 1
    return bytes(out[:n])


# (size_bytes, type_code, encoding, kwargs)
CASES = []

# Single + multi-part sweeps across both implemented encodings.
for enc in ("2", "H"):
    for size in (1, 2, 5, 7, 8, 16, 31, 100, 300, 1000, 5000, 20000):
        CASES.append((size, "B", enc, {}))

# Non-default file types.
CASES.append((400, "P", "2", {}))
CASES.append((50, "U", "H", {}))
CASES.append((900, "T", "2", {}))

# Forced part counts / capped versions to exercise the search + runt logic.
CASES.append((300, "B", "2", {"min_split": 3}))
CASES.append((300, "B", "2", {"max_version": 10}))
CASES.append((2000, "B", "2", {"max_version": 12}))
CASES.append((2000, "B", "H", {"max_version": 15}))
CASES.append((40, "B", "2", {"min_version": 1}))
CASES.append((40, "B", "H", {"min_version": 1, "max_version": 3}))
CASES.append((10000, "B", "2", {"min_split": 5, "max_split": 50}))


def main():
    vectors = []
    for i, (size, tc, enc, kw) in enumerate(CASES):
        data = stream(size)
        ver, parts = split_qrs(data, tc, encoding=enc, **kw)
        vectors.append({
            "name": f"{i:02d}-{tc}-{enc}-{size}b-{json.dumps(kw, separators=(',', ':'))}",
            "input_hex": data.hex(),
            "input_sha256": hashlib.sha256(data).hexdigest(),
            "type_code": tc,
            "encoding": enc,
            "opts": kw,
            "version": ver,
            "parts": parts,
        })
    json.dump(vectors, sys.stdout, indent=1)
    sys.stdout.write("\n")
    print(f"generated {len(vectors)} vectors", file=sys.stderr)


if __name__ == "__main__":
    main()
