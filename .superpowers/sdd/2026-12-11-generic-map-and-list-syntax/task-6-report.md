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

## Fix round 1

Corrected the runtime success check in `setMapBody`. `buf.write` is normalized by `errU`, so success is `undefined`, and map value callbacks now run after each key write. Added explicit binary value callbacks using `binState`, `setBin`, and `getBin`. Added executable Node tests over the actual rendered runtime modules and generated package. They cover sorted map output, scalar/text/bin round trips, nested list/map values, duplicate decoded keys, encoded-key collisions, truncated input, struct-field map encoding, nullable struct map values, and direct RPC map encoding.

The first executable runtime run was red:

```text
go test ./internal -run '^TestTsRuntimeMapBodyBehavior$'
```

The generated package test also confirmed the bin callback defect before adding explicit bin branches. With those branches temporarily absent, this command failed strict TypeScript parsing at generated `rt.` calls:

```text
go test ./internal -run '^TestTsGeneratedMapCodecsRunInNode$' -count=1
```

Relevant output:

```text
strict generated TypeScript check failed: exit status 1
rpc.ts(154,400): error TS1003: Identifier expected.
rpc.ts(165,270): error TS1003: Identifier expected.
struct_inventory.ts(32,425): error TS1003: Identifier expected.
struct_inventory.ts(32,507): error TS1003: Identifier expected.
struct_inventory.ts(32,696): error TS1003: Identifier expected.
FAIL sb/internal
```

Restoring the bin branches made the generated package strict check and Node round trips pass again.

Output included the following failures from Node `v26.15.0`:

```text
✖ map body writes values and sorts canonical encoded keys
✖ map body round trips text and binary values
✖ map body round trips recursive list and map values
✖ map body rejects duplicate decoded keys and encoded-key collisions
✔ map body reports truncated input
ℹ tests 5
ℹ pass 1
ℹ fail 4
FAIL sb/internal
```

After the fixes, executable generated runtime and package tests passed:

```text
go test ./internal -run 'TestTs(RuntimeMapBodyBehavior|GeneratedMapCodecsRunInNode)$' -count=1 -v
```

Output:

```text
=== RUN   TestTsRuntimeMapBodyBehavior
--- PASS: TestTsRuntimeMapBodyBehavior
=== RUN   TestTsGeneratedMapCodecsRunInNode
    strict TypeScript output: no diagnostics, exit status 0
    Node TypeScript output:
        ✔ generated struct map fields round trip scalar, text, bin, and recursive values
        ✔ generated direct RPC map codecs round trip binary and recursive list values
        ℹ tests 2
        ℹ pass 2
        ℹ fail 0
--- PASS: TestTsGeneratedMapCodecsRunInNode
PASS
ok sb/internal
```

The strict typecheck ran inside `TestTsGeneratedMapCodecsRunInNode` with the generated package at `/tmp/TestTsGeneratedMapCodecsRunInNode3031867082/001/ts/sb` and this exact command:

```text
/home/_/.local/share/vite-plus/bin/tsc --noEmit --strict --allowImportingTsExtensions --target ES2022 --module NodeNext --moduleResolution NodeNext /tmp/TestTsGeneratedMapCodecsRunInNode3031867082/001/ts/sb/_.ts /tmp/TestTsGeneratedMapCodecsRunInNode3031867082/001/ts/sb/enum.ts /tmp/TestTsGeneratedMapCodecsRunInNode3031867082/001/ts/sb/rpc.ts /tmp/TestTsGeneratedMapCodecsRunInNode3031867082/001/ts/sb/runtime_base.ts /tmp/TestTsGeneratedMapCodecsRunInNode3031867082/001/ts/sb/runtime_bin.ts /tmp/TestTsGeneratedMapCodecsRunInNode3031867082/001/ts/sb/runtime_core.ts /tmp/TestTsGeneratedMapCodecsRunInNode3031867082/001/ts/sb/runtime_enum.ts /tmp/TestTsGeneratedMapCodecsRunInNode3031867082/001/ts/sb/runtime_header.ts /tmp/TestTsGeneratedMapCodecsRunInNode3031867082/001/ts/sb/runtime_list.ts /tmp/TestTsGeneratedMapCodecsRunInNode3031867082/001/ts/sb/runtime_map.ts /tmp/TestTsGeneratedMapCodecsRunInNode3031867082/001/ts/sb/runtime_meta.ts /tmp/TestTsGeneratedMapCodecsRunInNode3031867082/001/ts/sb/runtime_struct.ts /tmp/TestTsGeneratedMapCodecsRunInNode3031867082/001/ts/sb/runtime_text.ts /tmp/TestTsGeneratedMapCodecsRunInNode3031867082/001/ts/sb/struct_inventory.ts /tmp/TestTsGeneratedMapCodecsRunInNode3031867082/001/ts/sb/struct_item.ts /tmp/TestTsGeneratedMapCodecsRunInNode3031867082/001/ts/sb/type.ts
```

Output: no diagnostics, exit status 0.

The required focused generator commands were rerun after the fix:

```text
go test ./internal -run 'TestTsGeneratorWritesRecursiveMapCodec$' -count=1
ok sb/internal 0.005s

go test ./internal -run 'Test(TsGeneratorWritesRecursiveMapCodec|ValidateTsPackage)' -count=1
ok sb/internal 0.006s
```

Final fix-round commands after the implementation commit produced:

```text
go test ./internal -run 'TestTsGeneratorWritesRecursiveMapCodec$' -count=1
ok sb/internal 0.009s

go test ./internal -run 'Test(TsGeneratorWritesRecursiveMapCodec|ValidateTsPackage)' -count=1
ok sb/internal 0.006s

go test ./internal -run 'TestTs(RuntimeMapBodyBehavior|GeneratedMapCodecsRunInNode)$' -count=1 -v
PASS
ok sb/internal 0.524s
```

The Node command was `/home/_/.local/share/vite-plus/js_runtime/node/26.15.0/bin/node --experimental-strip-types --test /tmp/TestTsGeneratedMapCodecsRunInNode3031867082/001/ts/sb/generated_map.test.ts`. It reported 2 tests, 2 passed, and 0 failed. The strict TypeScript command above emitted no diagnostics and exited 0. `git diff --check` passed. The full `internal` suite was not rerun for this targeted fix round.
