package internal

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestTsGeneratorWritesSchemaFile(t *testing.T) {
	tmpDir := t.TempDir()
	g := NewTsGenerator(Config{TsDir: tmpDir})
	sbDir := filepath.Join(tmpDir, "sb")
	staleRuntimeFile := filepath.Join(sbDir, "runtime_text_io.ts")
	staleRuntimeTestFile := filepath.Join(sbDir, "runtime_text_io.test.ts")
	if err := os.MkdirAll(sbDir, 0o755); err != nil {
		t.Fatalf("create sb dir failed: %v", err)
	}
	if err := os.WriteFile(staleRuntimeFile, []byte("stale"), 0o644); err != nil {
		t.Fatalf("write stale runtime file failed: %v", err)
	}
	if err := os.WriteFile(staleRuntimeTestFile, []byte("keep"), 0o644); err != nil {
		t.Fatalf("write stale runtime test file failed: %v", err)
	}

	schema := &TplSchema{
		Enums: []TplEnum{
			{
				Name: "sim_operator",
				Children: []TplEnumChild{
					{ID: 2, Name: "zz"},
					{ID: 3, Name: "lt"},
				},
			},
		},
		Structs: []TplStruct{
			{
				Name: "sim_info",
				Fields: []TplStructField{
					{Name: "title", Type: TplType{Name: "text", Kind: TplKindBase}},
				},
			},
			{
				Name: "sim",
				Fields: []TplStructField{
					{Name: "id", Type: TplType{Name: "u32", Kind: TplKindBase}},
					{Name: "name", Type: TplType{Name: "text", Kind: TplKindBase}},
					{Name: "operator", Type: TplType{Name: "sim_operator", Kind: TplKindEnum}},
					{Name: "ok", Type: TplType{Name: "bool", Kind: TplKindBase}},
					{Name: "tags", Type: TplType{Name: "u32", Kind: TplKindBase, IsList: true}},
					{Name: "titles", Type: TplType{Name: "text", Kind: TplKindBase, IsList: true}},
					{Name: "infos", Type: TplType{Name: "sim_info", Kind: TplKindStruct, IsList: true}},
				},
			},
		},
		Apis: []TplApi{
			{
				Name: "user.get_count",
				Args: []TplApiArg{
					{Name: "page", Type: TplType{Name: "u8", Kind: TplKindBase}},
				},
				Result: TplType{Name: "u8", Kind: TplKindBase},
			},
		},
	}

	if err := g.Generate(schema); err != nil {
		t.Fatalf("generate ts failed: %v", err)
	}

	assertFileMissing(t, staleRuntimeFile)
	assertFileExists(t, staleRuntimeTestFile)

	baseText := mustReadFile(t, filepath.Join(sbDir, "runtime_base.ts"))
	assertContains(t, baseText, "export interface Buffer")
	assertContains(t, baseText, "export const Buffer = _BufferCtor as unknown as BufferCtor;")
	assertNotContains(t, baseText, "export * from \"./runtime_buffer.ts\"")
	assertNotContains(t, baseText, "export * from \"./runtime_scalar.ts\"")

	headerText := mustReadFile(t, filepath.Join(sbDir, "runtime_header.ts"))
	assertContains(t, headerText, "export const writeHeader")
	assertContains(t, headerText, "export const encodeBitmap")
	assertNotContains(t, headerText, "export * from \"./runtime_bitmap.ts\"")
	assertNotContains(t, headerText, "export * from \"./runtime_state_header.ts\"")

	textRuntimeText := mustReadFile(t, filepath.Join(sbDir, "runtime_text.ts"))
	assertContains(t, textRuntimeText, "export const textLength")
	assertContains(t, textRuntimeText, "export const getText")
	assertNotContains(t, textRuntimeText, "export * from \"./runtime_text_utf8.ts\"")
	assertNotContains(t, textRuntimeText, "export * from \"./runtime_text_io.ts\"")

	binRuntimeText := mustReadFile(t, filepath.Join(sbDir, "runtime_bin.ts"))
	assertContains(t, binRuntimeText, "export const binLength")
	assertContains(t, binRuntimeText, "export const setBin")
	assertNotContains(t, binRuntimeText, "export * from \"./runtime_bin_state.ts\"")
	assertNotContains(t, binRuntimeText, "export * from \"./runtime_bin_io.ts\"")

	listRuntimeText := mustReadFile(t, filepath.Join(sbDir, "runtime_list.ts"))
	assertContains(t, listRuntimeText, "export const getDefaultList")
	assertContains(t, listRuntimeText, "export const getTextList")
	assertNotContains(t, listRuntimeText, "export * from \"./runtime_bitmap_list.ts\"")
	assertNotContains(t, listRuntimeText, "export * from \"./runtime_item_list.ts\"")

	enumRuntimeText := mustReadFile(t, filepath.Join(sbDir, "runtime_enum.ts"))
	assertContains(t, enumRuntimeText, "export interface EnumMeta<T extends number>")
	assertContains(t, enumRuntimeText, "export const getEnumList")
	assertNotContains(t, enumRuntimeText, "export * from \"./runtime_enum.ts\"")

	structRuntimeText := mustReadFile(t, filepath.Join(sbDir, "runtime_struct.ts"))
	assertContains(t, structRuntimeText, "export interface StructMeta<T>")
	assertContains(t, structRuntimeText, "export const setStruct")
	assertContains(t, structRuntimeText, "export const boolField")
	assertContains(t, structRuntimeText, "export const defaultListField")
	assertNotContains(t, structRuntimeText, "export * from \"./runtime_struct_core.ts\"")
	assertNotContains(t, structRuntimeText, "export * from \"./runtime_struct_field.ts\"")

	assertRuntimeContractFilesExactly(t, sbDir, []string{
		"type.ts",
		"runtime_base.ts",
		"runtime_header.ts",
		"runtime_text.ts",
		"runtime_bin.ts",
		"runtime_list.ts",
		"runtime_map.ts",
		"runtime_struct.ts",
		"runtime_enum.ts",
		"runtime_core.ts",
		"runtime_meta.ts",
	})
	assertFileExists(t, filepath.Join(sbDir, "type.ts"))
	assertFileMissing(t, filepath.Join(sbDir, "runtime_text_io.ts"))
	assertFileMissing(t, filepath.Join(sbDir, "runtime_text_state.ts"))
	assertFileMissing(t, filepath.Join(sbDir, "runtime_bin_length.ts"))
	assertFileMissing(t, filepath.Join(sbDir, "runtime_bin_io.ts"))
	assertFileMissing(t, filepath.Join(sbDir, "runtime_struct_scalar_field.ts"))
	assertFileMissing(t, filepath.Join(sbDir, "runtime_struct_default_list_field.ts"))

	typeText := mustReadFile(t, filepath.Join(sbDir, "type.ts"))
	assertReExportOnly(t, typeText)
	assertContains(t, typeText, "export * from \"./runtime_core.ts\"")
	assertContains(t, typeText, "export * from \"./runtime_meta.ts\"")

	coreText := mustReadFile(t, filepath.Join(sbDir, "runtime_core.ts"))
	assertReExportOnly(t, coreText)
	assertContains(t, coreText, "export * from \"./runtime_base.ts\"")
	assertContains(t, coreText, "export * from \"./runtime_header.ts\"")
	assertContains(t, coreText, "export * from \"./runtime_text.ts\"")
	assertContains(t, coreText, "export * from \"./runtime_bin.ts\"")
	assertContains(t, coreText, "export * from \"./runtime_list.ts\"")
	assertNoFineGrainedRuntimeRefs(t, typeText, []string{
		"./runtime_buffer",
		"./runtime_header_codec",
		"./runtime_text_io",
		"./runtime_bin_length",
		"./runtime_struct_scalar_field",
	})
	assertNoFineGrainedRuntimeRefs(t, coreText, []string{
		"./runtime_buffer",
		"./runtime_header_codec",
		"./runtime_text_io",
		"./runtime_bin_length",
		"./runtime_struct_scalar_field",
	})

	metaText := mustReadFile(t, filepath.Join(sbDir, "runtime_meta.ts"))
	assertReExportOnly(t, metaText)
	assertContains(t, metaText, "export * from \"./runtime_enum.ts\"")
	assertContains(t, metaText, "export * from \"./runtime_struct.ts\"")
	assertNotContains(t, metaText, "export interface EnumMeta<T extends number>")
	assertNotContains(t, metaText, "export interface StructMeta<T>")
	assertNotContains(t, metaText, "export const setStruct")
	assertNoFineGrainedRuntimeRefs(t, metaText, []string{
		"./runtime_struct_meta",
		"./runtime_struct_codec",
		"./runtime_struct_scalar_field",
		"./runtime_text_io",
		"./runtime_bin_length",
	})

	enumText := mustReadFile(t, filepath.Join(sbDir, "enum.ts"))
	assertNotContains(t, enumText, "from \"./type.ts\"")
	assertContains(t, enumText, "from \"./runtime_core.ts\"")
	assertContains(t, enumText, "from \"./runtime_meta.ts\"")
	assertNotContains(t, enumText, "export enum ")
	assertContains(t, enumText, "export const SimOperator = {")

	enumSmokeText := mustReadFile(t, filepath.Join(sbDir, "enum_smoke.test.ts"))
	assertContains(t, enumSmokeText, "from \"node:test\"")
	assertNotContains(t, enumSmokeText, "bun:test")
	// sim_operator 占用了 2/3, 第一个未占用 id 是 0, 反向用例必须用它而不是写死 255.
	assertContains(t, enumSmokeText, "_.IsSimOperator(0 as any), false")

	structText := mustReadFile(t, filepath.Join(sbDir, "struct_sim.ts"))
	assertNotContains(t, structText, "from \"./type.ts\"")
	assertContains(t, structText, "from \"./runtime_core.ts\"")
	assertContains(t, structText, "from \"./runtime_meta.ts\"")
	// struct 类型是 interface, node 只能类型剥离, 因此必须用 import type 引入.
	assertContains(t, structText, "import type { SimInfo } from \"./struct_sim_info.ts\"")
	assertNotContains(t, structText, "import { SimInfo,")

	rpcText := mustReadFile(t, filepath.Join(sbDir, "rpc.ts"))
	assertNotContains(t, rpcText, "from \"./type.ts\"")
	assertContains(t, rpcText, "from \"./runtime_core.ts\"")
	assertNotContains(t, rpcText, "from \"./runtime_meta.ts\"")
}

