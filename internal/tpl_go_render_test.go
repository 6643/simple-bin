package internal

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGoGeneratorCompilesScalarOnlyAPI(t *testing.T) {
	tmpDir := t.TempDir()
	g := NewGoGenerator(Config{GoDir: tmpDir})
	u32 := TplType{Name: "u32", Kind: TplKindBase}
	schema := &TplSchema{Apis: []TplApi{{
		Name:   "scalar_echo",
		Args:   []TplApiArg{{Name: "value", Type: u32}},
		Result: u32,
	}}}
	files, err := g.renderGoFiles(schema)
	if err != nil {
		t.Fatalf("render Go files: %v", err)
	}
	packageDir := filepath.Join(tmpDir, "sb")
	if err := os.MkdirAll(packageDir, 0o700); err != nil {
		t.Fatalf("create generated package: %v", err)
	}
	if err := os.WriteFile(filepath.Join(packageDir, "go.mod"), []byte("module scalarapitest\n\ngo 1.26.0\n"), 0o600); err != nil {
		t.Fatalf("write generated module: %v", err)
	}
	for _, file := range files {
		data := file.Data
		switch filepath.Base(file.RelativePath) {
		case "api._.go":
			data = []byte(g.renderAPIFile(schema.Apis))
		case "rpc.go":
			data = []byte(g.renderRPCFile(schema.Apis))
		}
		if err := os.WriteFile(filepath.Join(packageDir, filepath.Base(file.RelativePath)), data, 0o600); err != nil {
			t.Fatalf("write generated file %s: %v", file.RelativePath, err)
		}
	}
	command := exec.Command("go", "test", ".")
	command.Dir = packageDir
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("generated package tests failed: %v\n%s", err, strings.TrimSpace(string(output)))
	}
}

func TestGoGeneratorNullableDirectAPIRPCValues(t *testing.T) {
	tmpDir := t.TempDir()
	g := NewGoGenerator(Config{GoDir: tmpDir})
	u32 := TplType{Name: "u32", Kind: TplKindBase}
	boolType := TplType{Name: "bool", Kind: TplKindBase}
	textType := TplType{Name: "text", Kind: TplKindBase}
	binType := TplType{Name: "bin", Kind: TplKindBase}
	status := TplType{Name: "status", Kind: TplKindEnum}
	item := TplType{Name: "item", Kind: TplKindStruct}
	nullable := func(value TplType) TplType { value.Nullable = true; return value }
	list := TplType{Kind: TplKindList, Element: &u32}
	mapType := TplType{Kind: TplKindMap, Key: &textType, Value: &u32}
	apis := []TplApi{
		{Name: "nullable_u32_echo", Args: []TplApiArg{{Name: "value", Type: nullable(u32)}}, Result: nullable(u32)},
		{Name: "nullable_bool_echo", Args: []TplApiArg{{Name: "value", Type: nullable(boolType)}}, Result: nullable(boolType)},
		{Name: "nullable_status_echo", Args: []TplApiArg{{Name: "value", Type: nullable(status)}}, Result: nullable(status)},
		{Name: "nullable_item_echo", Args: []TplApiArg{{Name: "value", Type: nullable(item)}}, Result: nullable(item)},
		{Name: "nullable_text_echo", Args: []TplApiArg{{Name: "value", Type: nullable(textType)}}, Result: nullable(textType)},
		{Name: "nullable_bin_echo", Args: []TplApiArg{{Name: "value", Type: nullable(binType)}}, Result: nullable(binType)},
		{Name: "nullable_list_echo", Args: []TplApiArg{{Name: "value", Type: nullable(list)}}, Result: nullable(list)},
		{Name: "nullable_map_echo", Args: []TplApiArg{{Name: "value", Type: nullable(mapType)}}, Result: nullable(mapType)},
	}
	schema := &TplSchema{
		Enums:   []TplEnum{{Name: "status", Children: []TplEnumChild{{ID: 0, Name: "unknown"}, {ID: 1, Name: "active"}}}},
		Structs: []TplStruct{{Name: "item", Fields: []TplStructField{{Name: "value", Type: u32}}}},
		Apis:    apis,
	}
	if err := g.Generate(schema); err != nil {
		t.Fatalf("generate Go schema with nullable API stubs: %v", err)
	}
	packageDir := filepath.Join(tmpDir, "sb")
	if err := os.WriteFile(filepath.Join(packageDir, "go.mod"), []byte("module nullableapirpc\n\ngo 1.26.0\n"), 0o600); err != nil {
		t.Fatalf("write generated module: %v", err)
	}
	testSource := `package sb
import (
  "bytes"
  "context"
  "io"
  "net/http"
  "net/http/httptest"
  "testing"
)
func TestNullableDirectValuesUseMatchingWire(t *testing.T) {
  requests := make(chan []byte, 16)
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    body, _ := io.ReadAll(r.Body)
    requests <- append([]byte(nil), body...)
    _, _ = w.Write(body)
  }))
  defer server.Close()
  client := NewClient(server.URL)
  assertWire := func(name string, want []byte) {
    t.Helper()
    if got := <-requests; !bytes.Equal(got, want) { t.Fatalf("%s request bytes = %x, want %x", name, got, want) }
  }
  if result, status := CallNullableU32Echo(client, context.Background(), nil); status != RpcOk || result != nil { t.Fatalf("u32 null roundtrip = %v, %v", result, status) }
  assertWire("u32 null", []byte{0x80})
  zero := uint32(0)
  if result, status := CallNullableU32Echo(client, context.Background(), &zero); status != RpcOk || result == nil || *result != 0 { t.Fatalf("u32 default roundtrip = %v, %v", result, status) }
  assertWire("u32 default", []byte{0, 0, 0, 0, 0})
  if result, status := CallNullableBoolEcho(client, context.Background(), nil); status != RpcOk || result != nil { t.Fatalf("bool null roundtrip = %v, %v", result, status) }
  assertWire("bool null", []byte{0x80})
  falseValue := false
  if result, status := CallNullableBoolEcho(client, context.Background(), &falseValue); status != RpcOk || result == nil || *result { t.Fatalf("bool default roundtrip = %v, %v", result, status) }
  assertWire("bool default", []byte{0, 0})
  if result, status := CallNullableStatusEcho(client, context.Background(), nil); status != RpcOk || result != nil { t.Fatalf("enum null roundtrip = %v, %v", result, status) }
  assertWire("enum null", []byte{0x80})
  enumDefault := StatusUnknown
  if result, status := CallNullableStatusEcho(client, context.Background(), &enumDefault); status != RpcOk || result == nil || *result != enumDefault { t.Fatalf("enum default roundtrip = %v, %v", result, status) }
  assertWire("enum default", []byte{0, byte(enumDefault)})
  if result, status := CallNullableItemEcho(client, context.Background(), nil); status != RpcOk || result != nil { t.Fatalf("struct null roundtrip = %#v, %v", result, status) }
  assertWire("struct null", []byte{0x80})
  var typedDefault bytes.Buffer
  if err := SetItem(&typedDefault, &Item{}); err != nil { t.Fatal(err) }
  structWire := append([]byte{0}, typedDefault.Bytes()...)
  if !bytes.Equal(structWire, []byte{0, 0}) { t.Fatalf("nullable struct default bytes = %x, want 0000", structWire) }
  if result, status := CallNullableItemEcho(client, context.Background(), &Item{}); status != RpcOk || result == nil { t.Fatalf("struct default roundtrip = %#v, %v", result, status) }
  assertWire("struct default", structWire)
  if result, status := CallNullableTextEcho(client, context.Background(), ""); status != RpcOk || result != "" { t.Fatalf("text null normalization = %q, %v", result, status) }
  assertWire("text empty", []byte{0, 0})
  if result, status := CallNullableBinEcho(client, context.Background(), nil); status != RpcOk || len(result) != 0 { t.Fatalf("bin null normalization = %x, %v", result, status) }
  assertWire("bin empty", []byte{0, 0})
  if result, status := CallNullableListEcho(client, context.Background(), nil); status != RpcOk || len(result) != 0 { t.Fatalf("list null normalization = %v, %v", result, status) }
  assertWire("list empty", []byte{0})
  if result, status := CallNullableMapEcho(client, context.Background(), nil); status != RpcOk || len(result) != 0 { t.Fatalf("map null normalization = %v, %v", result, status) }
  assertWire("map empty", []byte{0})
}
func TestNullableDirectResultRejectsInvalidMarkersAndEmptyBody(t *testing.T) {
  for _, response := range [][]byte{{0x01}, {0x81}, {}} {
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.Copy(io.Discard, r.Body); _, _ = w.Write(response) }))
    result, status := CallNullableU32Echo(NewClient(server.URL), context.Background(), nil)
    server.Close()
    if status != RpcRespErr || result != nil { t.Fatalf("response %x produced %v, %v", response, result, status) }
  }
}
`
	if err := os.WriteFile(filepath.Join(packageDir, "nullable_api_test.go"), []byte(testSource), 0o600); err != nil {
		t.Fatalf("write generated test: %v", err)
	}
	command := exec.Command("go", "test", ".")
	command.Dir = packageDir
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("generated nullable API tests failed: %v\n%s", err, strings.TrimSpace(string(output)))
	}
}

