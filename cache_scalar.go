//go:build !go1.28 || purego

package zopfli

func distanceRunLength(values []uint16) int {
	return distanceRunLengthScalar(values)
}
