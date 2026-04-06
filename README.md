# atlasunrank

Go library and CLI for **lexicographic combination enumeration**: counts, unranking, and streaming combinations with optional arbitrary-precision (`math/big`) paths.

## Layout

| Path | Role |
|------|------|
| Module root (`*.go`) | Library: `Count`, `CountBN`, `DecomposeUint64`, `DecomposeBN`, `UnrankLex`, `UnrankLexBN`, `Enumerate`, `EnumerateBN`, `Print` / `PrintBN`, `Parse` / `ParseFile`, `Version` |
| `cmd/atlasunrank/` | Command-line tool (compatible option style with BSD `getopt`, including clustered short options) |

## Build

```bash
cd atlasunrank
go build -o atlasunrank ./cmd/atlasunrank
```

## Library tests

```bash
go test ./...
```

## CLI notes

- **`-o`** forces the uint64 code path; omit it to use the big-integer path where counts or ranks exceed 64 bits.
- **Clustered flags** (e.g. `-tk 2`, `-tr 100`) are expanded like BSD `getopt`.
- **`-t -r N`** without **`-k`** requests totals over all non-empty subset sizes and grows as Θ(2^N)—use **`-k`** to bound set size for large **N**.
- **`-X` / `-F` / `-P`** transforms are not implemented in this release.

## License

BSD-2-Clause
