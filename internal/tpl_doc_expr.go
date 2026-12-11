package internal

import (
	"fmt"
	"strings"
)

func renderDocArgs(args []TplApiArg) string {
	parts := make([]string, 0, len(args))
	for _, arg := range args {
		typeName := renderDocType(arg.Type)
		parts = append(parts, fmt.Sprintf("%s %s<br>", arg.Name, typeName))
	}
	return strings.Join(parts, "")
}

func renderDocReturn(result TplType) string {
	if result.Name == "nil" {
		return "Void"
	}
	return renderDocType(result)
}

func renderDocType(t TplType) string {
	switch t.Kind {
	case TplKindList:
		if t.Element == nil {
			return "list<any>"
		}
		return "list<" + renderDocType(*t.Element) + ">"
	case TplKindMap:
		if t.Key == nil || t.Value == nil {
			return "map<any,any>"
		}
		return "map<" + renderDocType(*t.Key) + "," + renderDocType(*t.Value) + ">"
	}
	if isTplList(t) {
		return "list<" + t.Name + ">"
	}
	return t.Name
}

func renderGoExampleArgs(args []TplApiArg) string {
	parts := make([]string, 0, len(args))
	for _, arg := range args {
		parts = append(parts, renderGoExampleValue(arg.Type))
	}
	if len(parts) == 0 {
		return ""
	}
	return ", " + strings.Join(parts, ", ")
}

func renderGoExampleValue(t TplType) string {
	if t.Kind == TplKindMap {
		return gMapType(t) + "(nil)"
	}
	if isTplList(t) || t.Kind == TplKindStruct {
		return "nil"
	}
	switch t.Name {
	case "text":
		return "\"\""
	case "bin":
		return "nil"
	case "bool":
		return "false"
	case "i64", "u64":
		return "0"
	default:
		return "0"
	}
}

func gMapType(t TplType) string {
	if t.Key == nil || t.Value == nil {
		return "map[any]any"
	}
	return "map[" + goDocType(*t.Key) + "]" + goDocType(*t.Value)
}

func goDocType(t TplType) string {
	if t.Kind == TplKindList {
		if t.Element == nil {
			return "[]any"
		}
		return "[]" + goDocType(*t.Element)
	}
	if t.Kind == TplKindMap {
		return gMapType(t)
	}
	if t.Kind == TplKindStruct {
		return "*" + PascalCase(t.Name)
	}
	if t.Kind == TplKindEnum {
		return PascalCase(t.Name)
	}
	return goBaseType(t.Name)
}

func goBaseType(name string) string {
	switch name {
	case "text":
		return "string"
	case "bin":
		return "[]byte"
	case "i8":
		return "int8"
	case "u8":
		return "uint8"
	case "i16":
		return "int16"
	case "u16":
		return "uint16"
	case "i32":
		return "int32"
	case "u32":
		return "uint32"
	case "i64":
		return "int64"
	case "u64":
		return "uint64"
	case "f32":
		return "float32"
	case "f64":
		return "float64"
	default:
		return name
	}
}

func renderTsExampleArgs(args []TplApiArg) string {
	parts := make([]string, 0, len(args))
	for _, arg := range args {
		parts = append(parts, renderTsExampleValue(arg.Type))
	}
	return strings.Join(parts, ", ")
}

func renderTsExampleValue(t TplType) string {
	if t.Kind == TplKindMap {
		return "new Map()"
	}
	if isTplList(t) {
		return "[]"
	}
	if t.Kind == TplKindStruct {
		return fmt.Sprintf("sb.new%s()", PascalCase(t.Name))
	}
	switch t.Name {
	case "text":
		return "\"\""
	case "bin":
		return "new Uint8Array(0)"
	case "bool":
		return "false"
	case "i64", "u64":
		return "0n"
	default:
		return "0"
	}
}
