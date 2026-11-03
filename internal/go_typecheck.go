package internal

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"sort"
)

// validateGoPackage 对将要写盘的整包 Go 源码做一次类型检查.
//
// 为什么需要: 模板生成只能保证"模板拼装没写错", 无法发现
// schema 名字与 runtime 导出符号冲突 (如 struct 名为 `HeaderSize` / `GetU8`),
// 也无法发现 PascalCase 归一化后的重复声明 (如 `Info` 与 `info`).
// 这些错误若留到用户 `go build` 才发现, 定位成本远高于在生成期报错.
//
// 只使用标准库 importer: 生成物仅 import 标准库, 因此无需网络与外部依赖.
func validateGoPackage(files map[string][]byte) error {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)

	fset := token.NewFileSet()
	parsed := make([]*ast.File, 0, len(names))
	for _, name := range names {
		file, err := parser.ParseFile(fset, name, files[name], parser.ParseComments)
		if err != nil {
			return fmt.Errorf("%s: 生成源码语法错误: %w", name, err)
		}
		parsed = append(parsed, file)
	}

	var typeErrs []error
	conf := types.Config{
		Importer: importer.Default(),
		Error: func(err error) {
			typeErrs = append(typeErrs, err)
		},
	}
	conf.Check("sb", fset, parsed, nil)
	if len(typeErrs) == 0 {
		return nil
	}

	limit := len(typeErrs)
	if limit > 5 {
		limit = 5
	}
	msg := "生成源码类型检查失败"
	for _, err := range typeErrs[:limit] {
		msg += "\n  " + err.Error()
	}
	if len(typeErrs) > limit {
		msg += fmt.Sprintf("\n  ... 其余 %d 条略", len(typeErrs)-limit)
	}
	return fmt.Errorf("%s", msg)
}
