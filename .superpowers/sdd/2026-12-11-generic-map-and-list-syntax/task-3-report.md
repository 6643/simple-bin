# Task 3 report

## Status

Task 3 runtime helpers and executable behavior tests are complete. The overall map feature still depends on Task 4 generated-Go integration, which is outside Task 3 scope.

## Final implementation

- Added `SizeMapBody`, `SetMapBody`, and `GetMapBody`, plus `SizeValueList`, `SetValueList`, and `GetValueList`, in `internal/tpl_go_runtime_map.go.txt`.
- Map bodies include a u8 count, sort entries by encoded key bytes, reject encoded-key collisions and duplicate decoded keys, and accept any incoming entry order.
- Added rendered-runtime presence and syntax checks, plus executable behavior tests in a temporary Go module.

## Validation

- `go test ./internal -run 'Test(GoRuntimeRendersMapBodyHelpers|GoRuntimeMapBodyBehavior)$' -count=1` passed.
- `go test ./internal -count=1` is blocked by existing fixtures using deprecated `[T]` syntax. Failures are `TestFixturesAreUpToDate`, `TestResolveRejectsStructRefCycles/recursion_through_list`, and `TestTsGeneratedFilesAreSelfConsistent`, reporting `fixtures/schema.sb` line 48 or a derived parsing error.
- `git diff --check` passed.

## Scope boundary

Generated struct fields, RPC arguments/results, recursive map/list integration, and fixture updates are outside this task and remain for the relevant follow-up work, including Task 4 Go generator integration.

## First attempt history

The initial pass added map-body helpers and a rendered-source parse/assertion test, but lacked recursive-value list helpers and executable generated-runtime behavior coverage. Those gaps were closed in the final implementation above.

## Round 1 fix: empty map body

- TDD red: after changing the executable test to require size 0 and an unchanged empty destination buffer, `go test ./internal -run 'Test(GoRuntimeRendersMapBodyHelpers|GoRuntimeMapBodyBehavior)$' -count=1` failed in the temporary module with `empty map size = 1, <nil>`.
- Implemented early returns for empty maps in `SizeMapBody` and `SetMapBody`, preserving the existing count-limit validation.
- TDD green: the same command completed with `ok sb/internal 0.214s`.
