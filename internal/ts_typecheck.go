package internal

import (
	"fmt"
	"regexp"
	"strings"
)

// `_.ts` 用 `export *` 把 runtime 与全部生成模块再导出一次.
// 两个模块导出同名成员时, TypeScript 不会报错退出, 而是在使用处报 TS2308,
// 或者在运行期表现为后者的实现覆盖前者.
//
// 生成器不依赖使用方跑 `tsc`, 因此这里在落盘前自己做一遍导出面检查:
// 同一个导出名最多只能有一个声明来源.

// validateTsPackage 校验生成模块之间的 TS 导出名不冲突.
func validateTsPackage(files []generatedFile) error {
	// runtime 的名字会通过 type.ts 进入 _.ts 的导出面.
	owners := make(map[string]string, 256)
	for name := range tsRuntimeExports() {
		owners[name] = "runtime"
	}

	for _, file := range files {
		if !strings.HasSuffix(file.RelativePath, ".ts") {
			continue
		}
		// runtime 文件本身已经作为 "runtime" 一组注入 owners, 不再单独比较:
		// 它们共用 `interface` + `const` 同名合并写法, 天然可以同文件重名.
		if isTsRuntimeFile(file.RelativePath) {
			continue
		}
		for _, name := range tsExportedNames(string(file.Data)) {
			if prev, ok := owners[name]; ok && prev != file.RelativePath {
				return fmt.Errorf("%s 与 %s 同时导出 %s, 会触发 TS2308", file.RelativePath, prev, name)
			}
			owners[name] = file.RelativePath
		}
	}
	return nil
}

// isTsRuntimeFile 判断是否为 runtime 模板直接产出的文件.
func isTsRuntimeFile(name string) bool {
	switch name {
	case "type.ts", "runtime_core.ts", "runtime_meta.ts":
		return true
	}
	return strings.HasPrefix(name, "runtime_")
}

// tsExportedNames 提取一个 TS 源文件里 `export` 声明的顶层名字.
// 纯 re-export 文件 (如 `_.ts` 的 `export * from`) 不产生新声明, 因此不返回任何名字.
func tsExportedNames(src string) []string {
	seen := make(map[string]struct{})
	names := make([]string, 0, 8)
	for _, match := range tsExportPattern.FindAllStringSubmatch(src, -1) {
		name := match[1]
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}
	return names
}

// tsImportPattern 匹配 `from "./x.ts"` 形式的相对 import.
var tsImportPattern = regexp.MustCompile(`from\s+"(\./[^"]+\.ts)"`)
