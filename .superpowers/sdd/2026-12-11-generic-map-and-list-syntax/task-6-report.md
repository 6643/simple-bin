# Task 6 implementation report

Implemented TypeScript map and nested-container generation in `internal/tpl_ts_map_expr.go`, `internal/tpl_ts_direct_expr.go`, and the runtime templates. Generated struct fields now use `Map<K, V>` with empty `Map` defaults. Map body helpers sort canonical encoded key bytes, reject encoded-key collisions and duplicate decoded keys, enforce the u8 count limit, and accept unsorted input. Direct RPC map fields consume and emit the one-byte container state. Recursive list/map values use typed-value callbacks, and nullable struct values encode as zero structs.

Added `TestTsGeneratorWritesRecursiveMapCodec` and registered the runtime map module with generated packages.

## Verification

- Red step: `go test ./internal -run 'TestTsGeneratorWritesRecursiveMapCodec$'` failed because map defaults were absent.
- Green step: `go test ./internal -run 'Test(TsGeneratorWritesRecursiveMapCodec|ValidateTsPackage)'` passed.
- Strict generated package check passed with `tsc --noEmit --strict --allowImportingTsExtensions --target ES2022 --module NodeNext --moduleResolution NodeNext` on a generated package covering enum keys, struct map values, list map values, and RPC map arguments/results.
- `go test ./internal` still fails in three existing legacy syntax cases because `fixtures/schema.sb` and the recursion-through-list test use deprecated `[T]` syntax. Parser migration is outside Task 6.

Runtime map helpers do not yet have a dedicated TypeScript execution round-trip test. Static generated-package typechecking and source-level generation tests passed.

## Verification evidence

Red focused test command:

```text
go test ./internal -run 'TestTsGeneratorWritesRecursiveMapCodec$'
```

Output:

```text
--- FAIL: TestTsGeneratorWritesRecursiveMapCodec (0.00s)
    tpl_ts_render_test.go:237: missing text "new Map()"
FAIL
FAIL    sb/internal    0.005s
FAIL
```

Green generator command:

```text
go test ./internal -run 'TestTsGeneratorWritesRecursiveMapCodec$'
```

Output:

```text
ok      sb/internal    0.006s
```

Second command from the brief:

```text
go test ./internal -run 'Test(TsGeneratorWritesRecursiveMapCodec|ValidateTsPackage)'
```

Output:

```text
ok      sb/internal    0.006s
```

The generated strict-check package was written to `/tmp/sb-map-ts-check/sb` by the temporary `TestTemporaryGenerateMapPackage` test. That schema included enum keys, struct map values, list map values, and RPC map arguments/results. The test was removed after generation.

Strict TypeScript command:

```text
tsc --noEmit --strict --allowImportingTsExtensions --target ES2022 --module NodeNext --moduleResolution NodeNext $(rg --files /tmp/sb-map-ts-check/sb -g '*.ts' -g '!*.test.ts')
```

Output: no diagnostics, exit status 0.
