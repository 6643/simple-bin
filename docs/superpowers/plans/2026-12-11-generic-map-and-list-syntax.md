# Generic map and list syntax Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add recursive `list<T>` and `map<K,V>` schema types with matching deterministic Go and TypeScript serializers.

**Architecture:** Represent named, list, and map types as recursive nodes in the AST, IR, and generator model. Keep optimized wire bytes for existing scalar/enum/struct lists, then add generated map and nested-container codecs that use canonical encoded map keys. Generate Go native maps and TypeScript `Map` values.

**Tech Stack:** Go 1.26, generated Go source, generated TypeScript source, Node built-in test runner, `tsc --strict`.

**Spec:** `docs/superpowers/specs/2026-12-11-generic-map-and-list-syntax-design.md`

## Global Constraints

- Map keys may be `bool`, signed or unsigned integers, `text`, or a declared enum.
- Map values may be any serializable base, enum, struct, list, or map type. `nil` is never a value type.
- `list<T>` replaces `[T]`. The parser rejects the old bracket form after active schemas and documentation migrate.
- Go uses native `map[K]V`. TypeScript uses `Map<K,V>`.
- The map count is limited to 255.
- Map output is ordered by canonical encoded key bytes. Decoding rejects duplicate keys and accepts entries in any order.
- Existing non-nullable scalar, enum, and struct list wire bytes remain unchanged. `list<text>` and `list<bin>` elements use the fixed `u16(len) + payload` format.
- Struct-reference cycle detection traverses through list and map nodes.
- No new runtime dependency is introduced.

## Review Focus

- A malformed nested generic or old `[T]` schema can be accidentally accepted. Pin delimiter, arity, and legacy-form rejection in Task 1.
- A container can hide a recursive struct reference. Pin cycle detection through list and map in Task 2.
- Empty, 255-entry, and 256-entry map bodies hit distinct count states and limits. Pin these boundaries in Task 3.
- Enum default normalization can make distinct Go/TS keys wire-equivalent. Pin encoder collision and decoder duplicate rejection in Task 4 through Task 6.
- Go map iteration order and TypeScript insertion order differ. Pin identical output bytes for different insertion orders in Task 4 through Task 6.

---

### Task 1: Recursive generic syntax

**Files:**
- Modify: `internal/lexer_tokens.go`
- Modify: `internal/lexer_scanner.go`
- Modify: `internal/ast_types.go`
- Modify: `internal/parser_type.go`
- Test: `internal/lexer_scanner_test.go`
- Test: `internal/parser_schema_test.go`

**Interfaces:**
- Produce `TypeRefKind` with `TypeRefNamed`, `TypeRefList`, and `TypeRefMap`.
- Produce recursive `TypeRef` fields `Kind TypeRefKind`, `Name string`, `Element *TypeRef`, `Key *TypeRef`, and `Value *TypeRef`.
- `parseType(allowNil bool) (TypeRef, error)` parses `NamedType`, `list<Type>`, or `map<KeyType, Type>` recursively.

- [x] **Step 1: Add failing parser and lexer tests**

Add `TestParseRecursiveGenericTypes` for `list<text>`, `map<text,u32>`, `list<map<text,u32>>`, and generic delimiters separated by whitespace/newlines. Add `TestParseOldListSyntaxRejected` for a field declared as `[text]`. Add token tests for `<` and `>`.

- [x] **Step 2: Run the focused tests and confirm failure**

Run: `go test ./internal -run 'Test(ParseRecursiveGenericTypes|ParseOldListSyntaxRejected|LexerGenericDelimiters)$'`

Expected: tests fail because angle brackets are not tokens and `parseType` accepts only a single identifier or `[T]`.

- [x] **Step 3: Implement recursive parsing**

Add angle-bracket tokens and recursive parser branches. Accept whitespace and newlines around generic delimiters and commas. Reject malformed arity, missing delimiters, and the legacy bracket form.

- [x] **Step 4: Run the focused parser tests**

Run: `go test ./internal -run 'Test(ParseRecursiveGenericTypes|ParseOldListSyntaxRejected|LexerGenericDelimiters)$'`

Expected: all focused tests pass.

### Task 2: Recursive semantic types and type mappings

