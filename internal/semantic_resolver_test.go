package internal

import (
	"strings"
	"testing"
)

func namedType(name string) TypeRef { return TypeRef{Kind: TypeRefNamed, Name: name} }

func listType(element TypeRef) TypeRef { return TypeRef{Kind: TypeRefList, Element: &element} }

func mapType(key, value TypeRef) TypeRef {
	return TypeRef{Kind: TypeRefMap, Key: &key, Value: &value}
}

func TestResolveRecursiveContainerTypes(t *testing.T) {
	schema := &Schema{
		Enums:   []Enum{{Name: "Status", Members: []EnumMemberRaw{{Name: "Ok"}}}},
		Structs: []Struct{{Name: "Item", Fields: []Field{{Name: "values", Type: mapType(namedType("text"), listType(namedType("u32")))}}}},
		APIs:    []API{{Name: "items", Result: mapType(namedType("text"), namedType("u32"))}},
	}
	ir, err := Resolve(schema)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	fieldType := ir.Structs[0].Fields[0].Type
	if fieldType.Kind != IRKindMap || fieldType.Key == nil || fieldType.Value == nil || fieldType.Value.Kind != IRKindList {
		t.Fatalf("unexpected recursive IR type: %+v", fieldType)
	}
	tpl := convertType(ir.APIs[0].Result)
	goType := (&GoGenerator{}).getGoType(tpl)
	tsType := (&TsGenerator{}).getTsType(tpl)
	if goType != "map[string]uint32" {
		t.Fatalf("unexpected Go map type: %s", goType)
	}
	if tsType != "Map<string, number>" {
		t.Fatalf("unexpected TS map type: %s", tsType)
	}
}

func TestResolveAcceptsApprovedMapKeys(t *testing.T) {
	keyNames := []string{"bool", "i8", "u8", "i16", "u16", "i32", "u32", "i64", "u64", "text", "Status"}
	fields := make([]Field, 0, len(keyNames))
	for _, name := range keyNames {
		fields = append(fields, Field{Name: "value_" + name, Type: mapType(namedType(name), namedType("u8"))})
	}
	schema := &Schema{
		Enums:   []Enum{{Name: "Status", Members: []EnumMemberRaw{{Name: "Ok"}}}},
		Structs: []Struct{{Name: "Item", Fields: fields}},
	}
	if _, err := Resolve(schema); err != nil {
		t.Fatalf("Resolve rejected approved map key: %v", err)
	}
}

func TestResolveRejectsUnsupportedMapKeys(t *testing.T) {
	keys := []TypeRef{namedType("f32"), namedType("f64"), namedType("bin"), namedType("Item"), listType(namedType("u8")), mapType(namedType("text"), namedType("u8"))}
	for _, key := range keys {
		_, err := Resolve(&Schema{Structs: []Struct{{Name: "Item", Fields: []Field{{Name: "value", Type: mapType(key, namedType("u8"))}}}}})
		if err == nil {
			t.Fatalf("expected map key rejection for %+v", key)
		}
	}
}

func TestResolveRejectsNilInContainer(t *testing.T) {
	nilType := namedType("nil")
	cases := []TypeRef{listType(nilType), mapType(namedType("text"), nilType), mapType(nilType, namedType("u8"))}
	for _, typ := range cases {
		_, err := Resolve(&Schema{Structs: []Struct{{Name: "Item", Fields: []Field{{Name: "value", Type: typ}}}}})
		if err == nil {
			t.Fatalf("expected nil rejection for %+v", typ)
		}
	}
}

func TestResolveRejectsCyclesThroughContainers(t *testing.T) {
	item := namedType("Item")
	_, err := Resolve(&Schema{Structs: []Struct{{Name: "Item", Fields: []Field{{Name: "children", Type: listType(item)}}}}})
	if err == nil || !strings.Contains(err.Error(), "Item -> Item") {
		t.Fatalf("unexpected cycle result: %v", err)
	}
}

func TestResolveBasic(t *testing.T) {
	schema := &Schema{
		Enums: []Enum{{
			Name: "Status",
			Members: []EnumMemberRaw{
				{Name: "Ok"},
				{Name: "Err"},
			},
		}},
		Structs: []Struct{{
			Name:   "User",
			Fields: []Field{{Name: "id", Type: TypeRef{Name: "u32"}}},
		}},
		APIs: []API{{
			Name:   "user.get",
			Args:   []APIArg{{Name: "id", Type: TypeRef{Name: "u32"}}},
			Result: TypeRef{Name: "User"},
		}},
	}

	irSchema, err := Resolve(schema)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if len(irSchema.Enums) != 1 || irSchema.Enums[0].Members[1].ID != 1 {
		t.Fatalf("unexpected enum resolve result: %+v", irSchema.Enums)
	}
}

func TestResolveUndefinedType(t *testing.T) {
	schema := &Schema{
		Structs: []Struct{{
			Name:   "User",
			Fields: []Field{{Name: "info", Type: TypeRef{Name: "NotExist"}}},
		}},
	}
	_, err := Resolve(schema)
	if err == nil {
		t.Fatal("expected undefined type error, got nil")
	}
}

func TestResolveEnumRejectDuplicateIDsInSameEnum(t *testing.T) {
	zero := uint8(0)
	schema := &Schema{
		Enums: []Enum{{
			Name: "Status",
			Members: []EnumMemberRaw{
				{Name: "Unknown", Value: &zero},
				{Name: "Active", Value: &zero},
			},
		}},
	}

	_, err := Resolve(schema)
	if err == nil {
		t.Fatal("expected duplicate enum id error, got nil")
	}
	if !strings.Contains(err.Error(), "成员 ID 重复") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestResolveEnumAllowSameIDAcrossDifferentEnums(t *testing.T) {
	zero := uint8(0)
	schema := &Schema{
		Enums: []Enum{
			{
				Name: "Status",
				Members: []EnumMemberRaw{
					{Name: "Unknown", Value: &zero},
				},
			},
			{
				Name: "Mode",
				Members: []EnumMemberRaw{
					{Name: "Off", Value: &zero},
				},
			},
		},
	}

	irSchema, err := Resolve(schema)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if len(irSchema.Enums) != 2 {
		t.Fatalf("unexpected enum count: %d", len(irSchema.Enums))
	}
	if irSchema.Enums[0].Members[0].ID != 0 || irSchema.Enums[1].Members[0].ID != 0 {
		t.Fatalf("unexpected enum ids: %+v", irSchema.Enums)
	}
}
