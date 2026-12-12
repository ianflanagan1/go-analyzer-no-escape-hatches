package unsafevalue

import "example.com/pointers"

// ZeroAll sets what each pointer points at to zero.
func ZeroAll() {
	for _, p := range pointers.All() { // want `unsafe.Pointer`
		*(*int)(p) = 0
	}
}
