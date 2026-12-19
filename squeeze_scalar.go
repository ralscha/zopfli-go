//go:build purego || (go1.28 && !arm64) || (!go1.28 && (!goexperiment.simd || !amd64))

package zopfli

func firstImprovableLength(costs []float64, start, end int, threshold float64) int {
	return firstImprovableLengthScalar(costs, start, end, threshold)
}
