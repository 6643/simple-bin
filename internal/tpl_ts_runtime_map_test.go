package internal

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestTsRuntimeMapBodyBehavior(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is unavailable")
	}
	if output, err := exec.Command(node, "--experimental-strip-types", "--version").CombinedOutput(); err != nil {
		t.Skipf("node does not support --experimental-strip-types: %v: %s", err, output)
	}
	dir := t.TempDir()
	for name, source := range map[string]string{
		"runtime_base.ts":   renderTsRuntimeBaseSource(),
		"runtime_header.ts": renderTsRuntimeHeaderSource(),
		"runtime_bin.ts":    renderTsRuntimeBinSource(),
		"runtime_text.ts":   renderTsRuntimeTextSource(),
		"runtime_map.ts":    renderTsRuntimeMapSource(),
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0o644); err != nil {
			t.Fatalf("write %s failed: %v", name, err)
		}
	}
	testSource, err := os.ReadFile(filepath.Join("testdata", "ts_map_runtime.test.ts"))
	if err != nil {
		t.Fatalf("read TS runtime map test failed: %v", err)
	}
	testPath := filepath.Join(dir, "runtime_map.test.ts")
	if err := os.WriteFile(testPath, testSource, 0o644); err != nil {
		t.Fatalf("write TS runtime map test failed: %v", err)
	}
	cmd := exec.Command(node, "--experimental-strip-types", "--test", testPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Node TypeScript runtime map tests failed: %v\n%s", err, output)
	}
}

func TestTsGeneratedMapCodecsRunInNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is unavailable")
	}
	if output, err := exec.Command(node, "--experimental-strip-types", "--version").CombinedOutput(); err != nil {
		t.Skipf("node does not support --experimental-strip-types: %v: %s", err, output)
	}
	dir := filepath.Join(t.TempDir(), "ts")
	text := TplType{Name: "text", Kind: TplKindBase}
	u32 := TplType{Name: "u32", Kind: TplKindBase}
	bin := TplType{Name: "bin", Kind: TplKindBase}
	boolType := TplType{Name: "bool", Kind: TplKindBase}
	item := TplType{Name: "item", Kind: TplKindStruct}
	list := TplType{Kind: TplKindList, Element: &u32}
	boolList := TplType{Kind: TplKindList, Element: &boolType}
	textList := TplType{Kind: TplKindList, Element: &text}
	binList := TplType{Kind: TplKindList, Element: &bin}
	counts := TplType{Kind: TplKindMap, Key: &text, Value: &u32}
	titles := TplType{Kind: TplKindMap, Key: &text, Value: &text}
	blobs := TplType{Kind: TplKindMap, Key: &text, Value: &bin}
	nested := TplType{Kind: TplKindMap, Key: &text, Value: &list}
	deep := TplType{Kind: TplKindMap, Key: &text, Value: &counts}
	items := TplType{Kind: TplKindMap, Key: &text, Value: &item}
	boolLists := TplType{Kind: TplKindMap, Key: &text, Value: &boolList}
	textLists := TplType{Kind: TplKindMap, Key: &text, Value: &textList}
	binLists := TplType{Kind: TplKindMap, Key: &text, Value: &binList}
	schema := &TplSchema{
		Structs: []TplStruct{
			{Name: "item", Fields: []TplStructField{{Name: "id", Type: u32}}},
			{Name: "inventory", Fields: []TplStructField{
				{Name: "counts", Type: counts}, {Name: "titles", Type: titles}, {Name: "blobs", Type: blobs},
				{Name: "nested", Type: nested}, {Name: "deep", Type: deep}, {Name: "items", Type: items},
				{Name: "bool_lists", Type: boolLists}, {Name: "text_lists", Type: textLists}, {Name: "bin_lists", Type: binLists},
			}},
		},
		Apis: []TplApi{
			{Name: "echo_binary", Args: []TplApiArg{{Name: "values", Type: blobs}}, Result: blobs},
			{Name: "echo_nested", Args: []TplApiArg{{Name: "values", Type: nested}}, Result: nested},
			{Name: "echo_text_lists", Args: []TplApiArg{{Name: "values", Type: textLists}}, Result: textLists},
		},
	}
	if err := NewTsGenerator(Config{TsDir: dir}).Generate(schema); err != nil {
		t.Fatalf("generate TS map package failed: %v", err)
	}
	testSource, err := os.ReadFile(filepath.Join("testdata", "ts_generated_map.test.ts"))
	if err != nil {
		t.Fatalf("read generated TS map test failed: %v", err)
	}
	testPath := filepath.Join(dir, "sb", "generated_map.test.ts")
	if err := os.WriteFile(testPath, testSource, 0o644); err != nil {
		t.Fatalf("write generated TS map test failed: %v", err)
	}
	if tsc, err := exec.LookPath("tsc"); err == nil {
		entries, err := os.ReadDir(filepath.Join(dir, "sb"))
		if err != nil {
			t.Fatalf("read generated TS package failed: %v", err)
		}
		args := []string{"--noEmit", "--strict", "--allowImportingTsExtensions", "--target", "ES2022", "--module", "NodeNext", "--moduleResolution", "NodeNext"}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".ts") || strings.HasSuffix(entry.Name(), ".test.ts") {
				continue
			}
			args = append(args, filepath.Join(dir, "sb", entry.Name()))
		}
		t.Logf("strict TypeScript command: %s", strings.Join(append([]string{tsc}, args...), " "))
		cmd := exec.Command(tsc, args...)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("strict generated TypeScript check failed: %v\n%s", err, output)
		} else {
			t.Logf("strict TypeScript output: no diagnostics, exit status 0")
		}
	}
	t.Logf("Node TypeScript command: %s --experimental-strip-types --test %s", node, testPath)
	cmd := exec.Command(node, "--experimental-strip-types", "--test", testPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Node generated TypeScript map tests failed: %v\n%s", err, output)
	}
	t.Logf("Node TypeScript output:\n%s", output)
}
