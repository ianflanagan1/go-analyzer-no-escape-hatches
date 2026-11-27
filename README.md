# go-analyzer-no-escape-hatches

A Go analyzer that reports the ways code can step outside what the Go compiler checks, in every package a program builds except the standard library's.

## What it reports

- **An import of `unsafe`.** It lets code change memory that its declarations keep from change, such as another package's unexported fields.
- **An import of `C`.** cgo runs C code, which no Go check reads.
- **A `//go:linkname` directive.** It reaches a declaration another package keeps unexported. Go accepts one only in a file that imports `unsafe`, so that import is reported too.
- **A function with no Go body.** Its code is assembly, or comes from another package through the linker.
- **A file of the package that isn't Go,** such as assembly (`.s`), C or a prebuilt object (`.syso`). A C header isn't reported: only such a file reads it, and that file is reported.

The standard library's own uses aren't reported, since its code is the language's own implementation. A package counts as the standard library's when it is in no module with a path and its import path's first element has no dot.

cmd/cgo rewrites `import "C"` as `import _ "unsafe"`, the same import a file makes for `//go:linkname`. So in a package that uses cgo, that import is reported as one or the other. The other files cmd/cgo generates aren't reported again.

## Running

```sh
go get -tool github.com/ianflanagan1/go-analyzer-no-escape-hatches/cmd/go-analyzer-no-escape-hatches
go tool go-analyzer-no-escape-hatches -test=false all
```

- **The pattern `all`** reads every package the program builds, its dependencies among them; `./...` reads only the project's own.
- **`-test=false`** leaves out test files, which aren't part of the program.

It reads one build: the platform and build tags it runs with. Run it once for each build the program has.

It exits with status 3 when it reports anything.

## Developing

`devbox run -- task check` runs the type checks, linters and tests.
