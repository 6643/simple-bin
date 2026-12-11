package internal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSchemaFile(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "schema.sb")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write schema file failed: %v", err)
	}
	return path
}

func resolveSchemaText(t *testing.T, body string) (*IRSchema, error) {
	t.Helper()
	l := New(body)
	p := NewParser(l)
	ast, err := p.ParseSchema()
	if err != nil {
		return nil, err
	}
	return Resolve(ast)
}

func TestResolveRejectsCodegenNameCollisions(t *testing.T) {
	cases := []struct {
		name   string
		schema string
		want   string
	}{
		{
			name:   "struct name folded to same go ident",
			schema: "Info {\n  a u8\n}\n\ninfo {\n  b u8\n}\n",
			want:   "生成名 Info",
		},
		{
			name:   "struct name collides with runtime symbol",
			schema: "HeaderSize {\n  a u8\n}\n",
			want:   "与 Go runtime 冲突",
		},
		{
			name:   "struct names fold to same ts file",
			schema: "fooBar {\n  a u8\n}\n\nfoo_bar {\n  b u8\n}\n",
			want:   "生成名 FooBar",
		},
		{
			name:   "struct names differ only by case fold into same ts file",
			schema: "Foo {\n  a u8\n}\n\nFOO {\n  b u8\n}\n",
			want:   "生成同名文件 struct_foo.ts",
		},
		{
			name:   "struct fields fold to same go member",
			schema: "S {\n  foo_bar u8\n  fooBar u8\n}\n",
			want:   "生成同名成员 FooBar",
		},
		{
			name:   "enum members fold to same go member",
			schema: "E = A_B(0) | AB(1)\n",
			want:   "生成同名成员 AB",
		},
		{
			name:   "struct name collides with ts runtime export",
			schema: "Serializable {\n  a u8\n}\n",
			want:   "与 TypeScript runtime 冲突",
		},
		{
			name:   "struct name collides with ts runtime type alias",
			schema: "Err {\n  a u8\n}\n",
			want:   "与 TypeScript runtime 冲突",
		},
		{
			name:   "struct field collides with ts struct protocol method",
			schema: "S {\n  set u8\n}\n",
			want:   "协议方法 set 冲突",
		},
		{
			name:   "struct field collides with ts struct getter",
			schema: "S {\n  get u8\n}\n",
			want:   "协议方法 get 冲突",
		},
		{
			name:   "enum name collides with struct name after folding",
			schema: "Kind = A(0)\n\nkind {\n  a u8\n}\n",
			want:   "生成名 Kind",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := resolveSchemaText(t, tc.schema)
			if err == nil {
				t.Fatalf("expected resolve error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.want)
			}
		})
	}
}

func TestResolveRejectsStructRefCycles(t *testing.T) {
	cases := []struct {
		name   string
		schema string
		want   string
	}{
		{
			name:   "self recursion",
			schema: "Node {\n  n Node\n  v u8\n}\n",
			want:   "Node -> Node",
		},
		{
			name:   "mutual recursion",
			schema: "A {\n  b B\n}\n\nB {\n  a A\n}\n",
			want:   "A -> B -> A",
		},
		{
			name:   "three way recursion",
			schema: "A {\n  b B\n}\n\nB {\n  c C\n}\n\nC {\n  a A\n}\n",
			want:   "A -> B -> C -> A",
		},
		{
			name:   "recursion through list",
			schema: "Node {\n  kids list<Node>\n}\n",
			want:   "Node -> Node",
		},
		{
			name:   "recursion through map value",
			schema: "Node {\n  kids map<text, list<Node>>\n}\n",
			want:   "Node -> Node",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := resolveSchemaText(t, tc.schema)
			if err == nil {
				t.Fatalf("expected resolve error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.want)
			}
		})
	}
}

func TestResolveAcceptsSharedStructReferences(t *testing.T) {
	// 菱形引用不是环, 必须放行.
	schema := "Leaf {\n  v u8\n}\n\nLeft {\n  leaf Leaf\n}\n\nRight {\n  leaf Leaf\n}\n\nRoot {\n  l Left\n  r Right\n}\n"
	if _, err := resolveSchemaText(t, schema); err != nil {
		t.Fatalf("diamond reference should be accepted, got %v", err)
	}
}

func TestGenerateRejectsSchemaThatDoesNotTypeCheck(t *testing.T) {
	// PascalCase 已拦住绝大多数冲突; 这里用结构化校验兜底:
	// 直接喂一个手工构造、绕过语义层的 TplSchema, 确认生成期仍能报错.
	tmpDir := t.TempDir()
	g := NewGoGenerator(Config{GoDir: tmpDir})
	schema := &TplSchema{
		Structs: []TplStruct{
			{Name: "HeaderSize", Fields: []TplStructField{{Name: "a", Type: TplType{Name: "u8", Kind: TplKindBase}}}},
		},
	}
	err := g.Generate(schema)
	if err == nil {
		t.Fatalf("expected generation to fail on runtime symbol collision")
	}
	if !strings.Contains(err.Error(), "类型检查失败") {
		t.Fatalf("error %q should mention type check failure", err.Error())
	}
}

func TestGoGeneratedFilesAreGofmtClean(t *testing.T) {
	tmpDir := t.TempDir()
	g := NewGoGenerator(Config{GoDir: tmpDir})
	schema := &TplSchema{
		Enums: []TplEnum{{Name: "kind", Children: []TplEnumChild{{ID: 0, Name: "a"}, {ID: 1, Name: "b"}}}},
		Structs: []TplStruct{{
			Name: "item",
			Fields: []TplStructField{
				{Name: "id", Type: TplType{Name: "u32", Kind: TplKindBase}},
				{Name: "name", Type: TplType{Name: "text", Kind: TplKindBase}},
				{Name: "kind", Type: TplType{Name: "kind", Kind: TplKindEnum}},
			},
		}},
		Apis: []TplApi{{
			Name:   "demo.get",
			Args:   []TplApiArg{{Name: "id", Type: TplType{Name: "u32", Kind: TplKindBase}}},
			Result: TplType{Name: "item", Kind: TplKindStruct},
		}},
	}
	if err := g.Generate(schema); err != nil {
		t.Fatalf("generate failed: %v", err)
	}

	entries, err := os.ReadDir(filepath.Join(tmpDir, "sb"))
	if err != nil {
		t.Fatalf("read generated dir failed: %v", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		path := filepath.Join(tmpDir, "sb", entry.Name())
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s failed: %v", entry.Name(), err)
		}
		formatted, err := finalizeGoSource(entry.Name(), body)
		if err != nil {
			t.Fatalf("finalize %s failed: %v", entry.Name(), err)
		}
		if string(formatted) != string(body) {
			t.Fatalf("%s is not idempotently formatted", entry.Name())
		}
	}
}

func TestGoGeneratedSourcesHaveNoUnusedImports(t *testing.T) {
	// 空 schema 过去会因为无条件 import "fmt" 而无法编译.
	tmpDir := t.TempDir()
	g := NewGoGenerator(Config{GoDir: tmpDir})
	if err := g.Generate(&TplSchema{}); err != nil {
		t.Fatalf("generate empty schema failed: %v", err)
	}
	body, err := os.ReadFile(filepath.Join(tmpDir, "sb", "schema.gen.go"))
	if err != nil {
		t.Fatalf("read schema.gen.go failed: %v", err)
	}
	if strings.Contains(string(body), `"fmt"`) {
		t.Fatalf("empty schema should not import fmt:\n%s", string(body))
	}
	assertNotContains(t, string(body), "var _ = slices.Equal[[]int, int]")
}
