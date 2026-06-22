# bbqr-go

A Go implementation of [BBQr](https://github.com/coinkite/BBQr) ("Better
Bitcoin QR"): split binary data into a series of QR-code text payloads and join
them back, in any order. Pure standard library, no dependencies.

This is a clean-room port of the public-domain Coinkite reference. It is
byte-for-byte compatible for the Hex (`H`) and Base32 (`2`) encodings, verified
by golden vectors generated directly from the Python reference (see
`testdata/gen_vectors.py`).

## Status

| Encoding         | Split (encode) | Join (decode) |
|------------------|----------------|---------------|
| `2` Base32       | yes            | yes           |
| `H` Hex          | yes            | yes           |
| `Z` Zlib+Base32  | not yet        | yes           |

`Z` decode works (raw DEFLATE via the standard library). `Z` encode is deferred:
Go's `compress/flate` cannot cap the window to the spec's `wbits=10` (1 KB), so a
Go-produced `Z` stream could carry back-references a strict 1 KB-window decoder
rejects. The main consumer (paper backup of an already-encrypted, incompressible
`.7z`) uses `2` exclusively, so this does not block it.

## API

```go
res, err := bbqr.Split(data, bbqr.TypeBinary, bbqr.EncBase32, bbqr.SplitOpts{})
// res.Version, res.Encoding, res.FileType, res.Parts ([]string)

fileType, data, err := bbqr.Join(res.Parts) // any order, dups allowed

hdr, err := bbqr.ParseHeader(res.Parts[0])  // hdr.Encoding/FileType/NumParts/Which
```

`SplitOpts` zero values use the reference defaults (MinVersion 5, MaxVersion 40,
MinSplit 1, MaxSplit 1295).

## Header format

```
B$        protocol magic (2 chars)
<enc>     '2' Base32 | 'H' Hex | 'Z' Zlib+Base32
<type>    'B' Binary | 'P' PSBT | 'T' Txn | 'U' Unicode | 'J' JSON | 'C' CBOR | 'X' Exec | ...
<NN>      total parts, two base36 digits (1..1295)
<nn>      this part index, two base36 digits (0-based)
```

## Testing

```
go test ./...                              # unit + golden + Z-decode vectors
# regenerate golden vectors (needs the Python reference installed):
cd testdata && python3 gen_vectors.py > vectors.json
```

## License

Public domain (Unlicense), matching the upstream BBQr reference. See `LICENSE`.
