# Go 1.28rc1 compression measurements

On 2026-12-19, the default build took 4–13% less time than the merged
baseline on the four larger compressible fixtures. Against the same cache
with SIMD disabled, the observed reduction was 2–10% on those inputs.
These are medians from one Snapdragon X (X126100) on Windows ARM64.
Timing varied between runs. In particular, the small differences on logs
and random data fall within the observed variation. Random bytes rarely
produce long matches.

| Corpus | Baseline ms | New scalar ms | SIMD ms | vs baseline | vs new scalar | Baseline MiB/op | SIMD MiB/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| tiny-text | 16.93 | 17.68 | 15.77 | -6.9% | -10.8% | 1.15 | 1.15 |
| mixed-256k | 3007.73 | 3054.40 | 2868.50 | -4.6% | -6.1% | 35.59 | 27.58 |
| web-assets-256k | 848.98 | 756.30 | 742.50 | -12.5% | -1.8% | 15.52 | 11.52 |
| records-logs-256k | 936.02 | 924.88 | 900.26 | -3.8% | -2.7% | 15.33 | 11.32 |
| real-files-256k | 810.71 | 798.64 | 721.87 | -11.0% | -9.6% | 15.66 | 15.65 |
| random-256k | 245.77 | 251.87 | 231.83 | -5.7% | -8.0% | 41.03 | 41.02 |

Negative percentages mean less time. MiB/op measures total bytes allocated
when compressing one input. The two new builds had identical median
allocation sizes and counts. For mixed text,
the cache change saved about 8 MiB per operation. For web assets and logs
it saved about 4 MiB each. On tiny text it cost 496 additional bytes.
See [all six rounds](windows-arm64.csv) for the individual samples.

## Peak memory

Each [memory sample](peak-working-set.csv) ran one corpus in a fresh
process. A PowerShell parent polled the Windows peak working set counter
every 10 ms until the child exited. This includes the test binary, Go
runtime and corpus setup. The table shows medians from four rounds,
alternating which binary ran first.

| Corpus | Baseline MiB | SIMD MiB | Reduction |
| --- | ---: | ---: | ---: |
| mixed-256k | 44.72 | 38.41 | 14.1% |
| web-assets-256k | 25.98 | 24.20 | 6.8% |
| records-logs-256k | 25.95 | 24.21 | 6.7% |

## What changed

- The match cache keeps a length and distance together. When all usable
  lengths have the same distance, that pair is the entire run. Multiple
  runs still use the bounded storage area.
- The standard SIMD implementation compares 16-bit distances in parallel
  and finds the first unequal lane. A final overlapping load stays within
  the slice even when the length is not a multiple of the vector width.
- On ARM64 the parser tests four vectors of costs together for ranges of
  32 or more entries. The scalar loop finds the first strict improvement
  in the first group with a hit. Testing a vector at a time was slower.
- Vectorizing match-byte comparisons and cost updates did not consistently
  improve compression. These operations remain scalar.

The focused ARM64 benchmarks used one CPU and three 200 ms samples per
build. Each scan allocated zero bytes. Median timings show why long runs
benefit most. The dispatch check adds overhead for very short slices,
which still take the scalar path.

| Scan | Scalar ns/op | Default ns/op |
| --- | ---: | ---: |
| 3 equal distances | 12.22 | 18.25 |
| 16 equal distances | 32.93 | 16.39 |
| 64 equal distances | 112.40 | 28.35 |
| 256 equal distances | 424.80 | 85.49 |
| 256 costs, no improvement | 239.00 | 186.80 |

The Windows amd64 binaries ran under x64 translation. The grouped cost
scan slowed down in that environment, so only the distance scan uses SIMD
on amd64 with Go 1.28. The [Go 1.27 Intel measurements](../metadata.txt)
used an older scalar parser. Check the SIMD workflow on native amd64 and
ARM64 runners with the final toolchain before publishing a release.

## Reproduction

Use Go 1.28rc1 with `CGO_ENABLED=0` and `GOARCH=arm64`. The reference
build is `aaba6bc`, which merged `main` at `196ee54` and retained the
deterministic benchmark corpora from the SIMD branch. The new scalar
control includes the cache changes. The normal build reported 128-bit
hardware vectors. All binaries used the same working directory, CRLF
fixtures, and the default 15 parsing iterations. The historical
`mixed-256k` input is 812,032 bytes.

```bash
# In a separate checkout of aaba6bc
go test -c -pgo=off -tags=purego -o /tmp/baseline .

# In the candidate checkout
go test -c -pgo=off -tags=purego -o /tmp/purego .
go test -c -pgo=off -o /tmp/simd .
for order in 'baseline simd purego' 'simd purego baseline' 'purego baseline simd' \
             'baseline simd purego' 'simd purego baseline' 'purego baseline simd'
do
  for build in $order
  do
    echo "$build"
    "/tmp/$build" -test.run '^$' -test.bench '^BenchmarkPureGoGzip$' \
      -test.cpu 1 -test.benchtime 1x -test.benchmem
  done
done
```

For the focused scans, use the two candidate binaries with
`-test.bench 'BenchmarkDistanceRunLength|BenchmarkFirstImprovableLength'`
and `-test.benchtime 200ms`.

Every timed sample includes one compression. The benchmark verifies a gzip
round trip outside the timer. All 18 [reference sizes and SHA-256 hashes](../main-digests.txt)
matched in a separate run, including both profiles on the six corpora and
the three formats on the generated fixture.
