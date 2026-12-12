// Package unsafeuse reads an unexported field of another package's struct.
package unsafeuse

import (
	"strings"
	"unsafe" // want `imports unsafe`
)

// Length reads strings.Builder's unexported buf through its address.
func Length(b *strings.Builder) int {
	return len(*(*[]byte)(unsafe.Pointer(b)))
}