**Files:**
- Modify: `internal/ir_types.go`
- Modify: `internal/semantic_type.go`
- Modify: `internal/semantic_struct.go`
- Modify: `internal/semantic_api.go`
- Modify: `internal/semantic_cycles.go`
- Modify: `internal/tpl_model.go`
- Modify: `internal/tpl_go_rules.go`
- Modify: `internal/tpl_go_type_expr.go`
- Modify: `internal/tpl_go_rpc_expr.go`
- Modify: `internal/tpl_go_direct_expr.go`
- Modify: `internal/tpl_go_list_expr.go`
- Modify: `internal/tpl_go_render_struct_get.go`
- Modify: `internal/tpl_go_render_struct_meta.go`
- Modify: `internal/tpl_go_render_struct_set.go`
- Modify: `internal/tpl_go_render_struct_size.go`
- Modify: `internal/tpl_ts_generator.go`
- Modify: `internal/tpl_ts_type_expr.go`
- Modify: `internal/tpl_ts_rpc_expr.go`
- Modify: `internal/tpl_ts_direct_expr.go`
- Modify: `internal/tpl_ts_struct_expr.go`
- Modify: `internal/tpl_doc_expr.go`
- Modify: `internal/tpl_doc_sections.go`
- Test: `internal/semantic_resolver_test.go`
- Modify: `internal/semantic_codegen_names_test.go`
- Modify: `internal/tpl_go_render_test.go`
- Modify: `internal/tpl_ts_render_test.go`
- Create: `internal/semantic_cycles_test.go`

**Interfaces:**
- Extend `IRTypeKind` with `IRKindList` and `IRKindMap`. `IRType` stores `Kind`, `Name`, `Element`, `Key`, and `Value`, with recursive child pointers.
- Extend `TplTypeKind` with `TplKindList` and `TplKindMap`. `TplType` mirrors the recursive IR node.
- `resolveType` resolves named children recursively and rejects map keys outside the approved key set and `nil` outside an API result.
- `getGoType` renders list nodes as `[]T` and map nodes as `map[K]V`.
- `getTsType` renders list nodes as `T[]` and map nodes as `Map<K,V>`.
- All existing list render paths switch from `IsList` to recursive child nodes while preserving current output and wire bytes.

- [x] **Step 1: Add failing resolver and cycle tests**

Add `TestResolveRecursiveContainerTypes`, `TestResolveRejectsUnsupportedMapKeys`, `TestResolveRejectsNilInContainer`, and `TestResolveRejectsCyclesThroughContainers`. Assert that integer, text, and enum keys resolve, while floating-point, `bin`, struct, list, and map keys fail. Assert that type rendering produces Go `map[string]uint32` and TS `Map<string, number>`.

- [x] **Step 2: Run the focused tests and confirm failure**

Run: `go test ./internal -run 'TestResolve(RecursiveContainerTypes|RejectsUnsupportedMapKeys|RejectsNilInContainer|RejectsCyclesThroughContainers)$'`

Expected: tests fail because semantic and generator types are flat and cycle detection inspects only direct struct fields.

- [x] **Step 3: Implement recursive semantic conversion and type rendering**

Resolve all nested nodes, propagate type errors with the nested type path, validate map key kinds, update struct-cycle traversal through all container children, and render recursive Go/TS/documentation types. Migrate existing list-specific generator branches to the child node while preserving their current behavior.

- [x] **Step 4: Run semantic and generator package tests**

Run: `go test ./internal`

Expected: existing tests pass with updated type literals and all new recursive type tests pass.

### Task 3: Go map body runtime

**Files:**
- Modify: `internal/tpl_go_runtime_render.go`
- Create: `internal/tpl_go_runtime_map.go.txt`
- Create: `internal/tpl_go_runtime_render_test.go`

**Interfaces:**
- Add `SizeMapBody[K comparable,V any](values map[K]V, encodeKey func(K)([]byte,error), sizeValue func(V)(int,error)) (int,error)` to return body size including the count for non-empty maps. Empty maps return size zero and have no body.
- Add `SetMapBody[K comparable,V any](buf *bytes.Buffer, values map[K]V, encodeKey func(K)([]byte,error), setValue func(*bytes.Buffer,V) error) error` to write sorted entries.
- Add `GetMapBody[K comparable,V any](buf *bytes.Buffer, count int, getKey func(*bytes.Buffer)(K,error), getValue func(*bytes.Buffer)(V,error)) (map[K]V,error)` to read entries and reject duplicate keys.
- Add `SizeValueList[T any](values []T, sizeItem func(T)(int,error)) (int,error)`, `SetValueList[T any](buf *bytes.Buffer, values []T, setItem func(*bytes.Buffer,T) error) error`, and `GetValueList[T any](buf *bytes.Buffer, count int, getItem func(*bytes.Buffer)(T,error)) ([]T,error)` for lists whose elements are recursive container values.

