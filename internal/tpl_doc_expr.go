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
			return "[]"
		}
		return "[" + renderDocType(*t.Element) + "]"
	case TplKindMap:
		if t.Key == nil || t.Value == nil {
			return "map"
		}
		return "map[" + renderDocType(*t.Key) + "," + renderDocType(*t.Value) + "]"
	}
	if isTplList(t) {
		return "[" + t.Name + "]"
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

func renderTsExampleArgs(args []TplApiArg) string {
	parts := make([]string, 0, len(args))
	for _, arg := range args {
		parts = append(parts, renderTsExampleValue(arg.Type))
	}
	return strings.Join(parts, ", ")
}

func renderTsExampleValue(t TplType) string {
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
