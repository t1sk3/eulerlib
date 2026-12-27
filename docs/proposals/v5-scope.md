# Proposal: what, if anything, should go into v5

> **Status:** v5 was prepared after go-utils v0.9.0 moved the go-utils types eulerlib exposes to new import paths. It removes the deprecated wrappers (option 1C completed). Before v5.0.0 was tagged, the maintainer also chose part of option 2B: sequences are returned as `iter.Seq` and `iter.Seq2`, and missing results as `(value, ok)`. Pipelines still work by wrapping an iterator with go-utils' `stream.FromSeq`, so eulerlib provides no combinators of its own. The collectors, `vector.Vec2` and the go-utils constraints stay.

Status: decided for the optional packages (see Decision); the go-utils part is still a proposal. Written against main at 43ee09c (after v4.1.1 was prepared). Nothing in this document changes v4.

## Decision (2026-12-24)

The maintainer chose to move `plot`, `progress` and `stopwatch` into a **workbench module in this repository**, `github.com/t1sk3/eulerlib/workbench`. It starts at v1.0.0 with today's API, and the eulerlib v4 packages become deprecated wrappers around it. `geometry` stays in eulerlib, because it is mathematics. This is option 1C below, done as a nested module with its own path rather than a separate repository, and additively, so it needs no v5. The work is in #34 (the module) and #35 (the wrappers), released in v4.2.0.

What building it showed:

- **Type identity.** Aliasing the v4 types to the workbench types (`type Point2D[E] = wplot.Point2D[E]`) is not compatible: apidiff reports `Option`, `Point2D` and `Point3D` as changed, because their identity moves to another package. The v4 `plot` and `stopwatch` packages therefore keep their own types and convert. apidiff then finds no differences from v4.1.1.
- **Dependencies during v4.** Because the wrappers require the workbench, eulerlib's module graph is unchanged during v4. `go list -m all` is identical apart from the workbench line. The dependency benefit measured in section 1 arrives only when a v5 drops the wrappers. Until then, the gain is one implementation, separate versioning for the tools, and a clear home for them.
- **Release order.** The workbench must be tagged (`workbench/v1.0.0`) before eulerlib can require it. Since a deprecation needs a minor release, the eulerlib release after that is v4.2.0.

The rest of this document is the analysis as it was written before the decision.

## Summary

**Recommendation: do not start v5 now.** The two problems that might justify it are real, but smaller than they look, and each can be reduced inside v4 without breaking anyone:

- The optional packages cost a user who doesn't import them almost nothing: no extra code compiled and no extra `go.sum` entries. The one real effect is that their requirements can raise the versions a user selects (measured below).
- The go-utils v0 exposure is the larger risk. A v5 can't remove it without changing about three quarters of the exported signatures. A CI job that tests against the newest go-utils catches the failure mode eulerlib can control, at almost no cost.

v3.0.0 and v4.0.0 were tagged 11 days apart, on 2026-10-30 and 2026-11-10. A third import-path change within two months would cost every user more than either problem costs them today. Revisit if one of the triggers at the end of this document occurs.

## 1. Optional packages: plot, progress, stopwatch, geometry

### What they depend on

Measured with `go list -deps` on main:

| Package | Third-party modules it imports |
|---|---|
| `stopwatch` | none |
| `geometry` | go-utils (as do all the numeric packages) |
| `plot` | go-echarts/v2 |
| `progress` | schollz/progressbar/v3, which brings mitchellh/colorstring, rivo/uniseg, golang.org/x/sys, golang.org/x/term |

`stopwatch` and `geometry` add no dependencies, so moving them out would change nothing in anyone's dependency graph. The question is really only about `plot` and `progress`.

### What a user pays today

I made scratch modules that require eulerlib (with a `replace` to this checkout) and import one package each, then ran `go mod tidy` and `go build`:

