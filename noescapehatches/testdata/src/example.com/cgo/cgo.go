// Package cgo calls C.
package cgo

// int twice(int x) { return 2 * x; }
import "C" // want `imports C`

// Twice returns 2x.
func Twice(x int) int {
	return int(C.twice(C.int(x)))
}
