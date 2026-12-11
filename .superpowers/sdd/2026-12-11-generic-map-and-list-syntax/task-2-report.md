# Task 2 report

## Status

Implemented recursive semantic and template types with list/map child pointers. Added recursive type resolution, map key validation, nil placement validation, container-aware struct cycle traversal, Go/TypeScript/documentation type rendering, and migrated existing list rendering paths to recursive child nodes. The parser continues to reject legacy `[T]` syntax per its existing contract.

## Verification

- `go test ./internal -run 'TestResolve(RecursiveContainerTypes|RejectsUnsupportedMapKeys|RejectsNilInContainer|RejectsCyclesThroughContainers)$'` passed.
- `go test ./internal` remains blocked by fixture tests that parse the repository's legacy `[T]` schema while the parser correctly rejects that syntax. Fixtures are intentionally unchanged in this task.

## Commit

`34e2b0b8e47b052aba3bdfbdc2d2f468d34f2c3e feat: add recursive semantic container types`

`8b2add5 docs: report recursive semantic type task`

`2763bf1 test: cover recursive semantic container types`

## Concern

Fixture synchronization remains pending until the separate fixture migration updates legacy `[T]` schemas to generic `list<T>` syntax.

## Reviewer round 1 fixes

- Restored parser rejection of legacy `[T]` syntax and strengthened `TestParseOldListSyntaxRejected` to check the deprecation error.
- Added `bool` to the approved map-key set.
- Added a positive map-key matrix for `bool`, all signed and unsigned integer widths, `text`, and a declared enum. Rejection cases cover `f32`, `f64`, `bin`, structs, lists, and maps.
- Exact focused test output:

```text
$ go test ./internal -run 'Test(ParseOldListSyntaxRejected|ResolveRecursiveContainerTypes|ResolveRejectsUnsupportedMapKeys|ResolveRejectsNilInContainer|ResolveRejectsCyclesThroughContainers)$' -count=1
ok   sb/internal 0.004s
```

- Positive map-key matrix output:

```text
$ go test ./internal -run 'TestResolveAcceptsApprovedMapKeys$' -count=1
ok   sb/internal 0.005s
```
