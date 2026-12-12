// Package clean uses reflection and the standard library's own unsafe code, and must pass.
package clean

import (
	"reflect"
	"strings"
)

// Fields returns the names of t's fields.
func Fields(t reflect.Type) string {
	var names []string
	for i := range t.NumField() {
		names = append(names, t.Field(i).Name)
	}
	return strings.Join(names, ",")
}
