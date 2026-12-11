package internal

import "fmt"

func (g *TsGenerator) structFieldType(t TplType) string {
	base := g.tsQualifiedType(t)
	if t.Kind == TplKindStruct {
		return base + " | null"
	}
	return base
}

func (g *TsGenerator) tsQualifiedType(t TplType) string {
	if t.Kind == TplKindList {
		if t.Element == nil {
			return "any[]"
		}
		return g.tsQualifiedType(*t.Element) + "[]"
	}
	if t.Kind == TplKindMap {
		if t.Key == nil || t.Value == nil {
			return "Map<any, any>"
		}
		return "Map<" + g.tsQualifiedType(*t.Key) + ", " + g.tsQualifiedType(*t.Value) + ">"
	}
	base := g.getTsType(t)
	return base
}

func (g *TsGenerator) structDefaultValue(t TplType) string {
	if t.Kind == TplKindMap {
		return "new Map()"
	}
	if isTplList(t) {
		return "[]"
	}
	switch t.Kind {
	case TplKindBase:
		return g.getTsValue(t.Name)
	case TplKindEnum:
		return fmt.Sprintf("Default%s()", PascalCase(t.Name))
	default:
		return "null"
	}
}

func (g *TsGenerator) tsFieldMetaExpr(structName string, field TplStructField) string {
	key := CamelCase(field.Name)
	label := PascalCase(field.Name)
	t := field.Type
	if t.Kind == TplKindMap {
		return fmt.Sprintf("rm.mapField<%s, %s, %s>(%q, %q, %s, %s, %s, %s, %s, %s, %s)", structName, g.tsQualifiedType(*t.Key), g.tsQualifiedType(*t.Value), key, label,
			g.tsMapSizeCallback(*t.Key), g.tsMapValueSizeCallback(*t.Value), g.tsMapSetCallback(*t.Value), g.tsMapGetCallback(*t.Key), g.tsMapGetCallback(*t.Value), g.tsMapKeyEqCallback(*t.Key), g.tsMapEqCallback(*t.Value))
	}
	elem := tplElement(t)
	typeName := PascalCase(elem.Name)
	tsType := g.getTsType(elem)

	switch {
	case t.Name == "bool" && !isTplList(t):
		return fmt.Sprintf("rm.boolField<%s>(%q, %q)", structName, key, label)
	case t.Kind == TplKindBase && !isTplList(t) && t.Name == "text":
		return fmt.Sprintf("rm.textField<%s>(%q, %q)", structName, key, label)
	case t.Kind == TplKindBase && !isTplList(t) && t.Name == "bin":
		return fmt.Sprintf("rm.binField<%s>(%q, %q)", structName, key, label)
	case t.Kind == TplKindBase && !isTplList(t):
		return fmt.Sprintf("rm.scalarField<%s, %s>(%q, %q, %s, rt.%s, rt.%s, %s)", structName, tsType, key, label, g.primitiveDefault(t.Name), g.primitiveGetter(t.Name), g.primitiveSetter(t.Name), g.primitiveEq(t.Name))
	case t.Kind == TplKindEnum && !isTplList(t):
		return fmt.Sprintf("rm.enumField<%s, %s>(%q, %q, Default%s, Is%s, IsAssignable%s, Normalize%s)", structName, typeName, key, label, typeName, typeName, typeName, typeName)
	case t.Kind == TplKindStruct && !isTplList(t):
		return fmt.Sprintf("rm.structField<%s, %s>(%q, %q, isZero%s, read%s, set%s, validate%s, eq%s)", structName, typeName, key, label, typeName, typeName, typeName, typeName, typeName)
	case isTplList(t) && elem.Name == "bool":
		return fmt.Sprintf("rm.boolListField<%s>(%q, %q)", structName, key, label)
	case isTplList(t) && elem.Name == "text":
		return fmt.Sprintf("rm.textListField<%s>(%q, %q)", structName, key, label)
	case isTplList(t) && elem.Name == "bin":
		return fmt.Sprintf("rm.binListField<%s>(%q, %q)", structName, key, label)
	case isTplList(t) && elem.Kind == TplKindBase:
		return fmt.Sprintf("rm.zeroListField<%s, %s>(%q, %q, %s, rt.%s, rt.%s, %s)", structName, tsType, key, label, g.primitiveDefault(elem.Name), g.primitiveGetter(elem.Name), g.primitiveSetter(elem.Name), g.primitiveEq(elem.Name))
	case isTplList(t) && elem.Kind == TplKindEnum:
		return fmt.Sprintf("rm.defaultListField<%s, %s>(%q, %q, Default%s, get%sListBody, set%sListBody, (item) => IsAssignable%s(item as any) ? undefined : new Error(`非法枚举值: ${item as any}`), (item) => IsDefault%s(item as any), (left, right) => Normalize%s(left as any) === Normalize%s(right as any))", structName, typeName, key, label, typeName, typeName, typeName, typeName, typeName, typeName, typeName)
	case isTplList(t) && (elem.Kind == TplKindMap || elem.Kind == TplKindList):
		return fmt.Sprintf("rm.recursiveListField<%s, %s>(%q, %q, %s, %s, %s, %s)", structName, g.tsQualifiedType(elem), key, label, g.tsMapValueSizeCallback(elem), g.tsMapSetCallback(elem), g.tsMapGetCallback(elem), g.tsMapEqCallback(elem))
	default:
		return fmt.Sprintf("rm.defaultListField<%s, %s>(%q, %q, new%s, get%sListBody, set%sListBody, validate%s, isZero%s, eq%s)", structName, typeName, key, label, typeName, typeName, typeName, typeName, typeName, typeName)
	}
}

