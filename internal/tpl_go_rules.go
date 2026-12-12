package internal

import (
	"fmt"
	"strings"
)

func (g *GoGenerator) getGoLogicType(t TplType) string {
	if t.Name == "nil" {
		return ""
	}
	return g.getGoType(t)
}

func (g *GoGenerator) getGoType(t TplType) string {
	if t.Name == "nil" {
		return ""
	}
	if t.Nullable {
		t.Nullable = false
		valueType := g.getGoType(t)
		switch t.Kind {
		case TplKindBase:
			if t.Name == "bin" || t.Name == "text" {
				return valueType
			}
			return "*" + valueType
		case TplKindEnum:
			return "*" + valueType
		default:
			return valueType
		}
	}
	if t.Kind == TplKindList || t.IsList {
		if t.Kind == TplKindList && t.Element != nil {
			return "[]" + g.getGoType(*t.Element)
		}
		if t.Kind == TplKindList {
			return "[]any"
		}
		t.IsList = false
		return "[]" + g.getGoType(t)
	}
	if t.Kind == TplKindMap {
		if t.Key == nil || t.Value == nil {
			return "map[any]any"
		}
		return "map[" + g.getGoType(*t.Key) + "]" + g.getGoType(*t.Value)
	}

	switch t.Name {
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
	case "bool":
		return "bool"
	case "text":
		return "string"
	case "bin":
		return "[]byte"
	}

	if t.Kind == TplKindStruct {
		return "*" + PascalCase(t.Name)
	}
	return PascalCase(t.Name)
}

func (g *GoGenerator) getGoValue(name string) string {
	switch name {
	case "text":
		return "\"\""
	case "bin", "nil":
		return "nil"
	case "bool":
		return "false"
	case "f32", "f64":
		return "0.0"
	default:
		return "0"
	}
}

func (g *GoGenerator) getGoTag(field TplStructField) string {
	if g.Config.GoTag == "" {
		return ""
	}

	val := field.Tag
	if val == "" {
		val = SnakeCase(field.Name)
	}

	parts := strings.Split(g.Config.GoTag, ",")
	list := make([]string, 0, len(parts))
	for _, k := range parts {
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		list = append(list, fmt.Sprintf("%s:\"%s\"", key, val))
	}
	if len(list) == 0 {
		return ""
	}
	return "`" + strings.Join(list, " ") + "`"
}
