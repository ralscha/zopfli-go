//go:build go1.28 && !purego

package zopfli

import "simd"

func firstImprovableLength(costs []float64, start, end int, threshold float64) int {
	width := simd.Float64s{}.Len()
	if simd.Emulated() || end-start+1 < 32 {
		return firstImprovableLengthScalar(costs, start, end, threshold)
	}
	// Test four vectors with one branch. Once a group contains a hit,
	// the scalar scan resolves the first winning lane and any short tail.
	bound := simd.BroadcastFloat64s(threshold)
	for start+4*width <= end+1 {
		x := costs[start : start+4*width]
		a := simd.LoadFloat64s(x).Greater(bound)
		b := simd.LoadFloat64s(x[width:]).Greater(bound)
		c := simd.LoadFloat64s(x[2*width:]).Greater(bound)
		d := simd.LoadFloat64s(x[3*width:]).Greater(bound)
		if a.Or(b).Or(c.Or(d)).Any() {
			break
		}
		start += 4 * width
	}
	if start > end {
		return end + 1
	}
	return firstImprovableLengthScalar(costs, start, end, threshold)
}