- [x] **Step 1: Add failing Go generation and runtime tests**

Add runtime behavior tests for sorted map output, encoded-key collisions, duplicate decoded keys, unsorted input, 0/255/256 counts, nested value lists, and truncated input. Exercise actual helper functions compiled into a generated Go package.

- [x] **Step 2: Run focused tests and confirm failure**

Run: `go test ./internal -run 'Test(GoRuntimeRendersMapBodyHelpers|GoRuntimeMapBodyBehavior)$'`

Expected: focused runtime tests fail because map-body behavior and recursive-value list helpers are not implemented or verified.

- [x] **Step 3: Implement Go map helpers and generated codecs**

Complete runtime helpers for map bodies and list-of-recursive-value bodies. Empty maps write no body. Non-empty map bodies begin with a u8 count. Sort entries by canonical encoded key bytes, reject duplicate decoded keys, accept any incoming order, and enforce `u8` count limits.

- [x] **Step 4: Run Go map generation and runtime tests**

Run: `go test ./internal -run 'Test(GoRuntimeRendersMapBodyHelpers|GoRuntimeMapBodyBehavior)$'`

Expected: generated runtime helpers compile and runtime behavior tests pass.

### Task 4: Go map struct-field codecs

**Files:**
- Modify: `internal/tpl_go_runtime_struct.go.txt`
- Modify: `internal/tpl_go_render_struct_size.go`
- Modify: `internal/tpl_go_render_struct_get.go`
- Modify: `internal/tpl_go_render_struct_set.go`
- Modify: `internal/tpl_go_render_struct_meta.go`
- Modify: `internal/tpl_go_direct_expr.go`
- Modify: `internal/tpl_go_list_expr.go`
- Test: `internal/tpl_go_render_test.go`

**Interfaces:**
- Struct-field map handling consumes the existing 2-bit variable-field state and calls `SizeMapBody`, `SetMapBody`, and `GetMapBody`.
- Generated map field callbacks recurse through maps and lists. Existing scalar/enum/struct list body helpers retain their current wire behavior.
- Go metadata validates map count/key/value encodings and compares map values using type-aware equality callbacks.

- [x] **Step 1: Add failing Go map field generation tests**

Add `TestGoGeneratorWritesRecursiveMapFieldCodec` for `map<text,u32>`, enum keys, struct values, and a nested map/list field value. Assert Go map types and generated codec paths, then compile and run struct round trips from the generated package.

- [x] **Step 2: Run focused tests and confirm failure**

Run: `go test ./internal -run '^TestGoGeneratorWritesRecursiveMapFieldCodec$'`

Expected: the test fails because map fields are not wired to generated codecs and metadata.

- [x] **Step 3: Implement map field metadata, struct-field codecs, and recursive field-value callbacks**

Use recursive `TplType` child nodes to generate field size, read, write, validation, zero-value, and equality callbacks for maps and nested field values. Preserve nil struct values as zero structs. Reuse the generic runtime body helpers from Task 3 and existing simple-list helpers. Leave direct API container framing to Task 5.

- [x] **Step 4: Run focused generated-package field round-trip tests**

Run: `go test ./internal -run '^TestGoGeneratorWritesRecursiveMapFieldCodec$'`

Expected: the generated package compiles and map field round trips pass with deterministic bytes and malformed-input rejection.

### Task 5: Go RPC maps and recursive typed values

**Files:**
- Modify: `internal/tpl_go_direct_expr.go`
- Modify: `internal/tpl_go_list_expr.go`
- Modify: `internal/tpl_go_render_rpc.go`
- Test: `internal/tpl_go_render_test.go`

**Interfaces:**
- Direct API map arguments/results consume and emit the existing one-byte container count state and map body helpers from Tasks 3 and 4.
- Direct typed-value size/read/write callbacks recurse through lists and maps, including containers nested as map values or list elements.
- Existing scalar/enum/struct list value encodings retain their current bytes.

- [x] **Step 1: Add failing RPC and recursive-container generation tests**

Extend `TestGoGeneratorWritesRecursiveMapFieldCodec` with map API arguments/results, `list<map<text,u32>>`, and `map<text,list<u32>>`. Compile the generated package and test round trips, insertion-order determinism, enum-key collisions, duplicate input keys, and count boundaries.

- [x] **Step 2: Run focused tests and confirm failure**

Run: `go test ./internal -run '^TestGoGeneratorWritesRecursiveMapFieldCodec$'`