func TestGoGeneratorWritesRecursiveMapFieldCodec(t *testing.T) {
	tmpDir := t.TempDir()
	g := NewGoGenerator(Config{GoDir: tmpDir})
	text := TplType{Name: "text", Kind: TplKindBase}
	bin := TplType{Name: "bin", Kind: TplKindBase}
	u32 := TplType{Name: "u32", Kind: TplKindBase}
	mapType := TplType{Kind: TplKindMap, Key: &text, Value: &u32}
	binMapType := TplType{Kind: TplKindMap, Key: &text, Value: &bin}
	status := TplType{Name: "status", Kind: TplKindEnum}
	enumMapType := TplType{Kind: TplKindMap, Key: &status, Value: &u32}
	item := TplType{Name: "item", Kind: TplKindStruct}
	itemMap := TplType{Kind: TplKindMap, Key: &status, Value: &item}
	listU32 := TplType{Kind: TplKindList, Element: &u32}
	nullableU32 := TplType{Name: "u32", Kind: TplKindBase, Nullable: true}
	nullableElements := TplType{Kind: TplKindList, Element: &nullableU32}
	nullableStatus := TplType{Name: "status", Kind: TplKindEnum, Nullable: true}
	nullableStatusElements := TplType{Kind: TplKindList, Element: &nullableStatus}
	nullableItem := TplType{Name: "item", Kind: TplKindStruct, Nullable: true}
	nullableItemElements := TplType{Kind: TplKindList, Element: &nullableItem}
	nullableListU32 := TplType{Kind: TplKindList, Element: &u32, Nullable: true}
	nestedMap := TplType{Kind: TplKindMap, Key: &text, Value: &listU32}
	nullableMap := TplType{Kind: TplKindMap, Key: &text, Value: &u32, Nullable: true}
	nullableValueMap := TplType{Kind: TplKindMap, Key: &text, Value: &nullableU32}
	nullableStatusMap := TplType{Kind: TplKindMap, Key: &text, Value: &nullableStatus}
	nullableItemMap := TplType{Kind: TplKindMap, Key: &text, Value: &nullableItem}
	nullableText := TplType{Name: "text", Kind: TplKindBase, Nullable: true}
	nullableBin := TplType{Name: "bin", Kind: TplKindBase, Nullable: true}
	nullableList := TplType{Kind: TplKindList, Element: &u32, Nullable: true}
	nullableNestedMap := TplType{Kind: TplKindMap, Key: &text, Value: &u32, Nullable: true}
	nullableBool := TplType{Name: "bool", Kind: TplKindBase, Nullable: true}
	nullableTextMap := TplType{Kind: TplKindMap, Key: &text, Value: &nullableText}
	nullableBinMap := TplType{Kind: TplKindMap, Key: &text, Value: &nullableBin}
	nullableListMap := TplType{Kind: TplKindMap, Key: &text, Value: &nullableList}
	nullableNestedMapValues := TplType{Kind: TplKindMap, Key: &text, Value: &nullableNestedMap}
	nullableBoolMap := TplType{Kind: TplKindMap, Key: &text, Value: &nullableBool}
	deepMap := TplType{Kind: TplKindMap, Key: &text, Value: &nestedMap}
	listOfMaps := TplType{Kind: TplKindList, Element: &mapType}
	listNestedMap := TplType{Kind: TplKindMap, Key: &text, Value: &listOfMaps}
	schema := &TplSchema{
		Enums: []TplEnum{{Name: "status", Children: []TplEnumChild{{ID: 1, Name: "active"}}}},
		Structs: []TplStruct{
			{Name: "item", Fields: []TplStructField{{Name: "value", Type: u32}}},
			{Name: "inventory", Fields: []TplStructField{{Name: "counts", Type: mapType}, {Name: "items", Type: itemMap}, {Name: "nested", Type: nestedMap}, {Name: "deep", Type: deepMap}, {Name: "listNested", Type: listNestedMap}, {Name: "blobs", Type: binMapType}, {Name: "nullableCounts", Type: nullableValueMap}, {Name: "nullableStatuses", Type: nullableStatusMap}, {Name: "nullableItems", Type: nullableItemMap}, {Name: "nullableTexts", Type: nullableTextMap}, {Name: "nullableBins", Type: nullableBinMap}, {Name: "nullableLists", Type: nullableListMap}, {Name: "nullableMaps", Type: nullableNestedMapValues}, {Name: "nullableBools", Type: nullableBoolMap}, {Name: "optionalCount", Type: TplType{Name: "i8", Kind: TplKindBase, Nullable: true}}, {Name: "optionalStatus", Type: TplType{Name: "status", Kind: TplKindEnum, Nullable: true}}, {Name: "optionalItem", Type: TplType{Name: "item", Kind: TplKindStruct, Nullable: true}}, {Name: "optionalList", Type: nullableListU32}, {Name: "nullableElements", Type: nullableElements}, {Name: "nullableStatusElements", Type: nullableStatusElements}, {Name: "nullableItemElements", Type: nullableItemElements}, {Name: "optionalMap", Type: nullableMap}}},
		},
		Apis: []TplApi{
			{Name: "map_echo", Args: []TplApiArg{{Name: "values", Type: mapType}}, Result: mapType},
			{Name: "nullable_list_echo", Args: []TplApiArg{{Name: "values", Type: nullableElements}}, Result: nullableElements},
			{Name: "nullable_map_echo", Args: []TplApiArg{{Name: "values", Type: nullableValueMap}}, Result: nullableValueMap},
			{Name: "enum_map_echo", Args: []TplApiArg{{Name: "values", Type: enumMapType}}, Result: enumMapType},
			{Name: "nested_echo", Args: []TplApiArg{{Name: "values", Type: listOfMaps}}, Result: listOfMaps},
			{Name: "map_list_echo", Args: []TplApiArg{{Name: "values", Type: nestedMap}}, Result: nestedMap},
		},
	}
	if err := g.Generate(schema); err != nil {
		t.Fatalf("generate Go: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(tmpDir, "sb", "schema.gen.go"))
	if err != nil {
		t.Fatalf("read generated schema: %v", err)
	}
	generated := string(content)
	assertContains(t, generated, "Counts map[string]uint32")
	assertContains(t, generated, "SizeMapBody(s.Counts")
	assertContains(t, generated, "SetMapBody(buf, s.Counts")
	assertContains(t, generated, "GetMapBody(buf, int(count)")
	assertContains(t, generated, "MapField[Inventory, string, uint32]")
	assertContains(t, generated, "MapField[Inventory, Status, *Item]")
	assertContains(t, generated, "MapField[Inventory, string, []uint32]")
	assertContains(t, generated, "MapField[Inventory, string, map[string][]uint32]")
	assertContains(t, generated, "MapField[Inventory, string, []map[string]uint32]")
	assertContains(t, generated, "MapField[Inventory, string, []byte]")
	module := "module mapfieldtest\n\ngo 1.26.0\n"
	packageDir := filepath.Join(tmpDir, "sb")
	if err := os.WriteFile(filepath.Join(packageDir, "go.mod"), []byte(module), 0o600); err != nil {
		t.Fatalf("write generated module: %v", err)
	}
	testSource := `package sb
import (
  "bytes"
  "context"
  "fmt"
  "io"
  "net/http"
  "net/http/httptest"
  "reflect"
  "testing"
)
func TestMapRoundTripAndOrdering(t *testing.T) {
	left := &Inventory{Counts: map[string]uint32{"b": 2, "a": 1}, Items: map[Status]*Item{StatusActive: {Value: 9}}, Nested: map[string][]uint32{"z": {3, 4}, "a": {1, 2}}, Deep: map[string]map[string][]uint32{"outer": {"inner": {8, 9}}}, ListNested: map[string][]map[string]uint32{"outer": {{"inner": 8}}}, Blobs: map[string][]byte{"payload": {1, 2, 3}}}
	right := &Inventory{Counts: map[string]uint32{"a": 1, "b": 2}, Items: map[Status]*Item{StatusActive: {Value: 9}}, Nested: map[string][]uint32{"a": {1, 2}, "z": {3, 4}}, Deep: map[string]map[string][]uint32{"outer": {"inner": {8, 9}}}, ListNested: map[string][]map[string]uint32{"outer": {{"inner": 8}}}, Blobs: map[string][]byte{"payload": {1, 2, 3}}}
  var first, second bytes.Buffer
  if err := SetInventory(&first, left); err != nil { t.Fatal(err) }
  if err := SetInventory(&second, right); err != nil { t.Fatal(err) }
  if !bytes.Equal(first.Bytes(), second.Bytes()) { t.Fatalf("map bytes differ: %x != %x", first.Bytes(), second.Bytes()) }
  var decoded Inventory
  if err := GetInventory(&first, &decoded); err != nil { t.Fatal(err) }
  if !EqInventory(left, &decoded) { t.Fatalf("round trip mismatch: %#v", decoded) }
}
func TestMapRejectsDuplicateKey(t *testing.T) {
  input := bytes.NewBuffer([]byte{0x40})
  if err := SetU8(input, 2); err != nil { t.Fatal(err) }
  for range 2 {
    if err := SetU8(input, 1); err != nil { t.Fatal(err) }
	if err := SetText(input, "a"); err != nil { t.Fatal(err) }
    if err := SetU32(input, 1); err != nil { t.Fatal(err) }
  }
  var decoded Inventory
  if err := GetInventory(input, &decoded); err == nil { t.Fatal("expected duplicate-key error") }
}
func TestMapRejectsInvalidStateAndZeroCount(t *testing.T) {
  for _, data := range [][]byte{{0x80}, {0x40, 0}} {
    var decoded Inventory
    if err := GetInventory(bytes.NewBuffer(data), &decoded); err == nil { t.Fatalf("expected malformed map rejection for %x", data) }
  }
}
func TestNullableFieldsDistinguishNilAndDefault(t *testing.T) {
  zero := int8(0)
  defaultStatus := StatusActive
  zeroItem := defaultItem()
  left := &Inventory{OptionalCount: nil, OptionalStatus: nil, OptionalItem: nil}
  right := &Inventory{OptionalCount: &zero, OptionalStatus: &defaultStatus, OptionalItem: zeroItem}
  var leftBuf, rightBuf bytes.Buffer
  if err := SetInventory(&leftBuf, left); err != nil { t.Fatal(err) }
  if err := SetInventory(&rightBuf, right); err != nil { t.Fatal(err) }
  if bytes.Equal(leftBuf.Bytes(), rightBuf.Bytes()) { t.Fatal("nullable nil values encoded like explicit defaults") }
  var decodedNil, decodedDefault Inventory
  if err := GetInventory(bytes.NewBuffer(leftBuf.Bytes()), &decodedNil); err != nil { t.Fatal(err) }
  if err := GetInventory(bytes.NewBuffer(rightBuf.Bytes()), &decodedDefault); err != nil { t.Fatal(err) }
  if decodedNil.OptionalCount != nil || decodedNil.OptionalStatus != nil || decodedNil.OptionalItem != nil { t.Fatalf("nil values decoded non-nil: %#v", decodedNil) }
  if decodedDefault.OptionalCount == nil || *decodedDefault.OptionalCount != 0 || decodedDefault.OptionalStatus == nil || *decodedDefault.OptionalStatus != StatusActive || decodedDefault.OptionalItem == nil { t.Fatalf("explicit defaults decoded as nil: %#v", decodedDefault) }
	  if EqInventory(&decodedNil, &decodedDefault) { t.Fatal("nullable nil enum compared equal to explicit default") }
  equalDefaultStatus := StatusActive
  if !EqInventory(&Inventory{OptionalStatus: &defaultStatus}, &Inventory{OptionalStatus: &equalDefaultStatus}) { t.Fatal("equal nullable enum defaults compared unequal") }
  invalidStatus := Status(255)
	  if err := validateInventory(&Inventory{OptionalStatus: &invalidStatus}); err == nil { t.Fatal("invalid non-nil nullable enum passed validation") }
	  if err := validateInventory(&Inventory{OptionalStatus: nil}); err != nil { t.Fatalf("null nullable enum failed validation: %v", err) }
}
func TestRejectsNullFieldWithNonzeroHeaderState(t *testing.T) {
  input := bytes.NewBuffer([]byte{0x80, 0x00, 0x08, 0x00})
  var decoded Inventory
  if err := GetInventory(input, &decoded); err == nil { t.Fatal("expected null field with nonzero header state to be rejected") }
}
func TestNullableContainerFieldsNormalizeToEmpty(t *testing.T) {
  nilValues := &Inventory{OptionalList: nil, OptionalMap: nil}
  emptyValues := &Inventory{OptionalList: []uint32{}, OptionalMap: map[string]uint32{}}
  var nilBuf, emptyBuf bytes.Buffer
  if err := SetInventory(&nilBuf, nilValues); err != nil { t.Fatal(err) }
  if err := SetInventory(&emptyBuf, emptyValues); err != nil { t.Fatal(err) }
  nilSize, err := SizeInventory(nilValues)
  if err != nil { t.Fatal(err) }
  if nilSize != nilBuf.Len() { t.Fatalf("nullable inventory size = %d, encoded length = %d", nilSize, nilBuf.Len()) }
  if !bytes.Equal(nilBuf.Bytes(), emptyBuf.Bytes()) { t.Fatalf("nullable container bytes differ: %x != %x", nilBuf.Bytes(), emptyBuf.Bytes()) }
  var decoded Inventory
  if err := GetInventory(bytes.NewBuffer(nilBuf.Bytes()), &decoded); err != nil { t.Fatal(err) }
  if len(decoded.OptionalList) != 0 || len(decoded.OptionalMap) != 0 { t.Fatalf("nullable containers decoded non-empty: %#v", decoded) }
}
func TestNullableListElements(t *testing.T) {
  zero := uint32(0)
  values := &Inventory{NullableElements: []*uint32{nil, &zero, nil}}
  var encoded bytes.Buffer
  if err := SetInventory(&encoded, values); err != nil { t.Fatal(err) }
  size, err := SizeInventory(values)
  if err != nil { t.Fatal(err) }
  if size != encoded.Len() { t.Fatalf("nullable list size = %d, encoded length = %d", size, encoded.Len()) }
  var decoded Inventory
  if err := GetInventory(bytes.NewBuffer(encoded.Bytes()), &decoded); err != nil { t.Fatal(err) }
  if len(decoded.NullableElements) != 3 || decoded.NullableElements[0] != nil || decoded.NullableElements[1] == nil || *decoded.NullableElements[1] != 0 || decoded.NullableElements[2] != nil { t.Fatalf("nullable list round trip = %#v", decoded.NullableElements) }
  allNull := &Inventory{NullableElements: []*uint32{nil, nil}}
  var allNullBuf bytes.Buffer
  if err := SetInventory(&allNullBuf, allNull); err != nil { t.Fatal(err) }
  var decodedAllNull Inventory
  if err := GetInventory(bytes.NewBuffer(allNullBuf.Bytes()), &decodedAllNull); err != nil { t.Fatal(err) }
  if len(decodedAllNull.NullableElements) != 2 || decodedAllNull.NullableElements[0] != nil || decodedAllNull.NullableElements[1] != nil { t.Fatalf("all-null list round trip = %#v", decodedAllNull.NullableElements) }
  malformed := bytes.NewBuffer([]byte{1, 1, 1})
  if _, err := GetNullableList(malformed, 1, func(buf *bytes.Buffer) (*uint32, error) { value, err := GetU32(buf); return &value, err }, func() *uint32 { return nil }); err == nil { t.Fatal("expected nonzero nullable-list padding rejection") }
  enumDefault := StatusActive
  structDefault := defaultItem()
  withDefaults := &Inventory{NullableStatusElements: []*Status{nil, &enumDefault}, NullableItemElements: []*Item{nil, structDefault}}
  var defaultBuf bytes.Buffer
  if err := SetInventory(&defaultBuf, withDefaults); err != nil { t.Fatal(err) }
  var decodedDefaults Inventory
  if err := GetInventory(bytes.NewBuffer(defaultBuf.Bytes()), &decodedDefaults); err != nil { t.Fatal(err) }
  if decodedDefaults.NullableStatusElements[0] != nil || decodedDefaults.NullableStatusElements[1] == nil || *decodedDefaults.NullableStatusElements[1] != enumDefault { t.Fatalf("nullable enum list = %#v", decodedDefaults.NullableStatusElements) }
  if decodedDefaults.NullableItemElements[0] != nil || decodedDefaults.NullableItemElements[1] == nil { t.Fatalf("nullable struct list = %#v", decodedDefaults.NullableItemElements) }
  allNullTyped := &Inventory{NullableStatusElements: []*Status{nil, nil}, NullableItemElements: []*Item{nil, nil}}
  var allNullTypedBuf bytes.Buffer
  if err := SetInventory(&allNullTypedBuf, allNullTyped); err != nil { t.Fatal(err) }
  var decodedAllNullTyped Inventory
  if err := GetInventory(bytes.NewBuffer(allNullTypedBuf.Bytes()), &decodedAllNullTyped); err != nil { t.Fatal(err) }
  if decodedAllNullTyped.NullableStatusElements[0] != nil || decodedAllNullTyped.NullableStatusElements[1] != nil || decodedAllNullTyped.NullableItemElements[0] != nil || decodedAllNullTyped.NullableItemElements[1] != nil { t.Fatalf("all-null typed lists = %#v %#v", decodedAllNullTyped.NullableStatusElements, decodedAllNullTyped.NullableItemElements) }
}
func TestNullableMapValues(t *testing.T) {
  zero := uint32(0)
  values := map[string]*uint32{"aa": &zero, "z": nil}
  encodeKey := func(key string) ([]byte, error) { var encoded bytes.Buffer; if err := SetText(&encoded, key); err != nil { return nil, err }; return encoded.Bytes(), nil }
  setValue := func(buf *bytes.Buffer, value *uint32) error { return SetU32(buf, *value) }
  var encoded bytes.Buffer
  if err := SetNullableMapBody(&encoded, values, encodeKey, func(value *uint32) bool { return value == nil }, setValue); err != nil { t.Fatal(err) }
  want := []byte{2, 0x80, 1, 0, 'z', 2, 0, 'a', 'a', 0, 0, 0, 0}
  if !bytes.Equal(encoded.Bytes(), want) { t.Fatalf("nullable map vector = %x, want %x", encoded.Bytes(), want) }
  size, err := SizeNullableMapBody(values, encodeKey, func(value *uint32) bool { return value == nil }, func(value *uint32) (int, error) { return 4, nil })
  if err != nil || size != len(want) { t.Fatalf("nullable map size = %d, %v", size, err) }
  getKey := func(buf *bytes.Buffer) (string, error) { return GetText(buf) }
  getValue := func(buf *bytes.Buffer) (*uint32, error) { value, err := GetU32(buf); return &value, err }
  decoded, err := GetNullableMapBody(bytes.NewBuffer(want[1:]), 2, getKey, getValue, func() *uint32 { return nil })
  if err != nil || decoded["z"] != nil || decoded["aa"] == nil || *decoded["aa"] != 0 { t.Fatalf("nullable map decode = %#v, %v", decoded, err) }
  allNull := map[string]*uint32{"aa": nil, "z": nil}
  var allNullBuf bytes.Buffer
  if err := SetNullableMapBody(&allNullBuf, allNull, encodeKey, func(value *uint32) bool { return value == nil }, setValue); err != nil { t.Fatal(err) }
  if !bytes.Equal(allNullBuf.Bytes()[:2], []byte{2, 0xc0}) { t.Fatalf("all-null map prefix = %x", allNullBuf.Bytes()[:2]) }
  decodedAllNull, err := GetNullableMapBody(bytes.NewBuffer(allNullBuf.Bytes()[1:]), 2, getKey, getValue, func() *uint32 { return nil })
  if err != nil || decodedAllNull["aa"] != nil || decodedAllNull["z"] != nil { t.Fatalf("all-null map decode = %#v, %v", decodedAllNull, err) }
  unsorted := bytes.NewBuffer([]byte{0, 2, 0, 'a', 'a', 0, 0, 0, 0, 1, 0, 'z', 1, 0, 0, 0})
  decodedUnsorted, err := GetNullableMapBody(unsorted, 2, getKey, getValue, func() *uint32 { return nil })
  if err != nil || decodedUnsorted["aa"] == nil || *decodedUnsorted["aa"] != 0 || decodedUnsorted["z"] == nil || *decodedUnsorted["z"] != 1 { t.Fatalf("unsorted nullable map decode = %#v, %v", decodedUnsorted, err) }
  if _, err := GetNullableMapBody(bytes.NewBuffer([]byte{0x81}), 2, getKey, getValue, func() *uint32 { return nil }); err == nil { t.Fatal("expected nullable map padding rejection") }
}
func TestNullableMapFieldEqualityAndRoundTrip(t *testing.T) {
  zeroA, zeroB := uint32(0), uint32(0)
  left := &Inventory{NullableCounts: map[string]*uint32{"z": nil, "aa": &zeroA}, NullableStatuses: map[string]*Status{"z": nil}, NullableItems: map[string]*Item{"z": nil}}
  equal := &Inventory{NullableCounts: map[string]*uint32{"aa": &zeroB, "z": nil}, NullableStatuses: map[string]*Status{"z": nil}, NullableItems: map[string]*Item{"z": nil}}
  different := &Inventory{NullableCounts: map[string]*uint32{"aa": &zeroB, "z": &zeroA}}
  if !EqInventory(left, equal) { t.Fatal("equal nullable map values compare unequal") }
  if EqInventory(left, different) { t.Fatal("null and explicit default map values compare equal") }
  var encoded bytes.Buffer
  if err := SetInventory(&encoded, left); err != nil { t.Fatal(err) }
  size, err := SizeInventory(left); if err != nil || size != encoded.Len() { t.Fatalf("nullable map struct size = %d, bytes = %d, err = %v", size, encoded.Len(), err) }
  var decoded Inventory
  if err := GetInventory(bytes.NewBuffer(encoded.Bytes()), &decoded); err != nil { t.Fatal(err) }
  if !EqInventory(left, &decoded) { t.Fatalf("nullable map field round trip = %#v", decoded) }
}
func TestNullableEmptyLikeMapValuesAndBoolEncoding(t *testing.T) {
  values := &Inventory{
    NullableTexts: map[string]string{"empty": ""},
    NullableBins: map[string][]byte{"empty": nil},
    NullableLists: map[string][]uint32{"empty": nil},
    NullableMaps: map[string]map[string]uint32{"empty": nil},
    NullableBools: map[string]*bool{"yes": func() *bool { value := true; return &value }(), "no": func() *bool { value := false; return &value }()},
  }
  var encoded bytes.Buffer
  if err := SetInventory(&encoded, values); err != nil { t.Fatal(err) }
  var decoded Inventory
  if err := GetInventory(bytes.NewBuffer(encoded.Bytes()), &decoded); err != nil { t.Fatal(err) }
  if decoded.NullableTexts["empty"] != "" || len(decoded.NullableBins["empty"]) != 0 || len(decoded.NullableLists["empty"]) != 0 || len(decoded.NullableMaps["empty"]) != 0 { t.Fatalf("nullable empty-like map values = %#v %#v %#v %#v", decoded.NullableTexts, decoded.NullableBins, decoded.NullableLists, decoded.NullableMaps) }
  if decoded.NullableBools["yes"] == nil || !*decoded.NullableBools["yes"] || decoded.NullableBools["no"] == nil || *decoded.NullableBools["no"] { t.Fatalf("nullable bool map values = %#v", decoded.NullableBools) }
  var direct bytes.Buffer
  boolMap := map[string]*bool{"yes": values.NullableBools["yes"], "no": values.NullableBools["no"]}
  key := func(value string) ([]byte, error) { var out bytes.Buffer; if err := SetText(&out, value); err != nil { return nil, err }; return out.Bytes(), nil }
  if err := SetNullableMapBody(&direct, boolMap, key, func(value *bool) bool { return value == nil }, func(buf *bytes.Buffer, value *bool) error { if *value { return SetU8(buf, 1) }; return SetU8(buf, 0) }); err != nil { t.Fatal(err) }
	want := []byte{2, 0, 2, 0, 'n', 'o', 0, 3, 0, 'y', 'e', 's', 1}
  if !bytes.Equal(direct.Bytes(), want) { t.Fatalf("nullable bool map vector = %x, want %x", direct.Bytes(), want) }
  nilLike := &Inventory{NullableTexts: map[string]string{"x": ""}, NullableBins: map[string][]byte{"x": nil}, NullableLists: map[string][]uint32{"x": nil}, NullableMaps: map[string]map[string]uint32{"x": nil}}
  emptyLike := &Inventory{NullableTexts: map[string]string{"x": ""}, NullableBins: map[string][]byte{"x": {}}, NullableLists: map[string][]uint32{"x": {}}, NullableMaps: map[string]map[string]uint32{"x": {}}}
  var nilWire, emptyWire bytes.Buffer
  if err := SetInventory(&nilWire, nilLike); err != nil { t.Fatal(err) }
  if err := SetInventory(&emptyWire, emptyLike); err != nil { t.Fatal(err) }
  if !bytes.Equal(nilWire.Bytes(), emptyWire.Bytes()) { t.Fatalf("nullable empty-like map wires differ: %x != %x", nilWire.Bytes(), emptyWire.Bytes()) }
}
func TestNullableMapRPCRoundTrip(t *testing.T) {
  zero := uint32(0)
  values := map[string]*uint32{"z": nil, "aa": &zero}
  requests := make(chan []byte, 1)
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { body, _ := io.ReadAll(r.Body); requests <- body; _, _ = w.Write(body) }))
  defer server.Close()
  result, status := CallNullableMapEcho(NewClient(server.URL), context.Background(), values)
	  if status != RpcOk || !reflect.DeepEqual(values, result) { t.Fatalf("nullable map RPC = %#v, %v", result, status) }
  want := []byte{1, 2, 0x80, 1, 0, 'z', 2, 0, 'a', 'a', 0, 0, 0, 0}
  if request := <-requests; !bytes.Equal(request, want) { t.Fatalf("nullable map RPC wire = %x, want %x", request, want) }
}
func TestNullableListRPCRoundTrip(t *testing.T) {
  zero := uint32(0)
  values := []*uint32{nil, &zero, nil}
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { body, _ := io.ReadAll(r.Body); _, _ = w.Write(body) }))
  defer server.Close()
  result, status := CallNullableListEcho(NewClient(server.URL), context.Background(), values)
  if status != RpcOk || !reflect.DeepEqual(values, result) { t.Fatalf("nullable list RPC = %#v, %v", result, status) }
}
func TestRPCMapRoundTrip(t *testing.T) {
  var request []byte
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { request, _ = io.ReadAll(r.Body); _, _ = w.Write(request) }))
  defer server.Close()
  client := NewClient(server.URL)
  values := map[string]uint32{"b": 2, "a": 1}
  result, status := CallMapEcho(client, context.Background(), values)
  if status != RpcOk || !reflect.DeepEqual(values, result) { t.Fatalf("map RPC = %#v, %v", result, status) }
  if len(request) == 0 || request[0] != 1 { t.Fatalf("map RPC request framing = %x", request) }
  firstRequest := append([]byte(nil), request...)
  _, status = CallMapEcho(client, context.Background(), map[string]uint32{"a": 1, "b": 2})
  if status != RpcOk || !bytes.Equal(firstRequest, request) { t.Fatalf("map RPC output depends on insertion order: %x != %x", firstRequest, request) }
  nested := []map[string]uint32{{"x": 4}}
  got, status := CallNestedEcho(client, context.Background(), nested)
  if status != RpcOk || len(got) != 1 || got[0]["x"] != 4 { t.Fatalf("nested RPC = %#v, %v", got, status) }
  nestedMapValue := map[string][]uint32{"x": {4}}
  gotMap, status := CallMapListEcho(client, context.Background(), nestedMapValue)
  if status != RpcOk || !reflect.DeepEqual(gotMap, nestedMapValue) { t.Fatalf("map-list RPC = %#v, %v", gotMap, status) }
}
func TestRPCMapRejectsEnumNormalizationCollision(t *testing.T) {
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.Copy(w, r.Body) }))
  defer server.Close()
  client := NewClient(server.URL)
  _, status := CallEnumMapEcho(client, context.Background(), map[Status]uint32{0: 1, StatusActive: 2})
  if status != RpcReqErr { t.Fatalf("enum map collision status = %v, want %v", status, RpcReqErr) }
}
func TestRPCMapRejectsDuplicateResponseKeys(t *testing.T) {
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    payload := bytes.NewBuffer([]byte{1, 2})
    for range 2 {
      if err := SetU8(payload, 1); err != nil { t.Error(err); return }
	      if err := SetText(payload, "same"); err != nil { t.Error(err); return }
      if err := SetU32(payload, 7); err != nil { t.Error(err); return }
    }
    _, _ = w.Write(payload.Bytes())
  }))
  defer server.Close()
  result, status := CallMapEcho(NewClient(server.URL), context.Background(), map[string]uint32{})
  if status != RpcRespErr || result != nil { t.Fatalf("duplicate map response = %#v, %v", result, status) }
}
func TestRPCMapCountBoundaries(t *testing.T) {
  calls := 0
  var request []byte
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    calls++
    request, _ = io.ReadAll(r.Body)
    _, _ = w.Write([]byte{0})
  }))
  defer server.Close()
  client := NewClient(server.URL)
  values := make(map[string]uint32, 255)
  for i := 0; i < 255; i++ { values[fmt.Sprintf("k%03d", i)] = uint32(i) }
  result, status := CallMapEcho(client, context.Background(), values)
  if status != RpcOk || result != nil { t.Fatalf("255-entry map = %#v, %v", result, status) }
  if len(request) < 2 || request[0] != 1 || request[1] != 255 { t.Fatalf("255-entry request prefix = %x", request[:min(len(request), 2)]) }
  values["overflow"] = 256
  result, status = CallMapEcho(client, context.Background(), values)
  if status != RpcReqErr || result != nil { t.Fatalf("256-entry map = %#v, %v", result, status) }
  if calls != 1 { t.Fatalf("server handled %d requests, want 1", calls) }
}
`
	if err := os.WriteFile(filepath.Join(packageDir, "schema_map_test.go"), []byte(testSource), 0o600); err != nil {
		t.Fatalf("write generated package test: %v", err)
	}
	command := exec.Command("go", "test", ".")
	command.Dir = packageDir
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("generated package tests failed: %v\n%s", err, strings.TrimSpace(string(output)))
	}
}

func TestGoGeneratorWritesSchemaFile(t *testing.T) {
	tmpDir := t.TempDir()
	g := NewGoGenerator(Config{GoDir: tmpDir, GoTag: "json"})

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
					{Name: "id", Type: TplType{Name: "u32", Kind: TplKindBase}, Tag: "_id"},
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
		t.Fatalf("generate go failed: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(tmpDir, "sb", "schema.gen.go"))
	if err != nil {
		t.Fatalf("read schema.gen.go failed: %v", err)
	}
	text := string(content)

	runtimeContent, err := os.ReadFile(filepath.Join(tmpDir, "sb", "runtime.go"))
	if err != nil {
		t.Fatalf("read runtime.go failed: %v", err)
	}
	runtimeText := string(runtimeContent)

	assertContains(t, text, "package sb")
	assertContains(t, runtimeText, "package sb")
	assertContains(t, runtimeText, "func HeaderSize(bitCount int) int {")
	assertContains(t, text, "// Code generated by sb generator. DO NOT EDIT.")
	assertNotContains(t, text, "// Code generated by simple-bin generator. DO NOT EDIT.")
	assertNotContains(t, text, "rt \"simple-bin/go/sb/rt\"")
	assertNotContains(t, text, "rt \"sb/go/sb/rt\"")
	assertNotContains(t, text, "rt.")
	assertContains(t, text, "func isSimOperator(v SimOperator) bool {")
	assertContains(t, text, "func defaultSimOperator() SimOperator { return SimOperatorZz }")
	assertContains(t, text, "func normalizeSimOperator(v SimOperator) SimOperator {")
	assertContains(t, text, "func isAssignableSimOperator(v SimOperator) bool {")
	assertContains(t, text, "var simOperatorMeta = DefineEnum[SimOperator](")
	assertContains(t, text, "return GetEnumListInto(simOperatorMeta, buf, state, dst)")
	assertContains(t, text, "return SetEnumList(simOperatorMeta, buf, state, v)")
	assertContains(t, text, "return SizeEnumList(simOperatorMeta, v)")
	assertNotContains(t, text, "func sizeSimOperatorListItem(item SimOperator) (int, error) {")
	assertNotContains(t, text, "func getSimOperatorListItem(buf *bytes.Buffer) (SimOperator, error) {")
	assertNotContains(t, text, "func setSimOperatorListItem(buf *bytes.Buffer, item SimOperator) error {")
	assertContains(t, text, "var simMeta = DefineStruct[Sim](")
	assertContains(t, text, "func isZeroSim(s *Sim) bool { return IsZeroStruct(simMeta, s) }")
	assertContains(t, text, "func validateSim(s *Sim) error { return ValidateStruct(simMeta, s) }")
	assertContains(t, text, "func EqSim(a, b *Sim) bool { return EqStruct(simMeta, a, b) }")
	assertContains(t, text, "func SetSim(buf *bytes.Buffer, s *Sim) error {")
	assertContains(t, text, "func GetSim(buf *bytes.Buffer, s *Sim) error {")
	assertContains(t, text, "var simHeaderWidths = [...]uint8{1, 0, 1, 1, 2, 2, 2}")
	assertContains(t, text, "if err := ReadHeader(header, simHeaderWidths[:], headerStates[:], \"Sim header\"); err != nil { return err }")
	assertContains(t, text, "if err := WriteHeader(headerData[:], simHeaderWidths[:], headerStates[:]); err != nil { return fmt.Errorf(\"SetSim write header: %w\", err) }")
	assertContains(t, text, "func isZeroSim(s *Sim) bool {")
	assertContains(t, text, "func getSimInfoListBody(buf *bytes.Buffer, state uint8) ([]*SimInfo, error) {")
	assertContains(t, text, "func getSimInfoListBodyReuse(buf *bytes.Buffer, state uint8, dst []*SimInfo) ([]*SimInfo, error) {")
	assertContains(t, text, "return GetDefaultPtrListInto(buf, state, dst, defaultSimInfo, GetSimInfo)")
	assertContains(t, text, "return SetDefaultPtrList(")
	assertContains(t, text, "\"SimInfo\",")
	assertContains(t, text, "return SizeDefaultPtrList(")
	assertContains(t, text, "fieldSizeTitles, err := SizeTextList(s.Titles)")
	assertContains(t, text, "fieldSizeTags, err := SizeZeroList(s.Tags, 4)")
	assertContains(t, text, "valueTags, err := GetZeroListInto(buf, tagsState, reuseTags, GetU32)")
	assertContains(t, text, "if err := SetZeroList(buf, tagsState, s.Tags, 4, SetU32); err != nil { return fmt.Errorf(\"SetSim Tags: %w\", err) }")
	assertNotContains(t, text, "func IsSimOperator(v SimOperator) bool {")
	assertNotContains(t, text, "func DefaultSimOperator()")
	assertNotContains(t, text, "func ValidateSimInfo(")
	assertContains(t, text, "`json:\"_id\"`")

	apiContent, err := os.ReadFile(filepath.Join(tmpDir, "sb", "api._.go"))
	if err != nil {
		t.Fatalf("read api._.go failed: %v", err)
	}
	apiText := string(apiContent)
	assertNotContains(t, apiText, "rt \"simple-bin/go/sb/rt\"")
	assertNotContains(t, apiText, "rt \"sb/go/sb/rt\"")
	assertNotContains(t, apiText, "rt.")
	assertContains(t, apiText, "// Code generated by sb generator. DO NOT EDIT.")
	assertNotContains(t, apiText, "// Code generated by simple-bin generator. DO NOT EDIT.")
	assertContains(t, apiText, "func UserGetCountHandler(w http.ResponseWriter, r *http.Request) {")
	assertContains(t, apiText, "var page uint8")
	assertContains(t, apiText, "value, err := GetU8(buf)")
	assertContains(t, apiText, "page = value")
	assertContains(t, apiText, "if err := SetU8(&body, result); err != nil { w.WriteHeader(http.StatusInternalServerError); return }")
	assertContains(t, apiText, "func httpStatusFromRPC(status RpcErrCode) int {")
	assertContains(t, apiText, "w.WriteHeader(httpStatusFromRPC(status)); return false")
	assertNotContains(t, apiText, "type ApiUserGetCountReq struct {")
	assertNotContains(t, apiText, "type ApiUserGetCountResp struct {")
	assertNotContains(t, apiText, "readApiUserGetCountReq")
	assertNotContains(t, apiText, "setApiUserGetCountResp")
	// import 现在按实际使用裁剪, 未用到的包会被丢弃, 历史 compile hack 已移除.
	assertNotContains(t, apiText, "var _ = ")
	assertNotContains(t, apiText, "\"slices\"")

	rpcContent, err := os.ReadFile(filepath.Join(tmpDir, "sb", "rpc.go"))
	if err != nil {
		t.Fatalf("read rpc.go failed: %v", err)
	}
	rpcText := string(rpcContent)
	assertNotContains(t, rpcText, "rt \"simple-bin/go/sb/rt\"")
	assertNotContains(t, rpcText, "rt \"sb/go/sb/rt\"")
	assertNotContains(t, rpcText, "rt.")
	assertContains(t, rpcText, "func CallUserGetCount(c *Client, ctx context.Context, page uint8) (result uint8, errCode RpcErrCode) {")
	assertContains(t, rpcText, "if err := SetU8(&buf, page); err != nil {")
	assertContains(t, rpcText, "value, err := GetU8(respBuf)")
	assertContains(t, rpcText, "closeErr := resp.Body.Close()")
	assertContains(t, rpcText, "if isTimeout(readErr) || isTimeout(closeErr) || reqCtx.Err() == context.DeadlineExceeded || ctx.Err() == context.DeadlineExceeded {")
	assertNotContains(t, rpcText, "resp, err = httpClient.Do(req)\n\t\tcancel()")
	assertNotContains(t, rpcText, "ApiUserGetCountReq")
	assertNotContains(t, rpcText, "readApiUserGetCountResp")

	stubContent, err := os.ReadFile(filepath.Join(tmpDir, "sb", "api.user.get_count.go"))
	if err != nil {
		t.Fatalf("read api.user.get_count.go failed: %v", err)
	}
	stubText := string(stubContent)
	assertContains(t, stubText, "func user_get_count(ctx context.Context, page uint8) (result uint8, errCode RpcErrCode) {")
}

func TestGoGeneratorRemovesStaleManagedAPIFiles(t *testing.T) {
	tmpDir := t.TempDir()
	g := NewGoGenerator(Config{GoDir: tmpDir})
	sbDir := filepath.Join(tmpDir, "sb")

	withAPI := &TplSchema{
		Structs: []TplStruct{
			{Name: "user", Fields: []TplStructField{{Name: "id", Type: TplType{Name: "u32", Kind: TplKindBase}}}},
		},
		Apis: []TplApi{
			{Name: "get_count", Result: TplType{Name: "u32", Kind: TplKindBase}},
			{Name: "old_count", Result: TplType{Name: "u32", Kind: TplKindBase}},
		},
	}
	withoutAPI := &TplSchema{
		Structs: []TplStruct{
			{Name: "user", Fields: []TplStructField{{Name: "id", Type: TplType{Name: "u32", Kind: TplKindBase}}}},
		},
	}

	if err := g.Generate(withAPI); err != nil {
		t.Fatalf("generate schema with api failed: %v", err)
	}
	manualStub := filepath.Join(sbDir, "api.old_count.go")
	manualContent := []byte("// manual edit\npackage sb\n")
	if err := os.WriteFile(manualStub, manualContent, 0o644); err != nil {
		t.Fatalf("mark old stub manual failed: %v", err)
	}

	if err := g.Generate(withoutAPI); err != nil {
		t.Fatalf("regenerate schema without api failed: %v", err)
	}

	assertFileMissing(t, filepath.Join(sbDir, "api._.go"))
	assertFileMissing(t, filepath.Join(sbDir, "api.get_count.go"))
	assertFileMissing(t, filepath.Join(sbDir, "rpc.go"))
	content, err := os.ReadFile(manualStub)
	if err != nil {
		t.Fatalf("read manual api stub failed: %v", err)
	}
	if string(content) != string(manualContent) {
		t.Fatalf("manual api stub changed: got=%q want=%q", string(content), string(manualContent))
	}
}
