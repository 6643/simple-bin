package internal

import (
	"fmt"
	"go/parser"
	"go/token"
	"regexp"
	"sync"
)

// 生成器会把 schema 里的名字映射成 Go/TS 标识符. 这个映射不是单射:
//   - `PascalCase` 会把 `foo_bar` 与 `fooBar` 折叠成同一个名字;
//   - `SnakeCase` 会把它们折叠成同一个文件名;
//   - 生成的名字还会与 runtime 已导出的符号撞名.
//
// 这些冲突在 Go 里表现成编译失败, 在 TS 里表现成 `export *` 静默覆盖或
// 运行期 TDZ 报错. 两者都不该留到使用方 `go build` / `node` 才发现.
//
// 保留名集合直接从 runtime 模板里解析出来, 不手工维护: runtime 增删符号时
// 这里自动跟随, 避免"两份真相"漂移.

// checkCodegenNames 校验整套 schema 在 Go/TS 两侧的标识符与文件名是否唯一.
func (r *resolver) checkCodegenNames(structs []IRStruct, enums []IREnum) error {
	if err := checkTypeNames(structs, enums); err != nil {
		return err
	}
	if err := checkStructFileNames(structs); err != nil {
		return err
	}
	if err := checkStructFieldNames(structs); err != nil {
		return err
	}
	if err := checkStructRefCycles(structs); err != nil {
		return err
	}
	return checkEnumMemberNames(enums)
}

// checkTypeNames 校验 struct/enum 归一后的类型名在包内唯一, 且不与 runtime 撞名.
func checkTypeNames(structs []IRStruct, enums []IREnum) error {
	goReserved := goRuntimeIdents()
	tsReserved := tsRuntimeExports()

	type owner struct {
		label string
	}
	owners := make(map[string]owner, len(structs)+len(enums))
	add := func(rawName, kind string) error {
		goName := PascalCase(rawName)
		if _, ok := goReserved[goName]; ok {
			return fmt.Errorf("%s %s 生成名 %s 与 Go runtime 冲突", kind, rawName, goName)
		}
		if _, ok := tsReserved[goName]; ok {
			return fmt.Errorf("%s %s 生成名 %s 与 TypeScript runtime 冲突", kind, rawName, goName)
		}
		if prev, ok := owners[goName]; ok {
			return fmt.Errorf("%s 生成名 %s 与 %s 冲突", kind+" "+rawName, goName, prev.label)
		}
		owners[goName] = owner{label: kind + " " + rawName}
		return nil
	}

	for _, st := range structs {
		if err := add(st.Name, "结构体"); err != nil {
			return err
		}
	}
	for _, enum := range enums {
		if err := add(enum.Name, "枚举"); err != nil {
			return err
		}
	}
	return nil
}

func checkStructFileNames(structs []IRStruct) error {
	owners := make(map[string]string, len(structs))
	for _, st := range structs {
		file := SnakeCase(st.Name)
		if owner, ok := owners[file]; ok {
			return fmt.Errorf("结构体 %s 与 %s 生成同名文件 struct_%s.ts", st.Name, owner, file)
		}
		owners[file] = st.Name
	}
	return nil
}

func checkStructFieldNames(structs []IRStruct) error {
	for _, st := range structs {
		// Go 用 PascalCase 的导出字段, TS 用 CamelCase 的接口属性, 两套折叠规则各查一遍.
		goOwners := make(map[string]string, len(st.Fields))
		tsOwners := make(map[string]string, len(st.Fields))
		for _, field := range st.Fields {
			goName := PascalCase(field.Name)
			if owner, ok := goOwners[goName]; ok {
				return fmt.Errorf("结构体 %s 字段 %s 与 %s 生成同名成员 %s", st.Name, field.Name, owner, goName)
			}
			goOwners[goName] = field.Name

			tsName := CamelCase(field.Name)
			if tsProtectedFields[tsName] {
				return fmt.Errorf("结构体 %s 字段 %s 与 TypeScript runtime 的 struct 协议方法 %s 冲突", st.Name, field.Name, tsName)
			}
			if owner, ok := tsOwners[tsName]; ok {
				return fmt.Errorf("结构体 %s 字段 %s 与 %s 生成同名 TS 属性 %s", st.Name, field.Name, owner, tsName)
			}
			tsOwners[tsName] = field.Name
		}
	}
	return nil
}