Expected: the new RPC and nested container cases fail because direct typed-value codecs are missing.

- [x] **Step 3: Implement recursive direct RPC typed-value codecs**

Generate size/read/write callbacks recursively from `TplType`. Reuse the map-field codecs and Task 3 runtime helpers. Keep direct container state framing consistent between Go entry points.

- [x] **Step 4: Run focused generated-package round-trip tests**

Run: `go test ./internal -run '^TestGoGeneratorWritesRecursiveMapFieldCodec$'`

Expected: Go RPC map and recursive list/map round trips pass and map output is byte-identical across insertion orders.

### Task 6: TypeScript map and nested-container codecs

**Files:**
- Modify: `internal/tpl_ts_runtime_render.go`
- Modify: `internal/tpl_ts_emit.go`
- Create: `internal/tpl_ts_runtime_map.ts.txt`
- Modify: `internal/tpl_ts_struct_expr.go`
- Modify: `internal/tpl_ts_direct_expr.go`
- Modify: `internal/tpl_ts_type_expr.go`
- Modify: `internal/tpl_ts_rpc_expr.go`
- Modify: `internal/tpl_ts_runtime_struct.ts.txt`
- Modify: `internal/tpl_ts_imports.go`
- Test: `internal/tpl_ts_render_test.go`
- Test: `internal/ts_typecheck_test.go`

**Interfaces:**
- Add `sizeMapBody<K,V>(values: Map<K,V>, encodeKey: (key: K) => [Uint8Array, Err], sizeValue: (value: V) => [number, Err]): [number, Err]` to return body size including count and encoded keys.
- Add `setMapBody<K,V>(buf: Buffer, values: Map<K,V>, encodeKey: (key: K) => [Uint8Array, Err], setValue: (buf: Buffer, value: V) => Err): Err` to write sorted entries.
- Add `getMapBody<K,V>(buf: Buffer, count: number, getKey: (buf: Buffer) => [K, Err], getValue: (buf: Buffer) => [V, Err]): [Map<K,V>, Err]` to read entries and reject duplicate keys.
- TS map helpers sort by canonical encoded key bytes, reject duplicate decoded keys, and accept incoming entries in any order.
- Struct-field map handling consumes the existing 2-bit field state. Direct RPC map handling consumes and emits the one-byte direct container state.

- [x] **Step 1: Add failing TypeScript generation tests**

Add `TestTsGeneratorWritesRecursiveMapCodec` asserting `Map<string, number>`, nested `Map`/array types, map defaults, runtime imports, and generated map codec calls.

- [x] **Step 2: Run focused tests and confirm failure**

Run: `go test ./internal -run 'TestTsGeneratorWritesRecursiveMapCodec$'`

Expected: tests fail because recursive TS map types and codecs are absent.

- [x] **Step 3: Implement TypeScript map runtime and generated codecs**

Add map body helpers over `Map<K,V>`. Match Go key normalization, byte sorting, duplicate checks, count limits, and recursive typed-value encoding. Generate empty `Map` defaults and preserve zero-struct semantics for nullable struct values.

- [x] **Step 4: Run TypeScript generation tests**

Run: `go test ./internal -run 'Test(TsGeneratorWritesRecursiveMapCodec|ValidateTsPackage)'`

Expected: generator tests pass and generated TS exports/import targets remain valid.

### Task 7: Protocol docs, fixtures, and cross-language verification

**Files:**
- Modify: `fixtures/schema.sb`
- Modify: `demo/all_rules.sb`
- Modify: `demo/README.md`
- Modify: `README.md`
- Modify: `PROTOCOL.md`
- Modify: `CHANGELOG.md`
- Modify: `grammar.peg`
- Modify: `internal/grammar_doc_contract_test.go`
- Regenerate: `fixtures/go/sb/`
- Regenerate: `fixtures/ts/sb/`
- Modify: `fixtures/go/sb/runtime_test.go`
- Modify: `fixtures/ts/sb/runtime.test.ts`
- Test: `fixtures/go/sb/cross_consistency_test.go`
- Test: `fixtures/ts/sb/cross_consistency.test.ts`
- Test: `internal/fixture_sync_test.go`

**Interfaces:**
- The fixtures exercise `map<text,u32>`, an enum-key map, a nested list/map value, and map use in RPC input/output.
- Both generated clients encode the same canonical wire bytes for logically equivalent Go maps and TypeScript Maps.

- [x] **Step 1: Add failing fixture and cross-language cases**

