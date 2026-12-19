//go:build go1.28 && !purego

package zopfli

import "simd"

func distanceRunLength(values []uint16) int {
	width := simd.Uint16s{}.Len()
	if simd.Emulated() || len(values) < width {
		return distanceRunLengthScalar(values)
	}
	needle := simd.BroadcastUint16s(values[0])
	last := len(values) - width
	for i := 0; i < last; i += width {
		diff := simd.LoadUint16s(values[i : i+width]).NotEqual(needle)
		if diff.Any() {
			return i + diff.TrailingZeros()
		}
	}
	// End the last vector at the slice boundary. Any overlapping lanes
	// already matched. An empty mask has width trailing zeros.
	return last + simd.LoadUint16s(values[last:]).NotEqual(needle).TrailingZeros()
}
