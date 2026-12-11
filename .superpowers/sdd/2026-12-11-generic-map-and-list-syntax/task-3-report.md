# Task 3 report

## Status

Partial. The generated Go runtime now embeds callback-based map body helpers. Generator integration for struct fields, RPC arguments/results, recursive map/list values, direct key encodings, and nil struct map values remains incomplete. `TestGoGeneratorWritesRecursiveMapCodec` has not been added.

## Implementation

- Added `SizeMapBody`, `SetMapBody`, and `GetMapBody` in `internal/tpl_go_runtime_map.go.txt`.
- Map body size includes a u8 count and encoded keys. Counts above 255 fail.
- Setter sorts by encoded key bytes and rejects canonical-byte collisions before writing.
- Getter accepts input order and rejects duplicate decoded keys.
- Added runtime embed registration and a test that parses rendered runtime source and checks helper presence.

## Validation

- `go test ./internal -run '^TestGoRuntimeRendersMapBodyHelpers$'` passed.
- `go test ./internal -run '^TestGoGeneratorWritesRecursiveMapCodec$'` exited successfully with no tests to run.
- `go test ./internal` failed only in fixture-dependent tests that parse existing deprecated `[T]` syntax. Failures were `TestFixturesAreUpToDate`, `TestResolveRejectsStructRefCycles/recursion_through_list`, and `TestTsGeneratedFilesAreSelfConsistent`.
- `git diff --check` passed.

## Concerns

The requested end-to-end feature is not complete. In particular, generated schemas cannot yet use map fields or direct RPC maps, and no generated-package runtime round-trip test verifies ordering, collisions, duplicates, or nested containers. Fixture updates were intentionally out of scope.
