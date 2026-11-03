package internal

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"path"
	"sort"
	"strings"
)

// stripCompileHackLines 剥除历史上为了"让某个 import 不被判定为未使用"而塞进生成物的占位声明.
// TODO: 等所有使用方都用过一版新生成器后删除, 还债条件是新生成器已在所有下游仓库重新跑过一遍.
var compileHackLines = map[string]struct{}{
	"var _ = slices.Equal[[]int, int]": {},
	"var _ = HeaderSize":               {},
}

// finalizeGoSource 对模板拼装出的 Go 源码做一次"生成即校验":
//  1. 剥除历史 compile hack 行;
//  2. 解析失败直接报错, 不把坏源码写到磁盘;
//  3. 按实际标识符使用情况裁剪 import, 消除 unused import;
//  4. gofmt 格式化, 保证生成物与 `gofmt -l` 结论一致.
func finalizeGoSource(filename string, src []byte) ([]byte, error) {
	text := stripCompileHackLines(string(src))

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, text, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("%s: 生成源码语法错误: %w", filename, err)
	}

	used := collectUsedIdents(file)
	kept, dropped := keptImports(file, used)
	if len(kept) == 0 {
		return nil, fmt.Errorf("%s: 生成源码没有任何有效 import", filename)
	}

	tokFile := fset.File(file.Pos())
	importDecl := findImportDecl(file)
	if importDecl == nil {
		return nil, fmt.Errorf("%s: 生成源码缺少 import 声明", filename)
	}
	start := tokFile.Offset(importDecl.Pos())
	end := tokFile.Offset(importDecl.End())

	var b strings.Builder
	b.WriteString(text[:start])
	b.WriteString(renderImportBlock(kept))
	b.WriteString(text[end:])

	formatted, err := format.Source([]byte(b.String()))
	if err != nil {
		return nil, fmt.Errorf("%s: 生成源码无法格式化 (dropped imports: %v): %w", filename, dropped, err)
	}
	return formatted, nil
}

func stripCompileHackLines(src string) string {
	lines := strings.Split(src, "\n")
	out := lines[:0]
	for _, line := range lines {
		if _, ok := compileHackLines[strings.TrimSpace(line)]; ok {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func collectUsedIdents(file *ast.File) map[string]struct{} {
	used := make(map[string]struct{}, 32)
	ast.Inspect(file, func(node ast.Node) bool {
		if ident, ok := node.(*ast.Ident); ok {
			used[ident.Name] = struct{}{}
		}
		return true
	})
	return used
}

// keptImports 只保留文件里真实使用到的包. 未使用的包被丢弃, 未知包保持原样.
func keptImports(file *ast.File, used map[string]struct{}) (kept []string, dropped []string) {
	for _, spec := range file.Imports {
		importPath := strings.Trim(spec.Path.Value, `"`)
		name := importSpecName(spec, importPath)
		if _, ok := used[name]; ok {
			kept = append(kept, importPath)
			continue
		}
		dropped = append(dropped, importPath)
	}
	sort.Strings(kept)
	sort.Strings(dropped)
	return kept, dropped
}

func importSpecName(spec *ast.ImportSpec, importPath string) string {
	if spec.Name != nil {
		return spec.Name.Name
	}
	return path.Base(importPath)
}

func findImportDecl(file *ast.File) *ast.GenDecl {
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if ok && gen.Tok == token.IMPORT {
			return gen
		}
	}
	return nil
}

func renderImportBlock(paths []string) string {
	var b strings.Builder
	b.WriteString("import (\n")
	for _, p := range paths {
		fmt.Fprintf(&b, "\t%q\n", p)
	}
	b.WriteString(")")
	return b.String()
}
