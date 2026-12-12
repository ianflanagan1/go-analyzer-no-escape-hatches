// Package linkname reaches the runtime's unexported random number source.
package linkname

import _ "unsafe" // want `imports unsafe`

//go:linkname fastrand runtime.cheaprand // want `go:linkname`
func fastrand() uint32 // want `no Go body`
