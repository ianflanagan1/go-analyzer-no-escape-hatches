// Command go-analyzer-no-escape-hatches reports package unsafe, //go:linkname,
// cgo and code not written in Go, outside the standard library. Run it on
// the pattern all, with -test=false, to read every package the program
// builds.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/ianflanagan1/go-analyzer-no-escape-hatches/noescapehatches"
)

func main() {
	singlechecker.Main(noescapehatches.NewAnalyzer())
}