| User imports | Indirect lines added to `go.mod` | `go.sum` lines | Other modules in `go list -m all` | Non-std packages compiled | Binary size |
|---|---|---|---|---|---|
| `primes` only | 1 (go-utils) | 2 | 7 | 9 | 2.95 MB |
| `plot` | 2 | 12 | 13 | 12 | 3.47 MB |
| `progress` | 6 | 24 | 15 | 27 | 5.63 MB |

A `primes`-only user downloads, compiles and records only go-utils. Go's module graph pruning (go ≥ 1.17) keeps the rest out of `go.sum`, and `go mod why -m github.com/schollz/progressbar/v3` reports "main module does not need module".

There is one effect that does reach them. eulerlib's `go.mod` requirements still take part in minimal version selection. A module that requires `golang.org/x/sys v0.30.0` and imports only `eulerlib/v4/primes` ends up with **x/sys v0.50.0**, because eulerlib's `go.mod` lists x/sys (for progressbar). The same applies to x/term and uniseg. That is usually harmless, since x/sys upgrades are compatible, but it is an upgrade the user didn't ask for, caused by a package they don't use.

### Options

**A. Leave them in the module.** No cost to anyone now. The MVS effect above remains.

**B. Nested modules at the same paths** (`github.com/t1sk3/eulerlib/v4/plot` gets its own `go.mod`). The import paths do not change, so user code keeps compiling. But:
- A package moving from one module to another is a known source of `ambiguous import` errors. A user who has the new nested module, but an eulerlib version from before the split, gets the package from two modules. Avoiding that needs a careful release order: tag the nested module first, then release an eulerlib version that drops the package and requires the nested module at that version.
- Every nested module is tagged and released on its own (`plot/v4.2.0`), which doubles the release checklist.
- The root module still has to require the nested modules during the transition, so the MVS effect disappears only after a later release removes that requirement.

I have not tried this transition in a scratch module, and gorelease's verdict on it is untested. If this option is chosen, prototype it first.

**C. A separate repository** (for example `github.com/t1sk3/eulerlib-plot`). This is the cleanest split, but the import path changes. That is breaking: in v4 it can only be an addition, keeping the old packages (possibly as deprecated forwarders, which keep the dependency). The old packages could be removed only in a v5.

### Assessment

Option B is the only one that helps without a major version, and its benefit is limited to removing an MVS upgrade of x/sys, x/term and uniseg for users who don't import `progress` or `plot`. That benefit doesn't justify a multi-module repository and its release overhead. **Leave them** (option A). If it becomes necessary, prefer B over C, because B can ship in v4.

## 2. The go-utils v0 exposure

### How much of the API it is

Counted with `go doc -short` over every public package. 158 of the 210 exported functions and methods mention a go-utils type:

| go-utils type | Exported signatures using it |
|---|---|
| `constraints.*` (Integer, Signed, ...) | 149 |
| `stream.Stream` | 25 |
| `optional.Optional` | 8 |
| `pair.Pair` | 8 |
| `vector.Vec2` / `Vec3` | 9 |

### How it has actually broken

go-utils' own changelog says that, besides its minor releases, three patch releases were incompatible: v0.6.1, v0.6.2 and v0.7.1. eulerlib has been affected once: v3.1.0 had to switch to methods when go-utils v0.6.1 removed the package-level `stream.Map`, `Fold` and so on.

