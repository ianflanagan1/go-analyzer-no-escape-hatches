// Package pointers hands out unsafe.Pointer values, for packages that don't
// import unsafe to use.
package pointers

import "unsafe"

var target int

// All returns pointers to target.
func All() []unsafe.Pointer { return []unsafe.Pointer{unsafe.Pointer(&target)} }

// One returns a pointer to target.
func One() (unsafe.Pointer, bool) { return unsafe.Pointer(&target), true }