func TestTsGeneratorWritesRecursiveMapCodec(t *testing.T) {
	tmpDir := t.TempDir()
	g := NewTsGenerator(Config{TsDir: tmpDir})
	textType := TplType{Name: "text", Kind: TplKindBase}
	u32Type := TplType{Name: "u32", Kind: TplKindBase}
	statusType := TplType{Name: "status", Kind: TplKindEnum}
	itemType := TplType{Name: "item", Kind: TplKindStruct}
	listType := TplType{Kind: TplKindList, Element: &u32Type}
	mapType := TplType{Kind: TplKindMap, Key: &textType, Value: &u32Type}
	nullableMapType := TplType{Kind: TplKindMap, Key: &textType, Value: &u32Type, Nullable: true}
	nullableListType := TplType{Kind: TplKindList, Element: &u32Type, Nullable: true}
	nullableU32Type := TplType{Name: "u32", Kind: TplKindBase, Nullable: true}
	nullableMapValuesType := TplType{Kind: TplKindMap, Key: &textType, Value: &nullableU32Type}
	nullableElementsType := TplType{Kind: TplKindList, Element: &nullableU32Type}
	nullableStatusType := TplType{Name: "status", Kind: TplKindEnum, Nullable: true}
	nullableStatusMapType := TplType{Kind: TplKindMap, Key: &textType, Value: &nullableStatusType}
	nullableStatusElementsType := TplType{Kind: TplKindList, Element: &nullableStatusType}
	nullableItemType := TplType{Name: "item", Kind: TplKindStruct, Nullable: true}
	nullableItemMapType := TplType{Kind: TplKindMap, Key: &textType, Value: &nullableItemType}
	nullableItemElementsType := TplType{Kind: TplKindList, Element: &nullableItemType}
	nullableTextType := TplType{Name: "text", Kind: TplKindBase, Nullable: true}
	nullableTextElementsType := TplType{Kind: TplKindList, Element: &nullableTextType}
	nullableBinType := TplType{Name: "bin", Kind: TplKindBase, Nullable: true}
	nullableBinElementsType := TplType{Kind: TplKindList, Element: &nullableBinType}
	nullableListValueType := TplType{Kind: TplKindList, Element: &u32Type, Nullable: true}
	nullableListElementsType := TplType{Kind: TplKindList, Element: &nullableListValueType}
	nullableMapValueType := TplType{Kind: TplKindMap, Key: &textType, Value: &u32Type, Nullable: true}
	nullableMapElementsType := TplType{Kind: TplKindList, Element: &nullableMapValueType}
	nullableTextMapType := TplType{Kind: TplKindMap, Key: &textType, Value: &nullableTextType}
	nullableBinMapType := TplType{Kind: TplKindMap, Key: &textType, Value: &nullableBinType}
	nullableListMapType := TplType{Kind: TplKindMap, Key: &textType, Value: &nullableListValueType}
	nullableNestedMapValueType := TplType{Kind: TplKindMap, Key: &textType, Value: &nullableMapValueType}
	nullableBoolType := TplType{Name: "bool", Kind: TplKindBase, Nullable: true}
	nullableBoolMapType := TplType{Kind: TplKindMap, Key: &textType, Value: &nullableBoolType}
	nestedType := TplType{Kind: TplKindMap, Key: &statusType, Value: &listType}
	structMapType := TplType{Kind: TplKindMap, Key: &textType, Value: &itemType}
	enumMapType := TplType{Kind: TplKindMap, Key: &textType, Value: &statusType}
	schema := &TplSchema{
		Enums: []TplEnum{{Name: "status", Children: []TplEnumChild{{ID: 0, Name: "unknown"}, {ID: 1, Name: "ready"}}}},
		Structs: []TplStruct{
			{Name: "item", Fields: []TplStructField{{Name: "count", Type: u32Type}}},
			{Name: "inventory", Fields: []TplStructField{
				{Name: "counts", Type: mapType},
				{Name: "nested", Type: nestedType},
				{Name: "items", Type: structMapType},
				{Name: "statuses", Type: enumMapType},
				{Name: "nullableCounts", Type: nullableMapValuesType},
				{Name: "nullableStatuses", Type: nullableStatusMapType},
				{Name: "nullableItems", Type: nullableItemMapType},
				{Name: "nullableTexts", Type: nullableTextMapType},
				{Name: "nullableBins", Type: nullableBinMapType},
				{Name: "nullableLists", Type: nullableListMapType},
				{Name: "nullableMaps", Type: nullableNestedMapValueType},
				{Name: "nullableBools", Type: nullableBoolMapType},
				{Name: "optionalCount", Type: TplType{Name: "u32", Kind: TplKindBase, Nullable: true}},
				{Name: "optionalStatus", Type: TplType{Name: "status", Kind: TplKindEnum, Nullable: true}},
				{Name: "optionalItem", Type: TplType{Name: "item", Kind: TplKindStruct, Nullable: true}},
				{Name: "optionalItems", Type: nullableListType},
				{Name: "nullableElements", Type: nullableElementsType},
				{Name: "nullableStatusElements", Type: nullableStatusElementsType},
				{Name: "nullableItemElements", Type: nullableItemElementsType},
				{Name: "nullableTextElements", Type: nullableTextElementsType},
				{Name: "nullableBinElements", Type: nullableBinElementsType},
				{Name: "nullableListElements", Type: nullableListElementsType},
				{Name: "nullableMapElements", Type: nullableMapElementsType},
				{Name: "optionalMap", Type: nullableMapType},
			}},
		},
		Apis: []TplApi{
			{Name: "map_echo", Args: []TplApiArg{{Name: "values", Type: nestedType}}, Result: mapType},
			{Name: "nullable_map_echo", Args: []TplApiArg{{Name: "values", Type: nullableMapValuesType}}, Result: nullableMapValuesType},
			{Name: "nullable_list_echo", Args: []TplApiArg{{Name: "values", Type: nullableElementsType}}, Result: nullableElementsType},
			{Name: "nullable_u32_echo", Args: []TplApiArg{{Name: "value", Type: nullableU32Type}}, Result: nullableU32Type},
			{Name: "nullable_bool_echo", Args: []TplApiArg{{Name: "value", Type: nullableBoolType}}, Result: nullableBoolType},
			{Name: "nullable_status_echo", Args: []TplApiArg{{Name: "value", Type: nullableStatusType}}, Result: nullableStatusType},
			{Name: "nullable_item_echo", Args: []TplApiArg{{Name: "value", Type: nullableItemType}}, Result: nullableItemType},
			{Name: "nullable_text_echo", Args: []TplApiArg{{Name: "value", Type: nullableTextType}}, Result: nullableTextType},
			{Name: "nullable_bin_echo", Args: []TplApiArg{{Name: "value", Type: nullableBinType}}, Result: nullableBinType},
			{Name: "nullable_direct_list_echo", Args: []TplApiArg{{Name: "value", Type: nullableListType}}, Result: nullableListType},
			{Name: "nullable_direct_map_echo", Args: []TplApiArg{{Name: "value", Type: nullableMapType}}, Result: nullableMapType},
		},
	}
	if err := g.Generate(schema); err != nil {
		t.Fatalf("generate ts failed: %v", err)
	}
	sbDir := filepath.Join(tmpDir, "sb")
	structText := mustReadFile(t, filepath.Join(sbDir, "struct_inventory.ts"))
	assertContains(t, structText, "const inventoryHeaderWidths = [")
	assertContains(t, structText, "Map<string, number>")
	assertContains(t, structText, "Map<Status, number[]>")
	assertContains(t, structText, "new Map()")
	mapRuntimeText := mustReadFile(t, filepath.Join(sbDir, "runtime_map.ts"))
	assertContains(t, mapRuntimeText, "sizeMapBody")
	assertContains(t, mapRuntimeText, "setMapBody")
	assertContains(t, mapRuntimeText, "getMapBody")
	assertContains(t, structText, "rm.mapField")
	assertContains(t, structText, "eqItem(left as any, right as any)")
	assertContains(t, structText, "eqStatusValue(left as any, right as any)")
	assertContains(t, structText, "rt.eqList(left as any[], right as any[]")
	assertContains(t, structText, "optionalItems: number[] | null")
	assertContains(t, structText, "optionalMap: Map<string, number> | null")
	rpcText := mustReadFile(t, filepath.Join(sbDir, "rpc.ts"))
	assertContains(t, rpcText, "Map<Status, number[]>")
	assertContains(t, rpcText, "Map<string, number>")
	assertContains(t, rpcText, "setMapBody")
	assertContains(t, rpcText, "getMapBody")
	testSource := `import assert from "node:assert/strict";
import { Buffer } from "./runtime_core.ts";
import { getU32, setU32 } from "./runtime_base.ts";
import { getText, setText } from "./runtime_text.ts";
import { getNullableList } from "./runtime_list.ts";
import { getNullableMapBody, setNullableMapBody } from "./runtime_map.ts";
import { RpcClient, RpcErrCode } from "./rpc.ts";
import { DefaultStatus } from "./enum.ts";
import { newItem, setItem } from "./struct_item.ts";
import { eqInventory, getInventory, setInventory, validateInventory } from "./struct_inventory.ts";

const makeValue = (overrides: Record<string, unknown> = {}): any => ({
  counts: new Map(), nested: new Map(), items: new Map(), statuses: new Map(), nullableCounts: new Map(), nullableStatuses: new Map(), nullableItems: new Map(), nullableTexts: new Map(), nullableBins: new Map(), nullableLists: new Map(), nullableMaps: new Map(), nullableBools: new Map(),
  optionalCount: null, optionalStatus: null, optionalItem: null,
  optionalItems: null, nullableElements: [], nullableStatusElements: [], nullableItemElements: [], nullableTextElements: [], nullableBinElements: [], nullableListElements: [], nullableMapElements: [], optionalMap: null, ...overrides,
});
const encode = (value: any): Uint8Array => {
  const buffer = new Buffer();
  const err = setInventory(buffer, value);
  assert.equal(err, undefined);
  return buffer.bytes;
};

const nullValue = makeValue();
const explicitDefaults = makeValue({
  optionalCount: 0, optionalStatus: DefaultStatus(), optionalItem: newItem(),
});
assert.notDeepEqual(encode(nullValue), encode(explicitDefaults));
const [decodedNull, nullErr] = getInventory(new Buffer(encode(nullValue)));
assert.equal(nullErr, undefined);
assert.equal(decodedNull.optionalCount, null);
assert.equal(decodedNull.optionalStatus, null);
assert.equal(decodedNull.optionalItem, null);
const [decodedDefaults, defaultsErr] = getInventory(new Buffer(encode(explicitDefaults)));
assert.equal(defaultsErr, undefined);
assert.equal(decodedDefaults.optionalCount, 0);
assert.equal(decodedDefaults.optionalStatus, DefaultStatus());
assert.notEqual(decodedDefaults.optionalItem, null);
assert.ok(!eqInventory(decodedNull, decodedDefaults));
assert.ok(eqInventory(makeValue({ optionalStatus: DefaultStatus() }), makeValue({ optionalStatus: DefaultStatus() })));
assert.equal(validateInventory(makeValue()), undefined);
assert.ok(validateInventory(makeValue({ optionalStatus: 255 })) instanceof Error);

const mapValues = new Map<string, number | null>([["aa", 0], ["z", null]]);
const mapBuffer = new Buffer();
assert.equal(setNullableMapBody(mapBuffer, mapValues, (key) => { const encoded = new Buffer(); const error = setText(encoded, key); return [encoded.bytes, error === null ? undefined : error]; }, (buffer, value) => { const error = setU32(buffer, value); return error === null ? undefined : error; }), undefined);
assert.deepEqual(Array.from(mapBuffer.bytes), [2, 0x80, 1, 0, 0x7a, 2, 0, 0x61, 0x61, 0, 0, 0, 0]);
const [decodedMapBody, mapBodyErr] = getNullableMapBody(new Buffer(mapBuffer.bytes.subarray(1)), 2, (buffer) => { const [value, error] = getText(buffer); return [value, error === null ? undefined : error]; }, (buffer) => { const [value, error] = getU32(buffer); return [value, error === null ? undefined : error]; });
assert.equal(mapBodyErr, undefined);
assert.deepEqual(Array.from(decodedMapBody), [["z", null], ["aa", 0]]);
const reversedMapBuffer = new Buffer();
assert.equal(setNullableMapBody(reversedMapBuffer, new Map([["z", null], ["aa", 0]]), (key) => { const encoded = new Buffer(); const error = setText(encoded, key); return [encoded.bytes, error === null ? undefined : error]; }, (buffer, value) => { const error = setU32(buffer, value); return error === null ? undefined : error; }), undefined);
assert.deepEqual(Array.from(reversedMapBuffer.bytes), Array.from(mapBuffer.bytes));
const undefinedValueBuffer = new Buffer();
assert.equal(setNullableMapBody(undefinedValueBuffer, new Map([["aa", 0], ["z", undefined]]) as Map<string, number | null>, (key) => { const encoded = new Buffer(); const error = setText(encoded, key); return [encoded.bytes, error === null ? undefined : error]; }, (buffer, value) => { const error = setU32(buffer, value); return error === null ? undefined : error; }), undefined);
assert.deepEqual(Array.from(undefinedValueBuffer.bytes), Array.from(mapBuffer.bytes));
const [badMapPadding, badMapPaddingErr] = getNullableMapBody(new Buffer(Uint8Array.of(2, 0x81)), 2, (buffer) => { const [value, error] = getText(buffer); return [value, error === null ? undefined : error]; }, (buffer) => { const [value, error] = getU32(buffer); return [value, error === null ? undefined : error]; });
assert.ok(badMapPaddingErr instanceof Error);
const [unsortedMap, unsortedMapErr] = getNullableMapBody(new Buffer(Uint8Array.of(0, 2, 0, 0x61, 0x61, 0, 0, 0, 0, 1, 0, 0x7a, 0, 0, 0, 0)), 2, (buffer) => { const [value, error] = getText(buffer); return [value, error === null ? undefined : error]; }, (buffer) => { const [value, error] = getU32(buffer); return [value, error === null ? undefined : error]; });
assert.equal(unsortedMapErr, undefined);
assert.deepEqual(Array.from(unsortedMap), [["aa", 0], ["z", 0]]);
const [allNullMap, allNullBodyErr] = getNullableMapBody(new Buffer(Uint8Array.of(0xc0, 1, 0, 0x7a, 2, 0, 0x61, 0x61)), 2, (buffer) => { const [value, error] = getText(buffer); return [value, error === null ? undefined : error]; }, (buffer) => { const [value, error] = getU32(buffer); return [value, error === null ? undefined : error]; });
assert.equal(allNullBodyErr, undefined);
assert.deepEqual(Array.from(allNullMap), [["z", null], ["aa", null]]);
const allNullEncoded = new Buffer();
assert.equal(setNullableMapBody(allNullEncoded, new Map([["z", null], ["aa", null]]), (key) => { const encoded = new Buffer(); const error = setText(encoded, key); return [encoded.bytes, error === null ? undefined : error]; }, (buffer, value) => { const error = setU32(buffer, value); return error === null ? undefined : error; }), undefined);
const [allNullRoundTrip, allNullRoundTripErr] = getNullableMapBody(new Buffer(allNullEncoded.bytes.subarray(1)), 2, (buffer) => { const [value, error] = getText(buffer); return [value, error === null ? undefined : error]; }, (buffer) => { const [value, error] = getU32(buffer); return [value, error === null ? undefined : error]; });
assert.equal(allNullRoundTripErr, undefined);
assert.deepEqual(Array.from(allNullRoundTrip), [["z", null], ["aa", null]]);
const mapFieldValue = makeValue({
  nullableCounts: new Map([["z", null], ["aa", 0]]),
  nullableStatuses: new Map([["z", null], ["aa", DefaultStatus()]]),
  nullableItems: new Map([["z", null], ["aa", newItem()]]),
  nullableTexts: new Map([["null", null], ["empty", ""]]),
  nullableBins: new Map([["null", null], ["empty", new Uint8Array()]]),
  nullableLists: new Map([["null", null], ["empty", []]]),
  nullableMaps: new Map([["null", null], ["empty", new Map()]]),
  nullableBools: new Map([["false", false], ["true", true]]),
});
const [decodedMapFields, mapFieldsErr] = getInventory(new Buffer(encode(mapFieldValue)));
assert.equal(mapFieldsErr, undefined);
assert.deepEqual(Array.from(decodedMapFields.nullableCounts), [["z", null], ["aa", 0]]);
assert.deepEqual(Array.from(decodedMapFields.nullableStatuses), [["z", null], ["aa", DefaultStatus()]]);
assert.equal(decodedMapFields.nullableItems.get("z"), null);
assert.equal(decodedMapFields.nullableItems.get("aa")?.count, 0);
assert.deepEqual(Array.from(decodedMapFields.nullableTexts), [["null", ""], ["empty", ""]]);
assert.deepEqual(Array.from(decodedMapFields.nullableBins, ([key, value]) => [key, Array.from(value)]), [["null", []], ["empty", []]]);
assert.deepEqual(Array.from(decodedMapFields.nullableLists), [["null", []], ["empty", []]]);
assert.deepEqual(Array.from(decodedMapFields.nullableMaps, ([key, value]) => [key, Array.from(value)]), [["null", []], ["empty", []]]);
assert.deepEqual(Array.from(decodedMapFields.nullableBools), [["true", true], ["false", false]]);
for (const field of ["nullableCounts", "nullableStatuses", "nullableItems", "nullableTexts", "nullableBins", "nullableLists", "nullableMaps", "nullableBools"] as const) {
  const left = makeValue({ [field]: mapFieldValue[field] });
  const right = makeValue({ [field]: decodedMapFields[field] });
  assert.ok(eqInventory(left, right), field + " nullable map equality after roundtrip");
}
for (const [field, empty] of [["nullableTexts", ""], ["nullableBins", new Uint8Array()], ["nullableLists", []], ["nullableMaps", new Map()]] as const) {
  const normalizedNull = encode(makeValue({ [field]: new Map([["x", null]]) }));
  const explicitEmpty = encode(makeValue({ [field]: new Map([["x", empty]]) }));
  assert.deepEqual(Array.from(normalizedNull), Array.from(explicitEmpty), field + " null/empty wire normalization");
  assert.ok(eqInventory(makeValue({ [field]: new Map([["x", null]]) }), makeValue({ [field]: new Map([["x", empty]]) })), field + " null/empty equality");
}
assert.ok(eqInventory(mapFieldValue, { ...mapFieldValue,
  nullableCounts: new Map([["aa", 0], ["z", null]]),
  nullableStatuses: new Map([["aa", DefaultStatus()], ["z", null]]),
  nullableItems: new Map([["aa", newItem()], ["z", null]]),
}));
assert.ok(eqInventory(mapFieldValue, { ...mapFieldValue, nullableCounts: new Map([["aa", 0], ["z", undefined]]) as any, nullableStatuses: new Map([["aa", DefaultStatus()], ["z", undefined]]) as any, nullableItems: new Map([["aa", newItem()], ["z", undefined]]) as any }));
assert.ok(!eqInventory(mapFieldValue, makeValue({ nullableCounts: new Map([["z", 0], ["aa", 0]]) })));

const nullableElements = makeValue({ nullableElements: [null, 0, null] });
const [decodedList, listErr] = getInventory(new Buffer(encode(nullableElements)));
assert.equal(listErr, undefined);
assert.deepEqual(decodedList.nullableElements, [null, 0, null]);
const allNullList = makeValue({ nullableElements: [null, null] });
const [decodedAllNull, allNullErr] = getInventory(new Buffer(encode(allNullList)));
assert.equal(allNullErr, undefined);
assert.deepEqual(decodedAllNull.nullableElements, [null, null]);
const [decodedTypedLists, typedListsErr] = getInventory(new Buffer(encode(makeValue({
  nullableStatusElements: [null, DefaultStatus()], nullableItemElements: [null, newItem()],
}))));
assert.equal(typedListsErr, undefined);
assert.deepEqual(decodedTypedLists.nullableStatusElements, [null, DefaultStatus()]);
assert.equal(decodedTypedLists.nullableItemElements[0], null);
assert.equal(decodedTypedLists.nullableItemElements[1]?.count, 0);
const [decodedEmptyLikeLists, emptyLikeErr] = getInventory(new Buffer(encode(makeValue({
  nullableTextElements: [null, ""], nullableBinElements: [null, new Uint8Array()],
  nullableListElements: [null, []], nullableMapElements: [null, new Map()],
}))));
assert.equal(emptyLikeErr, undefined);
assert.deepEqual(decodedEmptyLikeLists.nullableTextElements, ["", ""]);
assert.deepEqual(decodedEmptyLikeLists.nullableBinElements.map((value) => Array.from(value)), [[], []]);
assert.deepEqual(decodedEmptyLikeLists.nullableListElements, [[], []]);
assert.deepEqual(decodedEmptyLikeLists.nullableMapElements, [new Map(), new Map()]);
const [badListPadding, badListPaddingErr] = getNullableList<number>(new Buffer(Uint8Array.of(1, 1, 1)), 1, (buffer) => {
  return getU32(buffer);
});
assert.ok(badListPaddingErr instanceof Error);

const originalFetch = globalThis.fetch;
let rpcRequest: Uint8Array | undefined;
let rpcResponseOverride: Uint8Array | null = null;
globalThis.fetch = async (_input, init) => {
  rpcRequest = new Uint8Array(init?.body as ArrayBuffer);
  return new Response(rpcResponseOverride ?? rpcRequest, { status: 200 });
};
try {
  const client = new RpcClient({ host: "http://nullable-list.test", enableRetries: false });
  const [rpcValues, rpcStatus] = await client.nullableListEcho([null, 0, null]);
  assert.equal(rpcStatus, RpcErrCode.Ok);
  assert.deepEqual(rpcValues, [null, 0, null]);
  assert.deepEqual(Array.from(rpcRequest ?? []), [1, 3, 0xa0, 0, 0, 0, 0]);
  const rpcMapValues = new Map<string, number | null>([["z", null], ["aa", 0]]);
  const [rpcMapResult, rpcMapStatus] = await client.nullableMapEcho(rpcMapValues);
  assert.equal(rpcMapStatus, RpcErrCode.Ok, JSON.stringify(Array.from(rpcRequest ?? [])));
  assert.deepEqual(Array.from(rpcMapResult), [["z", null], ["aa", 0]]);
  assert.deepEqual(Array.from(rpcRequest ?? []), [1, 2, 0x80, 1, 0, 0x7a, 2, 0, 0x61, 0x61, 0, 0, 0, 0]);
  const directCases: Array<[string, () => Promise<[any, number]>, number[]]> = [
    ["u32 null", () => client.nullableU32Echo(null), [0x80]],
    ["u32 default", () => client.nullableU32Echo(0), [0, 0, 0, 0, 0]],
    ["bool null", () => client.nullableBoolEcho(null), [0x80]],
    ["bool default", () => client.nullableBoolEcho(false), [0, 0]],
    ["enum null", () => client.nullableStatusEcho(null), [0x80]],
    ["enum default", () => client.nullableStatusEcho(DefaultStatus()), [0, DefaultStatus()]],
    ["struct null", () => client.nullableItemEcho(null), [0x80]],
    ["text null", () => client.nullableTextEcho(null), [0, 0]],
    ["bin null", () => client.nullableBinEcho(null), [0, 0]],
    ["list null", () => client.nullableDirectListEcho(null), [0]],
    ["map null", () => client.nullableDirectMapEcho(null), [0]],
  ];
  for (const [name, call, expected] of directCases) {
    const [value, status] = await call();
    assert.equal(status, RpcErrCode.Ok, name);
    assert.deepEqual(Array.from(rpcRequest ?? []), expected, name + " request bytes");
    if (["u32 null", "bool null", "enum null", "struct null"].includes(name)) assert.equal(value, null, name + " null round trip");
    if (name === "u32 default") assert.equal(value, 0);
    if (name === "bool default") assert.equal(value, false);
    if (name === "enum default") assert.equal(value, DefaultStatus());
    if (name === "text null") assert.equal(value, "");
    if (name === "bin null") assert.deepEqual(Array.from(value), []);
    if (name === "list null") assert.deepEqual(value, []);
    if (name === "map null") assert.deepEqual(Array.from(value), []);
  }
  const defaultItem = newItem();
  const structBody = new Buffer();
  assert.equal(setItem(structBody, defaultItem), undefined);
  assert.deepEqual(Array.from(structBody.bytes), [0]);
  const [defaultItemResult, defaultItemStatus] = await client.nullableItemEcho(defaultItem);
  assert.equal(defaultItemStatus, RpcErrCode.Ok);
  assert.deepEqual(Array.from(rpcRequest ?? []), [0, ...Array.from(structBody.bytes)], "struct default request bytes");
  assert.notEqual(defaultItemResult, null);
  for (const malformed of [[0x01], [0x81], []]) {
    rpcResponseOverride = Uint8Array.from(malformed);
    const [result, status] = await client.nullableU32Echo(null);
    assert.equal(result, 0);
    assert.equal(status, RpcErrCode.RespErr, "malformed nullable direct result " + Array.from(malformed));
  }
  rpcResponseOverride = null;
} finally {
  globalThis.fetch = originalFetch;
}

assert.deepEqual(encode(makeValue()), encode(makeValue({ optionalItems: [], optionalMap: new Map() })));
const [decodedContainers, containersErr] = getInventory(new Buffer(encode(makeValue())));
assert.equal(containersErr, undefined);
assert.deepEqual(decodedContainers.optionalItems, []);
assert.deepEqual(decodedContainers.optionalMap, new Map());
const [badPadding, paddingErr] = getInventory(new Buffer(new Uint8Array([0xe1, 0, 0])));
assert.ok(paddingErr instanceof Error);
const [conflictingNull, conflictingNullErr] = getInventory(new Buffer(new Uint8Array([0x80, 0, 0x80])));
assert.ok(conflictingNullErr instanceof Error);
`
	testPath := filepath.Join(sbDir, "nullable.test.ts")
	if err := os.WriteFile(testPath, []byte(testSource), 0o600); err != nil {
		t.Fatalf("write nullable test: %v", err)
	}
	command := exec.Command("node", "--test", testPath)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("generated nullable TS tests failed: %v\n%s", err, strings.TrimSpace(string(output)))
	}
	command = exec.Command("tsc", "--noEmit", "--strict", "--target", "es2022", "--module", "nodenext", "--moduleResolution", "nodenext", "--skipLibCheck", "--allowImportingTsExtensions", "struct_inventory.ts", "rpc.ts")
	command.Dir = sbDir
	output, err = command.CombinedOutput()
	if err != nil {
		t.Fatalf("generated nullable TS typecheck failed: %v\n%s", err, strings.TrimSpace(string(output)))
	}
}