func checkEnumMemberNames(enums []IREnum) error {
	for _, enum := range enums {
		owners := make(map[string]string, len(enum.Members))
		for _, member := range enum.Members {
			goName := PascalCase(member.Name)
			if owner, ok := owners[goName]; ok {
				return fmt.Errorf("枚举 %s 成员 %s 与 %s 生成同名成员 %s", enum.Name, member.Name, owner, goName)
			}
			owners[goName] = member.Name
		}
	}
	return nil
}

// tsProtectedFields 是 TS struct 实例上由 runtime 挂载的方法名.
// 它们不是模块导出符号, 但生成的 interface 会 `extends Serializable, Deserializable`,
// 因此同名字段会触发 TS2430.
var tsProtectedFields = map[string]bool{
	"set": true,
	"get": true,
}

// goRuntimeIdents 解析 Go runtime 模板, 返回全部包级顶层标识符.
// 包级类型/函数/常量/变量与生成物处于同一个 package, 重名即编译失败.
func goRuntimeIdents() map[string]struct{} {
	goRuntimeIdentsOnce.Do(func() {
		idents := make(map[string]struct{})
		fset := token.NewFileSet()
		// runtime 模板本身就是完整的 Go 文件 (含 package / import), 因此直接解析.
		// 只做语法解析, 不解析 import, 因此不依赖外部包是否可用.
		file, err := parser.ParseFile(fset, "runtime.go", renderGoRuntimeSource(), 0)
		if err != nil {
			// 模板本身应当始终可解析; 解析失败说明模板被改坏了, 保留空集合交由后续类型检查兜底.
			goRuntimeIdentsCache = idents
			return
		}
		if file.Scope != nil {
			for name := range file.Scope.Objects {
				idents[name] = struct{}{}
			}
		}
		// 方法名挂在类型上, 不占包级作用域, 无需收集.
		goRuntimeIdentsCache = idents
	})
	return goRuntimeIdentsCache
}

// tsRuntimeExports 解析 TS runtime 模板, 返回全部 `export` 的顶层名字.
// `_.ts` 会用 `export *` 把它们与生成物一起再导出, 重名会静默互相覆盖 (TS2308).
func tsRuntimeExports() map[string]struct{} {
	tsRuntimeExportsOnce.Do(func() {
		names := make(map[string]struct{})
		for _, src := range tsRuntimeSources() {
			for _, match := range tsExportPattern.FindAllStringSubmatch(src, -1) {
				names[match[1]] = struct{}{}
			}
		}
		tsRuntimeExportsCache = names
	})
	return tsRuntimeExportsCache
}

var tsExportPattern = regexp.MustCompile(`(?m)^export\s+(?:declare\s+)?(?:abstract\s+)?(?:const|let|var|interface|type|class|function|enum)\s+([A-Za-z_$][\w$]*)`)

func tsRuntimeSources() []string {
	return []string{
		tsRuntimeCoreSource,
		tsRuntimeBaseSource,
		tsRuntimeHeaderSource,
		tsRuntimeTextSource,
		tsRuntimeBinSource,
		tsRuntimeListSource,
		tsRuntimeMapSource,
		tsRuntimeMetaSource,
		tsRuntimeEnumSource,
		tsRuntimeStructSource,
	}
}

var (
	goRuntimeIdentsOnce   sync.Once
	goRuntimeIdentsCache  map[string]struct{}
	tsRuntimeExportsOnce  sync.Once
	tsRuntimeExportsCache map[string]struct{}
)
