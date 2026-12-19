//go:build go1.28 && !purego

package zopfli

import (
	"os"
	"simd"
	"testing"
)

func TestSIMDConfig(t *testing.T) {
	t.Logf("simd.VectorBits() = %d, simd.Emulated() = %v", simd.VectorBits(), simd.Emulated())
	if os.Getenv("GODEBUG") == "simd=0" && !simd.Emulated() {
		t.Fatal("GODEBUG=simd=0 did not exercise the scalar fallback")
	}
}
