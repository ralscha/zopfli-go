# zopfli-go

`zopfli-go` is a pure Go implementation of Zopfli-style compression for `gzip`, `zlib`, and raw `deflate` output.

## Go Usage

```go
package main

import zopfli "github.com/ralscha/zopfli-go"

func main() {
	compressed := zopfli.Gzip([]byte("hello, world"))
}
```

For custom tuning, use `DefaultOptions()` and call `Compress` with `FormatGzip`, `FormatZlib`, or `FormatDeflate`.

```go
package main

import zopfli "github.com/ralscha/zopfli-go"

func main() {
	options := zopfli.DefaultOptions()
	options.NumIterations = 5
	options.BlockSplittingMax = 8

	compressed := zopfli.CompressParallel(&options, zopfli.FormatGzip, []byte("hello, tuned world"), 4)
}
```

### Fast profile

`FastOptions()` starts with `DefaultOptions()` and changes exactly one setting:
`NumIterations` is reduced from `15` to `3`.

| Setting | Default | Fast |
| --- | ---: | ---: |
| Optimal parsing iterations | 15 | 3 |
| Block splitting | enabled | enabled |
| Maximum split points | 15 | 15 |

Fewer parsing iterations reduce CPU time, but can produce a slightly larger
compressed file because fewer candidate parses are evaluated. The output is
still a normal, deterministic gzip, zlib, or deflate stream. Fast mode does not
enable parallelism; use `CompressParallel` or CLI `--workers-per-file`
separately when compressing a large input.

```go
options := zopfli.FastOptions()
compressed := zopfli.Compress(&options, zopfli.FormatGzip, data)
```

The CLI `--fast` flag applies the same three-iteration profile. Explicit
`--iterations`, `--block-splitting`, and `--block-splitting-max` flags take
precedence over the profile.

`Compress` is serial. `CompressParallel` bounds parallel analysis inside one
file; keep its worker count at `1` when compressing many files concurrently, or
increase it for a small number of large inputs. Worker counts are capped at
`MaxCompressionWorkers` (currently `4`). For each active 1 MiB input block, the
match cache uses about 12 MiB of metadata. Single-distance matches fit in
that metadata. Matches with multiple distances use 4 extra bytes per run.
The cache is capped at 60 MiB. Parsing and token buffers require additional memory.
The CLI divides its default `--jobs` value by `--workers-per-file` so the two
levels of concurrency do not multiply by default; an explicit `--jobs` value
overrides that safeguard.

## CLI Usage

The repository includes a file-oriented CLI for precompressing web assets into adjacent `.gz` files.

```bash
./zopfli-go --help
./zopfli-go --jobs 8 public
./zopfli-go --fast public
./zopfli-go --fast --jobs 1 --workers-per-file 4 large-asset.js
./zopfli-go --include-suffix .js --exclude-suffix .min.js public
./zopfli-go public assets/app.js
./zopfli-go --json public
```

Behavior:

- File and directory inputs are accepted.
- Directories are walked recursively.
- Outputs are written next to the source file as `filename.ext.gz`.
- Files are skipped when the `.gz` output is larger than or equal to the original.
- When a file is skipped for size, any stale adjacent `.gz` output from an earlier run is removed.
- Existing `.gz` files are ignored as inputs unless `--allow-gzip-inputs` is set.

Supported CLI flags:

- `-j`, `--jobs`
- `--fast`
- `-i`, `--include-suffix` and `-x`, `--exclude-suffix` (repeatable, matched against relative paths or base filenames)
- `--allow-gzip-inputs`
- `-n`, `--iterations`
- `--workers-per-file`
- `--block-splitting`
- `--block-splitting-last=false|true|both` (deprecated compatibility option)
- `--block-splitting-max`
- `-v`, `--verbose`
- `-V`, `--verbose-more`
- `-J`, `--json`

## SIMD

With [Go 1.28](https://tip.golang.org/doc/go1.28), ordinary builds use the
standard `simd` package to scan equal LZ77 match distances. On arm64, the
optimal parser also checks groups of costs for the first strictly greater
value. Ties keep the existing parse. Short ranges and machines where Go
emulates SIMD use scalar code.

```bash
go test ./...
go test -tags=purego ./...
GODEBUG=simd=0 go test -count=1 ./...
```

The `purego` tag disables both vector scans. Go 1.27 builds use scalar
code by default and still support the original `GOEXPERIMENT=simd` AVX
cost scan on amd64.

On a Snapdragon X running Windows on ARM64, the optimized build took 4–13%
less time than the merged scalar baseline on the larger compressible gzip
fixtures. Both used Go 1.28rc1. Reusing the longest match for single-distance
runs saved about 4 MiB of allocations per 256 KiB web or log input even
with SIMD disabled.
See the [Go 1.28rc1 measurements](testdata/bench-results/simd/go1.28rc1/README.md)
for the scalar control, sampling variation and reproduction steps.
The [older Intel results](https://github.com/ralscha/zopfli-go/blob/e6ff154e6e50db3ebf0b377d8c924934e2b28fe2/README.md#experimental-simd)
cover the Go 1.27 experiment with an earlier scalar baseline.

## Benchmarks

The table below is updated by the benchmark workflow on branch pushes and workflow dispatches.

Benchmark comparisons use the original upstream Zopfli implementation from https://github.com/google/zopfli.

The historical `mixed-256k` benchmark uses 793 KiB (812,032 bytes). Its name
and input stay unchanged so CI can compare results across revisions.

<!-- benchmark-summary:start -->

| Corpus | GoMs | PgoMs | CMs | PGO/Go | Go/C | PGO/C | GoBytes | CBytes | GzipBytes |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| mixed-256k | 1670.98 | 1645.57 | 5903.36 | 0.98 | 0.28 | 0.28 | 3162 | 3162 | 3201 |
| random-256k | 131.22 | 124.04 | 343.90 | 0.95 | 0.38 | 0.36 | 262183 | 262183 | 262204 |
| real-files-256k | 474.76 | 454.81 | 2036.67 | 0.96 | 0.23 | 0.22 | 4649 | 4649 | 5033 |
| records-logs-256k | 552.72 | 530.73 | 1867.04 | 0.96 | 0.30 | 0.28 | 2510 | 2510 | 2661 |
| tiny-text | 9.54 | 9.29 | 26.37 | 0.97 | 0.36 | 0.35 | 58 | 58 | 62 |
| web-assets-256k | 466.39 | 452.67 | 1865.30 | 0.97 | 0.25 | 0.24 | 3756 | 3756 | 4073 |

<!-- benchmark-summary:end -->


## Development

The minimum Go version is declared in `go.mod`. Use Go 1.28 or newer to
exercise the standard SIMD implementation.

Run the package tests with:

```bash
go test ./...
```

Generate the benchmark summary locally with:

```bash
go run ./cmd/zopfli-task bench-summary
```

## Releases

GitHub releases are produced by GoReleaser from version tags such as `v1.0.0`.

Release assets are archived as `.tar.gz` on Linux and macOS, and as `.zip` on Windows.

Those release assets are consumed directly by `bread-compressor-cli` when its `--use-zopfli-go` flag is enabled.