Add map fields and API cases to the fixture schema. Test equal bytes for maps inserted in different orders, nested values, empty maps, duplicate wire keys, normalized enum-key collisions, and the 255/256 entry boundary. Add a regression assertion that existing scalar/enum/struct list fields retain their previous wire bytes.

- [x] **Step 2: Regenerate fixtures and confirm synchronization failure**

Run: `go test ./internal -run '^TestFixturesAreUpToDate$'`

Expected: the fixture synchronization test fails until generated Go and TypeScript artifacts are refreshed.

- [x] **Step 3: Update schema and protocol documentation**

Replace active schema list declarations with `list<T>`. Document recursive type syntax, map key restrictions, key ordering, duplicate handling, count bounds, default behavior, and the map wire layout. Add a dated changelog entry.

- [x] **Step 4: Regenerate committed Go and TypeScript fixtures**

Run: `go run . -go ./fixtures/go -ts ./fixtures/ts -tag bson,json ./fixtures/schema.sb`

Expected: generated fixtures include maps and nested containers and contain no stale generated files.

- [x] **Step 5: Run full repository verification**

Run: `go test ./...`

Run: `node --test fixtures/ts/sb`

Run: `tsc --noEmit --strict --allowImportingTsExtensions --target es2022 --module esnext --moduleResolution bundler --types node fixtures/ts/sb/*.ts`

Expected: all Go tests, TypeScript runtime tests, strict TS checks, fixture synchronization, malformed-input checks, and cross-language wire comparisons pass.

### Task 8: Nullable struct-field wire encoding

**Files:**
- Modify: `internal/tpl_go_render_struct_size.go`
- Modify: `internal/tpl_go_render_struct_get.go`
- Modify: `internal/tpl_go_render_struct_set.go`
- Modify: `internal/tpl_go_render_struct.go`
- Modify: `internal/tpl_go_list_expr.go`
- Modify: `internal/tpl_ts_runtime_struct.ts.txt`
- Modify: `internal/tpl_ts_render_struct.go`
- Test: `internal/tpl_go_render_test.go`
- Test: `internal/tpl_ts_render_test.go`

**Interfaces:**
- Nullable scalar, enum, and struct fields use a structure-level bitmap. Bitmap bits follow schema field order, most-significant bit first, with zero padding.
- Structs without nullable fields emit no nullable bitmap bytes.
- `text`, `bin`, `list`, and `map` null values normalize to their empty values and do not consume bitmap bits.
- Size, encode, decode, metadata validation, and equality use the same nullable semantics on Go and TypeScript.

- [x] Add generated-schema round-trip tests distinguishing null from explicit default for scalar, enum, and struct fields on both backends.
- [x] Make generated Go nullable struct-field code compile and include nullable bitmap bytes in size calculations.
- [x] Complete TypeScript nullable bitmap read/write, padding validation, and field normalization.
- [x] Run focused generated Go and TypeScript tests.

### Task 9: Nullable list elements

**Files:**
- Modify: `internal/tpl_go_list_expr.go`
- Modify: `internal/tpl_go_direct_expr.go`
- Modify: `internal/tpl_go_render_struct_size.go`
- Modify: `internal/tpl_go_render_struct_get.go`
- Modify: `internal/tpl_go_render_struct_set.go`
- Modify: `internal/tpl_go_runtime_list.go.txt`
- Modify: `internal/tpl_ts_struct_expr.go`
- Modify: `internal/tpl_ts_direct_expr.go`
- Modify: `internal/tpl_ts_runtime_list.ts.txt`
- Modify: `internal/tpl_ts_runtime_struct.ts.txt`
- Test: `internal/tpl_go_render_test.go`
- Test: `internal/tpl_ts_render_test.go`

**Interfaces:**
- `list<T | nil>` distinguishes nil from the default for scalar, enum, and struct values using an MSB-first null bitmap after the count and before its item payloads. A bit value of 1 means null.
- Nullable `text`, `bin`, `list`, and `map` list elements use the canonical empty encoding, without per-item null bits.
- Decoders reject nonzero bitmap padding and normalize nullable empty values consistently.

- [x] Add Go and TypeScript generated list round-trip tests for null versus explicit default, all-null values, malformed bitmap padding, and nullable empty-like elements.
- [x] Implement matching Go and TypeScript nullable list codecs while preserving existing non-nullable list bytes.
- [x] Run generated Go tests and strict TypeScript checks.

### Task 10: Nullable map values

