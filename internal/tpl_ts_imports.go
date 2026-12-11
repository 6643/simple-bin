package internal

import (
	"fmt"
	"slices"
	"strings"
)

// structImportGroup 区分仅类型导入与值导入.
// TS 生成物中结构体类型是 `interface`, 在 node 的类型剥离下只能通过 `import type` 引入,
// 混在普通 `import { ... }` 里会导致运行期 ERR_MODULE_NOT_FOUND.
type structImportGroup struct {
	typeNames  map[string]map[string]struct{}
	valueNames map[string]map[string]struct{}
}

func newStructImportGroup() *structImportGroup {
	return &structImportGroup{
		typeNames:  map[string]map[string]struct{}{},
		valueNames: map[string]map[string]struct{}{},
	}
}

func putName(group map[string]map[string]struct{}, file string, name string) {
	if _, ok := group[file]; !ok {
		group[file] = map[string]struct{}{}
	}
	group[file][name] = struct{}{}
}

func (g *structImportGroup) addType(file string, name string) { putName(g.typeNames, file, name) }

func (g *structImportGroup) addValue(file string, name string) { putName(g.valueNames, file, name) }

func (g *structImportGroup) lines() []string {
	files := make([]string, 0, len(g.typeNames)+len(g.valueNames))
	seen := map[string]struct{}{}
	for file := range g.typeNames {
		if _, ok := seen[file]; ok {
			continue
		}
		seen[file] = struct{}{}
		files = append(files, file)
	}
	for file := range g.valueNames {
		if _, ok := seen[file]; ok {
			continue
		}
		seen[file] = struct{}{}
		files = append(files, file)
	}
	slices.Sort(files)

	lines := make([]string, 0, len(files)*2)
	for _, file := range files {
		if names, ok := g.typeNames[file]; ok {
			lines = append(lines, fmt.Sprintf("import type { %s } from %q", joinImportNames(names), file))
		}
		if names, ok := g.valueNames[file]; ok {
			lines = append(lines, fmt.Sprintf("import { %s } from %q", joinImportNames(names), file))
		}
	}
	return lines
}

func enumImportNames(typeName string) []string {
	return []string{
		typeName,
		"Default" + typeName,
		"Is" + typeName,
		"IsAssignable" + typeName,
		"IsDefault" + typeName,
		"Normalize" + typeName,
		"eq" + typeName + "Value",
		"get" + typeName + "ListBody",
		"set" + typeName + "ListBody",
	}
}

func structValueImportNames(typeName string) []string {
	return []string{
		"new" + typeName,
		"isZero" + typeName,
		"validate" + typeName,
		"read" + typeName,
		"set" + typeName,
		"eq" + typeName,
		"get" + typeName + "ListBody",
		"set" + typeName + "ListBody",
	}
}

func structFileName(typeName string) string {
	return "./struct_" + SnakeCase(typeName) + ".ts"
}

func (g *TsGenerator) tsStructImportLines(st TplStruct) []string {
	enumImports := map[string]struct{}{}
	structs := newStructImportGroup()

	for _, field := range st.Fields {
		var walk func(TplType)
		walk = func(t TplType) {
			if t.Kind == TplKindList {
				if t.Element != nil {
					walk(*t.Element)
				}
				return
			}
			if t.Kind == TplKindMap {
				if t.Key != nil {
					walk(*t.Key)
				}
				if t.Value != nil {
					walk(*t.Value)
				}
				return
			}
			typeName := PascalCase(t.Name)
			switch t.Kind {
			case TplKindEnum:
				for _, name := range enumImportNames(typeName) {
					enumImports[name] = struct{}{}
				}
			case TplKindStruct:
				if typeName == PascalCase(st.Name) {
					return
				}
				file := structFileName(t.Name)
				structs.addType(file, typeName)
				for _, name := range structValueImportNames(typeName) {
					structs.addValue(file, name)
				}
			}
		}
		walk(field.Type)
	}

	lines := make([]string, 0, 1+len(structs.typeNames)+len(structs.valueNames))
	if len(enumImports) > 0 {
		lines = append(lines, fmt.Sprintf("import { %s } from \"./enum.ts\"", joinImportNames(enumImports)))
	}
	return append(lines, structs.lines()...)
}

func (g *TsGenerator) tsRpcImportLines(apis []TplApi) []string {
	enumImports := map[string]struct{}{}
	structs := newStructImportGroup()

	var visit func(TplType)
	visit = func(t TplType) {
		if t.Kind == TplKindList {
			if t.Element != nil {
				visit(*t.Element)
			}
			return
		}
		if t.Kind == TplKindMap {
			if t.Key != nil {
				visit(*t.Key)
			}
			if t.Value != nil {
				visit(*t.Value)
			}
			return
		}
		typeName := PascalCase(t.Name)
		switch t.Kind {
		case TplKindEnum:
			for _, name := range enumImportNames(typeName) {
				enumImports[name] = struct{}{}
			}
		case TplKindStruct:
			file := structFileName(t.Name)
			structs.addType(file, typeName)
			for _, name := range []string{"new" + typeName, "read" + typeName, "set" + typeName, "get" + typeName + "ListBody", "set" + typeName + "ListBody"} {
				structs.addValue(file, name)
			}
		}
	}
	for _, api := range apis {
		for _, arg := range api.Args {
			visit(arg.Type)
		}
		visit(api.Result)
	}

	lines := make([]string, 0, 1+len(structs.typeNames)+len(structs.valueNames))
	if len(enumImports) > 0 {
		lines = append(lines, fmt.Sprintf("import { %s } from \"./enum.ts\"", joinImportNames(enumImports)))
	}
	return append(lines, structs.lines()...)
}

func joinImportNames(values map[string]struct{}) string {
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	slices.Sort(names)
	return strings.Join(names, ", ")
}