func TestTsGeneratorRemovesStaleManagedSchemaFiles(t *testing.T) {
	tmpDir := t.TempDir()
	g := NewTsGenerator(Config{TsDir: tmpDir})
	sbDir := filepath.Join(tmpDir, "sb")

	withDefs := &TplSchema{
		Enums: []TplEnum{
			{Name: "status", Children: []TplEnumChild{{ID: 0, Name: "ok"}}},
		},
		Structs: []TplStruct{
			{Name: "user", Fields: []TplStructField{{Name: "id", Type: TplType{Name: "u32", Kind: TplKindBase}}}},
		},
		Apis: []TplApi{
			{Name: "get_count", Result: TplType{Name: "u32", Kind: TplKindBase}},
		},
	}
	changedDefs := &TplSchema{
		Structs: []TplStruct{
			{Name: "order", Fields: []TplStructField{{Name: "id", Type: TplType{Name: "u32", Kind: TplKindBase}}}},
		},
	}

	if err := g.Generate(withDefs); err != nil {
		t.Fatalf("generate schema with defs failed: %v", err)
	}
	manualTest := filepath.Join(sbDir, "rpc_manual.test.ts")
	if err := os.WriteFile(manualTest, []byte("keep"), 0o644); err != nil {
		t.Fatalf("write manual test failed: %v", err)
	}

	if err := g.Generate(changedDefs); err != nil {
		t.Fatalf("regenerate changed schema failed: %v", err)
	}

	assertFileMissing(t, filepath.Join(sbDir, "struct_user.ts"))
	assertFileMissing(t, filepath.Join(sbDir, "rpc.ts"))
	assertFileMissing(t, filepath.Join(sbDir, "rpc_smoke.test.ts"))
	assertFileMissing(t, filepath.Join(sbDir, "enum_smoke.test.ts"))
	assertFileExists(t, filepath.Join(sbDir, "struct_order.ts"))
	assertFileExists(t, manualTest)
	indexText := mustReadFile(t, filepath.Join(sbDir, "_.ts"))
	assertContains(t, indexText, "export * from \"./struct_order.ts\"")
	assertNotContains(t, indexText, "export * from \"./struct_user.ts\"")
}

