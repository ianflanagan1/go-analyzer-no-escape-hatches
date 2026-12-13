# go-analyzer-no-escape-hatches

A Go analyzer that reports the ways code can step outside what the Go compiler checks, in every package a program builds except the standard library's.

## What it reports

- **An import of `unsafe`.** It lets code change memory that its declarations keep from change, such as another package's unexported fields.
- **An `unsafe.Pointer` in a file that doesn't import `unsafe`.** Such a file can still be given one, as `reflect.Value`'s `UnsafePointer` method gives one, and convert it to any pointer type. The first expression or variable of that type in the file is reported, once, as an import is.
- **An import of `C`.** cgo runs C code, which no Go check reads.
- **A `//go:linkname` directive.** It reaches a declaration another package keeps unexported. Go accepts one only in a file that imports `unsafe`, so that import is reported too.
- **A function with no Go body.** Its code is assembly, or comes from another package through the linker.
- **A file of the package that isn't Go,** such as assembly (`.s`), C or a prebuilt object (`.syso`). A C header isn't reported: only such a file reads it, and that file is reported.

The standard library's own uses aren't reported, since its code is the language's own implementation. A package counts as the standard library's when it is in no module with a path and its import path's first element has no dot.

cmd/cgo rewrites `import "C"` as `import _ "unsafe"`, the same import a file makes for `//go:linkname`. So in a package that uses cgo, that import is reported as one or the other. The other files cmd/cgo generates aren't reported again. Any file can claim to be cmd/cgo's output, so the claim is trusted only in a package that has a rewrite of an `import "C"`, whose import is always reported: a file that claims it elsewhere is read like any other.

## Running

```sh
go get -tool github.com/ianflanagan1/go-analyzer-no-escape-hatches/cmd/go-analyzer-no-escape-hatches
go tool go-analyzer-no-escape-hatches -test=false ./...
```

- **The pattern `./...`** reads the project's own packages. Each first-party dependency runs the analyzer on its own packages in its own checks, and each third-party one is vetted before it is added, so reading dependencies again with `all` would only repeat that work.
- **`-test=false`** leaves out test files, which aren't part of the program.

It reads one build: the platform and build tags it runs with. Run it once for each build the program has.

It exits with status 3 when it reports anything.

## Developing

Run `devbox run -- task setup` once after cloning: it turns on the git
pre-commit hook in `.githooks/`. Before each commit the hook runs `task
pre-commit`, which applies the fixers (formatting, imports, `go mod tidy`),
then runs vet, golangci-lint, the custom analyzers and the unit tests, as
[go-preset-ianf-strict-2](https://github.com/ianflanagan1/go-preset-ianf-strict-2)
gives them, and adds the fixers' changes to the commit. Stage everything
first (`git add -A`): the hook refuses a commit that leaves changes unstaged
or files untracked. `devbox run -- task check` is CI's version: it changes
nothing, and fails where a fixer would change a file. `devbox run --
task --list` lists the rest.

To run parallel Claude Code sessions, each in its own worktree, start each with
`task agent:start` from the repository root. That needs the agent-worktrees
repository checked out at `~/projects/go/agent-worktrees`; the other tasks work
without it.
