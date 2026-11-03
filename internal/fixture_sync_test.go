package internal

import (
	"os"
	"path/filepath"
	"testing"
)

// fixture 产物是提交进仓库的. 如果没有一致性校验, 改了生成器却忘记重新生成,
// 仓库里的产物与生成器就会静默分叉, 而 fixture 测试仍然全绿.
// 这里用真实 schema 重新生成一遍, 与仓库里的产物逐字节对比.
func TestFixturesAreUpToDate(t *testing.T) {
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
	cfg := Config{
		GoDir: filepath.Join(tmpDir, "go"),
		TsDir: filepath.Join(tmpDir, "ts"),
		GoTag: "bson,json",
	}
	if err := Generate(resolved, cfg); err != nil {
		t.Fatalf("regenerate fixtures failed: %v", err)
	}

	compareGeneratedDir(t, filepath.Join(tmpDir, "go", "sb"), filepath.Join("..", "fixtures", "go", "sb"))
	compareGeneratedDir(t, filepath.Join(tmpDir, "ts", "sb"), filepath.Join("..", "fixtures", "ts", "sb"))
}

// compareGeneratedDir 只比较两侧都存在、且属于"生成物"的文件.
// 手写测试文件只存在于仓库侧, 因此不参与比较.
func compareGeneratedDir(t *testing.T, freshDir, repoDir string) {
	t.Helper()
	entries, err := os.ReadDir(freshDir)
	if err != nil {
		t.Fatalf("read fresh dir %s failed: %v", freshDir, err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		fresh, err := os.ReadFile(filepath.Join(freshDir, name))
		if err != nil {
			t.Fatalf("read fresh %s failed: %v", name, err)
		}
		committed, err := os.ReadFile(filepath.Join(repoDir, name))
		if err != nil {
			t.Fatalf("%s 存在于生成结果中但不在仓库里, 需要重新生成: %v", name, err)
		}
		if string(fresh) != string(committed) {
			t.Fatalf("%s 与生成器输出不一致, 需要重新生成", name)
		}
	}
}