I tested the current state. With go-utils v0.7.3 selected (the newest version, five releases past eulerlib's v0.6.1), **eulerlib's entire test suite passes**. Between v0.6.1 and v0.7.3, though, `stream.Chunk`, `Enumerate`, `Window` and `Zip` changed from functions to methods. eulerlib doesn't use them, but a user who writes `stream.Chunk(primes.All[int](), 3)` against v0.6.1 stops compiling once anything else in their build requires go-utils v0.7.

That is the shape of the risk. Most of the time, a go-utils break affects code users wrote against go-utils, not eulerlib, and no eulerlib change can prevent that. Only a v5 that stops returning go-utils types could.

### Options

**A. go-utils reaches v1.** This removes the problem at its source, and needs no eulerlib major version: v1 keeps the same module path, so eulerlib's types stay identical and eulerlib could require v1 in a v4 minor release. It is not in this repository's control, and nothing indicates a date.

**B. eulerlib v5 returns standard types.**
- `iter.Seq[E]` instead of `stream.Stream[E]` (25 signatures).
- `(E, bool)` instead of `optional.Optional[E]` (8).
- Exported eulerlib structs instead of `pair.Pair` and `vector.Vec*` (17).
- A local or standard constraint, for example `cmp.Ordered` where possible, instead of `constraints.Integer` (149).

Costs:
- Every user must change their import path.
- Most must rewrite stream pipelines, because `iter.Seq` has no `Filter`, `Limit` or `Map` methods. The readme's palindromic-primes one-liner becomes a loop, or a call to a helper that eulerlib would then have to provide, which brings back a combinator library.
- The constraint swap alone touches 149 signatures, for no change in behaviour.

**C. Accept the risk, and detect breakage early.** Add a CI job (scheduled or per-PR) that runs `go get github.com/t1sk3/go-utils@latest && go test ./...`. A job like this fails as soon as a go-utils release breaks eulerlib, instead of when a user reports it. Measured today, it passes. It costs one more CI job of about a minute. Keep listing every go-utils upgrade in the changelog, as the readme already promises.

**D. An additive bridge in v4.** Add `iter.Seq` variants next to stream-returning functions. This grows the API with near-duplicates of 25 functions and doesn't reduce the exposure. It isn't worth it unless users ask for it.

### Assessment

**C now, and A if it happens.** B is the only full cure, and it costs every user more than the risk does, which has caused one eulerlib incident in its lifetime.

## 3. Does any of this justify a major version?

Not now:
- Each major version so far has made every user change imports. v3.0.0 (2026-10-30) and v4.0.0 (2026-11-10) were 11 days apart, and v4 is six weeks old. A v5 now would tell users that eulerlib's import path is not stable, which costs more than the problems above.
- Neither problem breaks anyone today. Section 1 is a version upgrade of compatible modules. Section 2 is a risk that a CI job can watch.
- The changes that would need v5 (option 2B, and option 1C if the old packages are removed) are large and mostly mechanical. They are worth doing once, together, and only when there is a concrete reason.

"Do nothing" is a valid result here, and it is close to the recommendation. The only proposed work is small and can ship in v4.

## Recommendation

1. **v4, now:** add the go-utils@latest CI job (option 2C). It is a CI change, with no API change.
2. **v4, now:** nothing for the optional packages (option 1A).
3. **Reconsider a v5** only if one of these occurs:
   - go-utils releases a version that eulerlib cannot build against, and the fix cannot stay compatible.
   - A user reports a real problem caused by progress or plot dependencies, such as a version conflict or a license or audit concern.
   - Enough other breaking changes accumulate that one v5 can bundle them with option 2B.
4. **If v5 happens,** do it as one release: standard types (2B), `plot` and `progress` either nested (1B) or separate (1C), and a migration guide in `docs/upgrading.md` like the v4 one.

## How the numbers were measured

All on an Apple M5, macOS 27.3.1, go1.27.5, on 2026-12-24:
- **Dependency table:** a module `example.com/user` with `require github.com/t1sk3/eulerlib/v4 v4.1.0` and `replace` to this checkout. It imports one package; then `go mod tidy`, `go list -m all`, `go list -deps .` and `go build`.
- **MVS effect:** the same setup, plus `require golang.org/x/sys v0.30.0` and an import of `golang.org/x/sys/unix`. After `go mod tidy`, `go list -m golang.org/x/sys` reports v0.50.0.
- **go-utils v0.7.3:** the same setup with `require github.com/t1sk3/go-utils v0.7.3`, then `go test github.com/t1sk3/eulerlib/v4/...`. Every package passes.
- **API diff:** `go doc -all` of `stream`, `types/optional`, `types/pair`, `types/vector` and `types/constraints`, compared between the v0.6.1 and v0.7.3 module-cache copies.
- **Signature counts:** `go doc -short` over every non-internal package, counted by type name.
