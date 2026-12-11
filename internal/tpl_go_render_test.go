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
	nestedMap := TplType{Kind: TplKindMap, Key: &text, Value: &listU32}
	deepMap := TplType{Kind: TplKindMap, Key: &text, Value: &nestedMap}
	listOfMaps := TplType{Kind: TplKindList, Element: &mapType}
	listNestedMap := TplType{Kind: TplKindMap, Key: &text, Value: &listOfMaps}
	schema := &TplSchema{
		Enums: []TplEnum{{Name: "status", Children: []TplEnumChild{{ID: 1, Name: "active"}}}},
		Structs: []TplStruct{
			{Name: "item", Fields: []TplStructField{{Name: "value", Type: u32}}},
			{Name: "inventory", Fields: []TplStructField{{Name: "counts", Type: mapType}, {Name: "items", Type: itemMap}, {Name: "nested", Type: nestedMap}, {Name: "deep", Type: deepMap}, {Name: "listNested", Type: listNestedMap}, {Name: "blobs", Type: binMapType}}},
		},
		Apis: []TplApi{
			{Name: "map_echo", Args: []TplApiArg{{Name: "values", Type: mapType}}, Result: mapType},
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
    if err := SetText(input, 1, "a"); err != nil { t.Fatal(err) }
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
      if err := SetText(payload, 1, "same"); err != nil { t.Error(err); return }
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
	assertContains(t, text, "var simHeaderWidths = [...]uint8{1, 2, 1, 1, 2, 2, 2}")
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
