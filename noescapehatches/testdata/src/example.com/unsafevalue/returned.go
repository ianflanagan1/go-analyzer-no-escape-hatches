package unsafevalue

import "example.com/pointers"

// ZeroOne sets what the pointer points at to zero.
func ZeroOne() {
	if p, ok := pointers.One(); ok { // want `unsafe.Pointer`
		*(*int)(p) = 0
	}
}