func (g *TsGenerator) bitmapDefaultFactory(t TplType) string {
	t = tplElement(t)
	switch t.Kind {
	case TplKindEnum:
		return fmt.Sprintf("() => _.Default%s()", PascalCase(t.Name))
	case TplKindStruct:
		return fmt.Sprintf("() => _.new%s()", PascalCase(t.Name))
	default:
		return fmt.Sprintf("() => %s", g.primitiveDefault(t.Name))
	}
}

func (g *TsGenerator) bitmapIsDefault(t TplType) string {
	t = tplElement(t)
	switch t.Kind {
	case TplKindEnum:
		return fmt.Sprintf("(item) => _.IsDefault%s(item as any)", PascalCase(t.Name))
	case TplKindStruct:
		return fmt.Sprintf("(item) => _.isZero%s(item)", PascalCase(t.Name))
	default:
		if t.Name == "i64" || t.Name == "u64" {
			return "(item) => item === 0n"
		}
		return "(item) => item === 0"
	}
}

func (g *TsGenerator) bitmapGetter(t TplType) string {
	t = tplElement(t)
	switch t.Kind {
	case TplKindEnum:
		return fmt.Sprintf("(buf) => { const [value, err] = rt.getU8(buf); if (err !== null) return [_.Default%s(), rt.errU(err)]; const item = value as _.%s; if (!_.Is%s(item)) return [_.Default%s(), new Error(`非法枚举值: ${item}`)]; return [item, undefined]; }", PascalCase(t.Name), PascalCase(t.Name), PascalCase(t.Name), PascalCase(t.Name))
	case TplKindStruct:
		return fmt.Sprintf("(buf) => _.read%s(buf)", PascalCase(t.Name))
	default:
		return fmt.Sprintf("(buf) => rt.resultU(...rt.%s(buf))", g.primitiveGetter(t.Name))
	}
}

func (g *TsGenerator) bitmapSetter(t TplType) string {
	t = tplElement(t)
	switch t.Kind {
	case TplKindEnum:
		return fmt.Sprintf("(buf, item) => { if (!_.Is%s(item as any)) return new Error(`非法枚举值: ${item}`); return rt.setU8(buf, item as any); }", PascalCase(t.Name))
	case TplKindStruct:
		return fmt.Sprintf("(buf, item) => _.set%s(buf, item)", PascalCase(t.Name))
	default:
		return fmt.Sprintf("(buf, item) => rt.errU(rt.%s(buf, item as any))", g.primitiveSetter(t.Name))
	}
}
