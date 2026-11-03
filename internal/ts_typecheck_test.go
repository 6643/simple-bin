package internal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateTsPackageRejectsCrossModuleCollisions(t *testing.T) {
	cases := []struct {
		name  string
		files []generatedFile
		want  string
	}{
		{
			name: "struct helper collides with enum helper",
			files: []generatedFile{
				{RelativePath: "enum.ts", Data: []byte("export const DefaultKind = 0\n")},
				{RelativePath: "struct_default_kind.ts", Data: []byte("export const DefaultKind = (): number => 0\n")},
			},
			want: "同时导出 DefaultKind",
		},
		{
			name: "runtime export collides with generated struct",
			files: []generatedFile{
				{RelativePath: "struct_err.ts", Data: []byte("export interface Err {}\n")},
			},
			want: "同时导出 Err",
		},
		{
			name: "two structs export same helper",
			files: []generatedFile{
				{RelativePath: "struct_a.ts", Data: []byte("export const newA = 0\n")},
				{RelativePath: "struct_b.ts", Data: []byte("export const newA = 1\n")},
			},
			want: "同时导出 newA",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateTsPackage(tc.files)
			if err == nil {
				t.Fatalf("expected validation error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.want)
			}
		})
	}
}

func TestValidateTsPackageAcceptsDistinctExports(t *testing.T) {
	files := []generatedFile{
		{RelativePath: "enum.ts", Data: []byte("export const KindKind = {}\nexport type Kind = number\n")},
		{RelativePath: "struct_item.ts", Data: []byte("export interface Item {\n  id: number;\n}\n")},
		{RelativePath: "_.ts", Data: []byte("export * from \"./type.ts\"\nexport * from \"./enum.ts\"\n")},
	}
	if err := validateTsPackage(files); err != nil {
		t.Fatalf("distinct exports should be accepted, got %v", err)
	}
}

// 生成的 TS 产物必须能被 tsc 接受. 这里不直接调用 tsc (它是可选外部工具),
// 而是检查"导出面 + import 目标"这两类会导致 tsc 必然失败的结构性问题.
func TestTsGeneratedFilesAreSelfConsistent(t *testing.T) {
	schemaPath := filepath.Join("..", "fixtures", "schema.sb")
	body, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatalf("read fixtures/schema.sb failed: %v", err)
	}
	astSchema, err := NewParser(New(string(body))).ParseSchema()
	if err != nil {
		t.Fatalf("parse fixtures/schema.sb failed: %v", err)
	}
	resolved, err := Resolve(astSchema)
	if err != nil {
		t.Fatalf("resolve fixtures/schema.sb failed: %v", err)
	}

	tmpDir := t.TempDir()
	cfg := Config{GoDir: filepath.Join(tmpDir, "go"), TsDir: filepath.Join(tmpDir, "ts")}
	if err := Generate(resolved, cfg); err != nil {
		t.Fatalf("generate failed: %v", err)
	}

	tsDir := filepath.Join(tmpDir, "ts", "sb")
	entries, err := os.ReadDir(tsDir)
	if err != nil {
		t.Fatalf("read generated ts dir failed: %v", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".ts") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(tsDir, entry.Name()))
		if err != nil {
			t.Fatalf("read %s failed: %v", entry.Name(), err)
		}
		for _, target := range tsRelativeImports(string(src)) {
			if !strings.HasSuffix(target, ".ts") {
				t.Fatalf("%s 的相对 import %q 缺少 .ts 后缀, node 无法解析", entry.Name(), target)
			}
			if _, err := os.Stat(filepath.Join(tsDir, target)); err != nil {
				t.Fatalf("%s import 了不存在的模块 %q", entry.Name(), target)
			}
		}
	}
}

// tsRelativeImports 提取 `from "./x.ts"` 形式的相对 import 目标.
func tsRelativeImports(src string) []string {
	targets := make([]string, 0, 8)
	for _, match := range tsImportPattern.FindAllStringSubmatch(src, -1) {
		targets = append(targets, match[1])
	}
	return targets
}