func assertRuntimeContractFilesExactly(t *testing.T, dir string, want []string) {
	t.Helper()
	runtimeEntries, err := filepath.Glob(filepath.Join(dir, "runtime_*.ts"))
	if err != nil {
		t.Fatalf("glob runtime files failed: %v", err)
	}
	entries := append([]string{filepath.Join(dir, "type.ts")}, runtimeEntries...)
	got := make([]string, 0, len(entries))
	for _, entry := range entries {
		name := filepath.Base(entry)
		if strings.HasSuffix(name, ".test.ts") {
			continue
		}
		got = append(got, name)
	}
	sort.Strings(got)
	want = append([]string(nil), want...)
	sort.Strings(want)
	if len(got) != len(want) {
		t.Fatalf("unexpected runtime file count: got=%v want=%v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("unexpected runtime files: got=%v want=%v", got, want)
		}
	}
}

func assertFileExists(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected file exists: %s err=%v", path, err)
	}
}

func assertFileMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected file missing: %s err=%v", path, err)
	}
}

func mustReadFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s failed: %v", filepath.Base(path), err)
	}
	return string(content)
}

func assertReExportOnly(t *testing.T, text string) {
	t.Helper()
	for _, bad := range []string{
		"export interface ",
		"export const ",
		"export function ",
		"export class ",
		"export enum ",
		"export type ",
	} {
		assertNotContains(t, text, bad)
	}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "//") || strings.HasPrefix(line, "/*") || strings.HasPrefix(line, "*") || strings.HasPrefix(line, "*/") {
			continue
		}
		if !strings.HasPrefix(line, "export * from ") {
			t.Fatalf("expected re-export-only file, got line: %q", line)
		}
	}
}

func assertNoFineGrainedRuntimeRefs(t *testing.T, text string, disallowed []string) {
	t.Helper()
	for _, ref := range disallowed {
		assertNotContains(t, text, ref)
	}
}
