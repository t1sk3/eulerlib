# Contributing to eulerlib

Bug reports and pull requests are welcome. This file says what a change needs before it can be merged.

## Check suite

CI runs these on every pull request, with the Go version from `go.mod` and with the latest stable Go. Run them before you push:

```sh
test -z "$(gofmt -l .)"
go mod tidy -diff
go vet ./...
go fix -diff ./...
go build ./...
go test -race ./...
go test -cover ./...
```

CI also runs two more jobs:

- **fuzz**: each fuzz target for 15 seconds, for example `go test -run '^$' -fuzz '^FuzzFactor$' -fuzztime 15s ./internal/mathx`. If you add a fuzz target, add it to the list in `.github/workflows/go.yml`.
- **api compatibility**: [gorelease](https://pkg.go.dev/golang.org/x/exp/cmd/gorelease) against the latest release. It fails on any incompatible change to the exported API. Run it locally with `go run golang.org/x/exp/cmd/gorelease@latest` on a clean working tree.

## Tests

- **Compare against a reference.** Test a function against an independent implementation: `math/big`, plain `int` arithmetic that cannot overflow for the inputs, or a brute-force search. Do not use the function, or a helper it shares, as its own reference.
- **Test small types exhaustively.** If every input of an 8-bit or 16-bit type can be checked in about a second, check them all.
- **Test boundary values for wide types.** For 32- and 64-bit types, combine random inputs with the values at the edges: the minimum, minimum + 1, −1, 0, 1, maximum − 1, the maximum, and inputs whose intermediate results overflow. A generic function needs tests for both signed and unsigned types.
- **Check every stream.** Every function that returns a `stream.Stream` must pass `testutil.Reusable` (consuming it twice gives the same elements) and `testutil.EarlyExit` (breaking out early leaves no goroutine behind).
- **Start a bug fix with a failing test.** Write a test that fails on `main` for the reason the bug describes, then fix the code. Never weaken or delete a test to make a change pass.
- **Measure performance claims.** Run `go test -bench … -count=10` before and after the change, compare the results with [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat), and put the numbers in the pull request.

## Overflow policy

Every doc comment says what happens at the edges: zero and negative inputs, the minimum value of a signed type, panics, and overflow.

- **Predicates and functions that return an `Optional` must be exact for every value of E.** A wrong `true` caused by a wrapped intermediate value is a bug. Use the 128-bit helpers in `internal/mathx`, or fall back to `math/big` when needed. Keep the common path free of allocations.
- **Functions that build large numbers may wrap,** as ordinary Go arithmetic does. Examples are `Pow`, `Lcm`, `Factorial`, `digits.Concat` and the `Nth*` functions. Their doc comments must say so.
- **Streams stop at the largest value of their element type** instead of overflowing.
- **Programmer errors panic.** Examples are a zero modulus, a negative exponent, and a base out of range. The doc comment must list each panic.

## Scope

eulerlib provides number theory and the tools that Project Euler solutions need. Before starting a new package or a new dependency, open an issue to discuss it. Every module dependency is passed on to every user.

Keep each pull request to one concern. If you notice an unrelated problem, open an issue for it instead of fixing it in the same pull request.

## Documentation

- Add an entry under `## Unreleased` in `CHANGELOG.md` for every change a user could notice, including a corrected result.
- [docs/reference.md](docs/reference.md) lists every exported identifier. Add yours to it.
- Every Go snippet in `readme.md` is repeated in `example_readme_test.go`, so `go test` checks that it compiles and prints what the readme claims. Change both together.
- Add a runnable `Example` for an exported function whose use is not obvious from its signature.
- Write plainly: no marketing language, badges or emoji.

## Releasing

Releases are made from `main` by a maintainer. The Go module proxy caches every version permanently, so a pushed tag must never be moved, deleted or recreated. To withdraw a version, add a `retract` directive to `go.mod` and release a new version that includes it.

1. **Changelog.** Make sure every merged change a user could notice has an entry. In a pull request, rename the entries under `## Unreleased` to a section `## vX.Y.Z (YYYY-MM-DD)`, and leave an empty `## Unreleased` above it.
2. **Version.** Choose it by [semantic versioning](https://semver.org/), based on what was actually merged since the last tag (`git log --oneline vLAST..main`):
   - patch: bug fixes only, including corrected results, plus performance and documentation changes;
   - minor: new exported API, with nothing removed or changed;
   - major: a breaking change, which also needs a new module path (`/v5`).

   `go run golang.org/x/exp/cmd/gorelease@latest -version=vX.Y.Z` must agree, run on a clean checkout of the release commit.
3. **Green CI on the exact commit.** Tag only a commit on `main` whose own CI run passed: `gh run list --branch main --commit <sha>`. A green pull request does not count, because the squash commit is a different commit.
4. **Annotated tag.** Create it on that commit and push only the tag:

   ```sh
   git tag -a vX.Y.Z -m "eulerlib vX.Y.Z" <sha>
   git push origin vX.Y.Z
   ```

5. **GitHub release.** Create it from the changelog section:

   ```sh
   gh release create vX.Y.Z --verify-tag --title vX.Y.Z --notes-file notes.md
   ```

6. **Check the proxy.** `GOPROXY=https://proxy.golang.org go list -m -retracted github.com/t1sk3/eulerlib/v4@vX.Y.Z` must show the new version.
