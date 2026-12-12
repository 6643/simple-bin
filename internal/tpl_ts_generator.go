package internal

type TsGenerator struct {
	Config Config
}

func NewTsGenerator(cfg Config) *TsGenerator {
	return &TsGenerator{Config: cfg}
}

func (g *TsGenerator) getTsType(t TplType) string {
	if t.Nullable {
		t.Nullable = false
		return g.getTsType(t) + " | null"
	}
	if t.Kind == TplKindList || t.IsList {
		if t.Kind == TplKindList && t.Element != nil {
			elementType := g.getTsType(*t.Element)
			if t.Element.Nullable {
				elementType = "(" + elementType + ")"
			}
			return elementType + "[]"
		}
		if t.Kind == TplKindList {
			return "any[]"
		}
		t.IsList = false
		return g.getTsType(t) + "[]"
	}
	if t.Kind == TplKindMap {
		if t.Key == nil || t.Value == nil {
			return "Map<any, any>"
		}
		return "Map<" + g.getTsType(*t.Key) + ", " + g.getTsType(*t.Value) + ">"
	}
	switch t.Name {
	case "i8", "u8", "i16", "u16", "i32", "u32", "f32", "f64":
		return "number"
	case "i64", "u64":
		return "bigint"
	case "bool":
		return "boolean"
	case "text":
		return "string"
	case "bin":
		return "Uint8Array"
	}
	return PascalCase(t.Name)
}

func (g *TsGenerator) getTsLogicType(t TplType) string {
	if t.Name == "nil" {
		return "void"
	}
	return g.getTsType(t)
}

func (g *TsGenerator) getTsValue(name string) string {
	switch name {
	case "text":
		return `""`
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