**Files:**
- Modify: `internal/tpl_go_map_expr.go`
- Modify: `internal/tpl_go_render_struct_size.go`
- Modify: `internal/tpl_go_render_struct_get.go`
- Modify: `internal/tpl_go_render_struct_set.go`
- Modify: `internal/tpl_go_runtime_map.go.txt`
- Modify: `internal/tpl_ts_map_expr.go`
- Modify: `internal/tpl_ts_direct_expr.go`
- Modify: `internal/tpl_ts_runtime_struct.ts.txt`
- Modify: `internal/tpl_ts_runtime_map.ts.txt`
- Test: `internal/tpl_go_render_test.go`
- Test: `internal/tpl_ts_render_test.go`

**Interfaces:**
- `map<K, V | nil>` distinguishes null from default for scalar, enum, and struct values with an MSB-first bitmap after count and before entries. Bit positions follow canonical encoded-key order. A bit value of 1 means null.
- Nullable `text`, `bin`, `list`, and `map` values normalize to the canonical empty encoding without map value bitmap bits.
- Decoders reject nonzero bitmap padding and normalize nullable empty values consistently.

- [x] Add Go and TypeScript map round-trip tests for null versus explicit default, all-null maps, malformed padding, empty-like normalization, and canonical-order bitmap positions.
- [x] Assert metadata equality distinguishes null from explicit default and treats separately allocated equal non-null values as equal.
- [x] Implement matching Go and TypeScript nullable map-value codecs.
- [x] Cover nullable map struct-field and direct RPC paths in Go and TypeScript, including exact matching wire bytes.
- [x] Verify canonical map ordering and cross-language byte parity with nullable values.

### Task 11: Nullable direct API values

**Files:**
- Modify: `internal/tpl_go_direct_expr.go`
- Modify: `internal/tpl_go_rpc_expr.go`
- Modify: `internal/tpl_go_render_rpc.go`
- Modify: `internal/tpl_go_render_api.go`
- Modify: `internal/tpl_ts_direct_expr.go`
- Modify: `internal/tpl_ts_render_rpc.go`
- Test: `internal/tpl_go_render_test.go`
- Test: `internal/tpl_ts_render_test.go`

**Interfaces:**
- Nullable scalar, enum, and struct values passed directly through API arguments/results use a one-byte presence bitmap before the typed value. The most-significant bit is the null bit and unused bits must be zero.
- Nullable `text`, `bin`, `list`, and `map` direct values normalize null to their existing empty representation without a presence bitmap.
- Direct values nested under list/map collection bitmaps do not add a second presence prefix.

- [x] Add Go and TypeScript API argument/result tests for null, explicit default, empty normalization, invalid padding, and round trips. Compile the generated API stubs through the normal schema generation entry point.
- [x] Implement matching direct API nullable encode/decode behavior.
- [x] Run focused generated RPC tests and strict TypeScript checks.

### Task 12: Nullable protocol contract and full verification

**Files:**
- Modify: `PROTOCOL.md`
- Modify: `README.md`
- Modify: `CHANGELOG.md`
- Modify: `fixtures/schema.sb`
- Regenerate: `fixtures/go/sb/`
- Regenerate: `fixtures/ts/sb/`
- Modify: `fixtures/go/sb/runtime_test.go`
- Test: `fixtures/go/sb/cross_consistency_test.go`
- Modify: `fixtures/ts/sb/runtime.test.ts`
- Modify: `fixtures/ts/sb/cross_consistency.ts`
- Test: `fixtures/ts/sb/cross_consistency.test.ts`
- Modify: `internal/tpl_ts_runtime_map_test.go`

**Interfaces:**
- Document fixed `u16` text/bin lengths, the 65,535-byte binary limit, nullable field/value bitmaps, empty-value normalization, bitmap ordering, and padding validation.
- Generated fixtures and Go/TypeScript tests use identical nullable and empty-value wire semantics, including direct nullable API values.
- Runtime map template tests emit all dependent runtime modules, including the bitmap helper module.
- Add a generated nullable fixture covering scalar/enum/struct fields, nullable scalar list elements, nullable scalar map values, nullable empty-like map values, and direct nullable scalar/map APIs.

- [x] Update protocol documentation and fixtures for nullable schema examples.
- [x] Add Go/TypeScript cross-consistency vectors for nullable struct/list/map bodies and direct nullable API null/default values.
- [x] Regenerate Go and TypeScript fixtures and synchronize cross-language wire vectors.
- [x] Run Go tests, TypeScript runtime tests, strict TypeScript checks, and fixture synchronization.
