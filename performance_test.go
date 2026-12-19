package zopfli

import (
	"bytes"
	"testing"
)

func TestFirstImprovableLengthBoundaries(t *testing.T) {
	var costs [maxMatch + 1]float64
	for start := minMatch; start <= maxMatch; start++ {
		for _, end := range []int{min(start+6, maxMatch), min(start+7, maxMatch), min(start+8, maxMatch), maxMatch} {
			for want := start; want <= end+1; want++ {
				if want <= end {
					costs[want] = 1
				}
				got := firstImprovableLength(costs[:], start, end, 0)
				if want <= end {
					costs[want] = 0
				}
				if got != want {
					t.Fatalf("range [%d, %d] got %d, want %d", start, end, got, want)
				}
			}
		}
	}
}

func TestFixedParseBudget(t *testing.T) {
	for _, data := range [][]byte{[]byte("x"), cacheIntegrationMixedFixture(), bytes.Repeat([]byte("a short phrase"), 256)} {
		var scratch compressionScratch
		var state blockState
		state.initForOptimalParse(nil, 0, len(data), &scratch.lmc)
		var store lz77Store
		store.init(data)
		got := lz77OptimalFixedWithScratch(&state, data, 0, len(data), &store, &scratch, largeFloat)
		want := calculateBlockSizeWithScratch(&store, 0, store.size, 1, &scratch.huffman)
		if got != want {
			t.Fatalf("fixed parse cost %v, recomputed %v", got, want)
		}
		tokens := store.size
		for _, limit := range []float64{want - 1, want} {
			store.reset()
			got = lz77OptimalFixedWithScratch(&state, data, 0, len(data), &store, &scratch, limit)
			wantTokens := 0
			if limit == want {
				wantTokens = tokens
			}
			if got != want || store.size != wantTokens {
				t.Fatalf("budget %v, got %v bits and %d tokens, want %v bits and %d tokens", limit, got, store.size, want, wantTokens)
			}
		}
	}
}

func TestRepeatedModelMatchesUncachedIterations(t *testing.T) {
	for _, data := range [][]byte{cacheIntegrationMixedFixture(), bytes.Repeat([]byte("abcabcabd"), 140)} {
		for _, iters := range []int{1, 3, 6, 7, 8, 15} {
			var got, want lz77Store
			var scratch compressionScratch
			var cached, plain blockState
			cached.initForOptimalParse(nil, 0, len(data), &scratch.lmc)
			plain.initWithCache(nil, 0, len(data), false)
			got.init(data)
			want.init(data)
			lz77OptimalWithScratch(&cached, data, 0, len(data), iters, &got, &scratch)
			lz77OptimalWithScratch(&plain, data, 0, len(data), iters, &want, &scratch)
			assertCacheIntegrationStoreEqual(t, &got, &want)
		}
	}
}

func TestBitWriterReleasesOversizedOutput(t *testing.T) {
	const capacity = 128 * 1024
	writer := newBitWriter(capacity)
	writer.addBits(0x15, 5)
	original := &writer.out[0]
	out := writer.bytes()
	if !bytes.Equal(out, []byte{0x15}) || &out[0] == original || cap(out) >= capacity {
		t.Fatalf("small output %x retained capacity %d", out, cap(out))
	}

	writer = newBitWriter(capacity)
	writer.out = writer.out[:capacity/2]
	original = &writer.out[0]
	if &writer.bytes()[0] != original {
		t.Fatal("copied a half-full buffer")
	}
}
