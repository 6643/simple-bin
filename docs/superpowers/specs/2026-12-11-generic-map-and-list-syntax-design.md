# Generic map and list syntax design

## Intent

Add recursive `list<T>` and `map<K,V>` types to `.sb` schemas. Replace the old `[T]` list syntax throughout active schemas and documentation. Generate matching Go and TypeScript types and codecs.

The requested example `map<text, u32>` must work as a struct field and as an API argument or result. Existing scalar, enum, and struct list field wire bytes remain unchanged. `list<text>` and `list<bin>` elements adopt the fixed `u16(len) + payload` format. The new map type extends the current fixed-schema protocol and requires both endpoints to use the same schema.

## Confirmed scope

- The selected approach is generic `map<K,V>` with recursive containers.
- `text` and `bin` use a fixed little-endian `u16` byte length followed by payload. Empty values encode a two-byte zero length. The maximum `bin` payload is 65,535 bytes.
- Map keys may be `bool`, signed or unsigned integers, `text`, or a declared enum.
- Map values may be any serializable base, enum, struct, list, or map type. `nil` is never a value type.
- `list<T>` replaces `[T]`. The parser rejects the old bracket form after active schemas and documentation migrate.
- Go uses native `map[K]V`. TypeScript uses `Map<K,V>`.
- Map output is ordered by canonical encoded key bytes. Decoding rejects duplicate keys.

## Approaches

1. Implement only `map<text,u32>`. This minimizes the first change but does not fulfill the generic type syntax.
2. Implement recursive `list<T>` and `map<K,V>`, with a semantic whitelist for map keys and canonical key ordering. This is the selected approach because it matches the requested generic notation and supports later combinations without another type-model redesign.

## Schema and semantic rules

The type grammar is recursive:

```text
Type := NamedType | list<Type> | map<MapKeyType, Type>
```

Whitespace, including newlines, is allowed around generic delimiters and commas. A map key type must resolve to `bool`, an integer type, `text`, or an enum. Floating-point, `bin`, struct, list, and map keys are rejected. `nil` is accepted only as an API result, as today.

Map values support all currently serializable types and recursive containers. Struct-reference cycle detection traverses through list and map nodes so a container cannot hide a recursive struct cycle.

Nullable types use `T | nil`. Nullability changes the wire representation only when nil must be distinguished from the type's default value. Nullable `text`, `bin`, `list`, and `map` values normalize nil to their empty value and use the existing empty wire representation. Nullable scalar, enum, and struct values require a presence bit because nil and an explicit default value are distinct.

The public map types are `map[K]V` in Go and `Map<K,V>` in TypeScript. A nil Go map and an empty map have the same wire representation. Generated TypeScript map fields default to an empty `Map`. Non-nullable struct values preserve the existing zero-struct semantics, with Go nil pointers and TypeScript null/undefined treated as a zero struct. A nullable struct value keeps a distinct null state through the applicable nullable bitmap.

## Wire format

Map fields use the existing 2-bit variable-field state used by lists:

```text
00 = empty map, no body
01 = non-empty map, body starts with u8 count
10 = invalid
11 = invalid
```

The count is limited to 255, matching lists. The body contains `count` key/value pairs. Each key is serialized using the direct typed-value encoding for its declared type, followed by the value's direct typed-value encoding. API values and nested list/map values carry the same one-byte container state used by the current direct RPC list encoding. Lists of existing scalar, enum, and struct element types retain their current optimized list encoding. Lists whose element is itself a list or map encode each element as a recursive typed value.

Before encoding, map keys are normalized and encoded to their canonical key bytes. Entries are emitted in ascending lexicographic byte order. Enum keys use the same normalization and assignability rules as other enum values. If distinct in-memory keys normalize to the same encoded key, encoding returns an error. Decoding rejects duplicate keys and accepts entries in any order.

The direct typed-value encoding for map keys follows existing direct RPC values: booleans use one byte, integers use their fixed-width little-endian encoding, enums use one byte, and text uses a little-endian `u16` byte length followed by UTF-8 bytes. `bin` uses a little-endian `u16` byte length followed by the payload. Both lengths range from 0 through 65,535. Values use existing direct encodings, extended recursively for map values.

Nullable values that require distinction use an MSB-first null bitmap. A bit value of 1 means null. Unused low bits in the final byte must be zero. A struct places one bitmap before its existing field-state header, with one bit for each nullable field whose type is scalar, enum, or struct, in schema field order. A struct with no such fields has no nullable bitmap. A list with nullable scalar, enum, or struct elements places its bitmap after the count, in list order, before element payloads. A map with nullable scalar, enum, or struct values places its bitmap after the count, in canonical encoded-key order, before entries. Null collection slots omit their typed-value payload. Present nullable collection slots use direct typed-value encoding. Map keys cannot be nullable.

Nullable values passed directly through an API use one bitmap byte before the typed value when their type is scalar, enum, or struct. Its most-significant bit is the null bit and its remaining bits must be zero. Values nested in a list or map use the containing collection bitmap instead. Null `text`, `bin`, `list`, and `map` values are normalized to empty values and have no null bit in any context.

## Implementation boundaries

- Replace the flat `Name + IsList` type shape with a recursive type representation in AST, IR, and generator input.
- Update parsing, semantic resolution, type rendering, import collection, defaults, size calculation, validation, encode/decode generation, and API signatures on both backends.
- Extend struct-cycle detection through containers.
- Add map/list recursive encoding while preserving existing scalar, enum, and struct list bytes. `list<text>` and `list<bin>` items use the fixed `u16` text/bin format.
- Update `PROTOCOL.md`, `README.md`, active `.sb` schemas, demo docs, parser/generator tests, and generated Go/TypeScript fixtures.
- Preserve changelog entries as historical records.

## Verification

- Parser tests cover `list<T>`, `map<K,V>`, nested generic types, malformed delimiters, rejected old `[T]`, and invalid `nil` placements.
- Semantic tests cover key restrictions, declared enum keys, unknown types, nested values, and struct cycles through containers.
- Go and TypeScript tests cover round trips, byte-for-byte cross-language parity, deterministic map output across insertion orders, duplicate keys, accepted unsorted input, invalid enum/bool values, count/length bounds, and truncated input.
- Regenerate committed fixtures and require fixture synchronization, Go type checks, TypeScript strict type checks, and the repository test suites to pass.

## Open implementation calls

- The builder may choose the smallest internal helper structure that preserves the format above.
- Container nesting has no additional protocol depth limit. Existing schema cycle rejection remains in force, and runtime behavior for excessively deep acyclic input remains governed by normal stack and RPC size limits.
