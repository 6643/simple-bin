# Task 4 implementation report

## Status

Implemented Go map struct-field codecs using the existing `TplType` map/list nodes and the runtime map body helpers. Direct API container framing remains outside this task as required by the amended plan.

## Changes

- Added map field state sizing, map body size calculation, map body writing, and map body decoding.
- Generated map key callbacks for bool, integer, text, and enum keys. Text keys include their direct-value state byte. Enum keys validate assignability and normalize before encoding.
- Generated recursive value callbacks for scalar values, enums, structs, lists, and maps. Tests cover lists of scalar values, lists of maps, and nested maps around lists. Struct values encode nil pointers as zero structs.
- Added `MapField` metadata for map zero checks, recursive validation, and type-aware equality. Equality handles structs, enums, binary values, floats, lists, and maps.
- Added generated-package tests for `map<text,u32>`, enum keys, struct values, nested map/list values, deterministic output across insertion order, round trips, duplicate keys, invalid map states, and non-empty state with zero count.

## Verification

- Passed `go test ./internal -run '^TestGoGeneratorWritesRecursiveMapFieldCodec$'`. This also builds and runs the generated package tests.
- `git diff --check` passed.
- `go test ./internal` remains blocked by existing fixture/schema syntax drift. `fixtures/schema.sb` still contains the removed `[T]` syntax, causing `TestFixturesAreUpToDate`, `TestTsGeneratedFilesAreSelfConsistent`, and one list-cycle semantic test to fail during parsing.

## TDD evidence

The initial implementation pass did not record a RED run. I reproduced RED in an isolated worktree at the pre-Task-4 commit `217d115`, copying in the Task 4 test before running it.

Command:

```text
go test ./internal -run '^TestGoGeneratorWritesRecursiveMapFieldCodec$'
```

Observed RED output:

```text
--- FAIL: TestGoGeneratorWritesRecursiveMapFieldCodec (0.12s)
    tpl_go_render_test.go:33: generate Go: 生成源码类型检查失败
          schema.gen.go:240:25: map[string]uint32 does not satisfy comparable
          schema.gen.go:241:25: map[Status]*Item does not satisfy comparable
          schema.gen.go:242:25: map[string][]uint32 does not satisfy comparable
          schema.gen.go:243:25: map[string]map[string][]uint32 does not satisfy comparable
          schema.gen.go:244:25: map[string][]map[string]uint32 does not satisfy comparable
          ... 其余 10 条略
FAIL
FAIL\tsb/internal\t0.121s
```

After Task 4 implementation, the same command passed. The focused test launches `go test .` in the generated package, which compiles the generated codec and runs the round-trip, ordering, and malformed-input tests.

Observed GREEN output:

```text
ok  	sb/internal	(cached)
```

To verify execution without the test cache, I also ran `go test -count=1 ./internal -run '^TestGoGeneratorWritesRecursiveMapFieldCodec$'`.

Observed output:

```text
ok  	sb/internal	0.447s
```

## Review notes

- The generated struct field validates invalid 2-bit map states and rejects state 1 with count 0. Recursive map/list values validate invalid states and zero counts. `GetMapBody` rejects duplicate decoded keys.
- The focused generated-package test covers nested maps and lists, enum map keys, and struct map values.
- Direct API argument/result container framing was not changed because Task 5 owns that boundary.
