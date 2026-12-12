// Package unsafevalue changes memory through unsafe.Pointer values it is given,
// without importing unsafe.
package unsafevalue

import (
	"reflect"
	"strings"
)

// Clear empties b's unexported buf, through the pointer reflection gives.
func Clear(b *strings.Builder) {
	p := reflect.ValueOf(b).Elem().FieldByName("buf").Addr().UnsafePointer() // want `unsafe.Pointer`
	*(*[]byte)(p) = nil
}

// Set sets b's unexported buf through a reflect.Value made at the pointer.
func Set(b *strings.Builder) {
	field := reflect.ValueOf(b).Elem().FieldByName("buf")
	reflect.NewAt(field.Type(), field.Addr().UnsafePointer()).Elem().SetBytes(nil)
}
