# Task 7 report

Date: 2026-12-12

## Result

Task 7 fixtures, protocol documentation, active schema migration, and cross-language verification are complete. Generated Go and TypeScript fixtures now exercise recursive maps, enum keys, and map RPC input/output. The TypeScript struct renderer now allocates two header bits for map fields, matching the generated map codec.

Historical changelog entries were preserved. The untracked approved plan and spec files were left untouched.

## Test coverage

- Go and TypeScript runtime cases cover canonical output across insertion orders, nested map/list values, empty maps, duplicate wire keys, enum normalization collisions, and 255/256-entry boundaries.
- Go↔TypeScript wire comparison covers empty and populated `MapFixture` values and `map.echo` request/response payloads. Malformed duplicate-key wire input is rejected by both clients.
- Existing enum/text, scalar `list<u32>`, and struct `list<SimInfo>` byte vectors are asserted. The expected vectors were independently emitted from base commit `dc386f0af701cc17d93980a37a9b45489ef65359`.
- PEG documentation and grammar contract checks cover recursive `list<T>` and `map<K,V>` syntax. A semantic struct-cycle test now uses `list<Node>` so it exercises cycle validation rather than the deprecated parser syntax.

## TDD evidence

The fixture synchronization check first failed after schema edits, before regeneration:

```text
go test ./internal -run '^TestFixturesAreUpToDate$'
--- FAIL: TestFixturesAreUpToDate
    fixture_sync_test.go:38: DOC.md 与生成器输出不一致, 需要重新生成
FAIL
FAIL	sb/internal	0.393s
FAIL
```

For the TypeScript map header-width defect, the focused render assertion was run while the generator fix was temporarily reverted. It failed as expected:

```text
go test ./internal -run '^TestTsGeneratorWritesRecursiveMapCodec$' -count=1
--- FAIL: TestTsGeneratorWritesRecursiveMapCodec
    tpl_ts_render_test.go:236: missing text "const inventoryHeaderWidths = [2, 2, 2] as const;"
FAIL
FAIL	sb/internal	0.005s
FAIL
```

The source fix makes `tagWidth` return two bits for map types. The focused render test and fixture sync test pass after regeneration.

## Verification

Fixture regeneration:

```text
go run . -go ./fixtures/go -ts ./fixtures/ts -tag bson,json ./fixtures/schema.sb
代码生成成功。
```

Repository Go tests:

```text
go test ./...
?   sb  [no test files]
ok  sb/fixtures/go/sb  1.689s
ok  sb/internal  2.022s
```

TypeScript runtime tests:

```text
node --test fixtures/ts/sb
ℹ tests 90
ℹ suites 10
ℹ pass 90
ℹ fail 0
ℹ cancelled 0
ℹ skipped 0
ℹ todo 0
```

Strict TypeScript check:

```text
tsc --noEmit --strict --allowImportingTsExtensions --target es2022 --module esnext --moduleResolution bundler --types node fixtures/ts/sb/*.ts
```

The command exited 0 with no diagnostics. This workspace has no local `@types/node`; the first invocation reported `TS2688: Cannot find type definition file for 'node'`. For verification, a temporary `node_modules/@types/node` symlink pointed to the existing cached package at `/home/_/.npm/_npx/67b382f6e0c93bd0/node_modules/@types/node`. The symlink and temporary directories were removed after the successful run. No dependency or package files were added.

Demo schema generation also passed:

```text
go run . -go /tmp/simple-bin-task7-demo/go -ts /tmp/simple-bin-task7-demo/ts -tag bson,json ./demo/all_rules.sb
代码生成成功。
```

`git diff --check` passed.

## Commit

Original Task 7 deliverables were committed as `9ca4d5f9b7e26fb87f5587b04442be962a02310b` (`docs: add generic map and list fixtures`). Follow-up fix commits are listed in the fix section below.


## Follow-up fix round 1

Review found TypeScript map equality compared decoded values with JavaScript reference identity. `mapField` now takes an equality callback generated from the map value type. It uses runtime scalar equality, normalized enum equality, byte-wise binary equality, generated struct equality, and recursive list/map equality while retaining native `Map` key identity. The runtime test now asserts `eqMapFixture(original, decoded)` for a nested list/map, separately decoded struct, binary payload, and enum values, then changes a nested value and asserts false.

The same fixture addition exposed that Go `map<text, bin>` value decoding was missing. `mapGetBody` now reads the bin state and delegates to `GetBinInto`. `TestGoGeneratorWritesRecursiveMapFieldCodec` includes a generated `map<text, bin>` field and checks that generated package compilation and roundtrip succeed.

TDD evidence for recursive equality used the focused runtime case before the callback implementation:

```text
node --test --test-name-pattern='map output is canonical' fixtures/ts/sb/runtime.test.ts
✖ map output is canonical across insertion orders and nested values roundtrip
  AssertionError [ERR_ASSERTION]: Expected values to be strictly equal
  false !== true
      at TestContext.<anonymous> (fixtures/ts/sb/runtime.test.ts:227:16)
ℹ tests 1
ℹ pass 0
ℹ fail 1
```

The same command passed after the generated callback fix.

TDD evidence for Go binary value decoding: with the generated test field present and the decoder fix temporarily reverted, this command failed as expected:

```text
go test ./internal -run '^TestGoGeneratorWritesRecursiveMapFieldCodec$' -count=1
--- FAIL: TestGoGeneratorWritesRecursiveMapFieldCodec
    tpl_go_render_test.go:82: generate Go: 生成源码类型检查失败
          schema.gen.go:920:60: not enough return values
        have (*bytes.Buffer)
        want ([]byte, error)
FAIL
FAIL	sb/internal	0.352s
FAIL
```

After restoring the decoder branch, the focused test passed.

Final follow-up verification passed:

```text
go test ./...
?   sb  [no test files]
ok  sb/fixtures/go/sb  1.726s
ok  sb/internal  (cached)
```

```text
node --test fixtures/ts/sb
ℹ tests 90
ℹ suites 10
ℹ pass 90
ℹ fail 0
ℹ cancelled 0
ℹ skipped 0
ℹ todo 0
```

The exact strict TypeScript check passed with no diagnostics:

```text
tsc --noEmit --strict --allowImportingTsExtensions --target es2022 --module esnext --moduleResolution bundler --types node fixtures/ts/sb/*.ts
```

It used the same temporary cached `@types/node` symlink approach documented above. `git diff --check` passed.
