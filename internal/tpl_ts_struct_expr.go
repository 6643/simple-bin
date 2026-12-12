package internal

import "fmt"

func (g *TsGenerator) structFieldType(t TplType) string {
	return g.tsQualifiedType(t)
}

func (g *TsGenerator) tsQualifiedType(t TplType) string {
	nullable := t.Nullable
	if t.Kind == TplKindList {
		if t.Element == nil {
			return nullableType("any[]", nullable)
		}
		elementType := g.tsQualifiedType(*t.Element)
		if t.Element.Nullable {
			elementType = "(" + elementType + ")"
		}
		return nullableType(elementType+"[]", nullable)
	}
	if t.Kind == TplKindMap {
		if t.Key == nil || t.Value == nil {
			return nullableType("Map<any, any>", nullable)
		}
		return nullableType("Map<"+g.tsQualifiedType(*t.Key)+", "+g.tsQualifiedType(*t.Value)+">", nullable)
	}
	base := g.getTsType(t)
	return base
}

func nullableType(typeName string, nullable bool) string {
	if nullable {
		return typeName + " | null"
	}
	return typeName
}

func (g *TsGenerator) structDefaultValue(t TplType) string {
	if t.Nullable {
		return "null"
	}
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
	case TplKindStruct:
		return fmt.Sprintf("new%s()", PascalCase(t.Name))
	default:
		return "null"
	}
}

func (g *TsGenerator) tsFieldMetaExpr(structName string, field TplStructField) string {
	key := CamelCase(field.Name)
	label := PascalCase(field.Name)
	t := field.Type
	if t.Kind == TplKindMap {
		value := *t.Value
		nullableValue := needsNullBitmap(value)
		if nullableValue {
			value = nullablePlain(value)
		}
		nullableArg := "false"
		if nullableValue {
			nullableArg = "true"
		}
		return fmt.Sprintf("rm.mapField<%s, %s, %s>(%q, %q, %s, %s, %s, %s, %s, %s, %s, %s)", structName, g.tsQualifiedType(*t.Key), g.tsQualifiedType(*t.Value), key, label,
			g.tsMapSizeCallback(*t.Key), g.tsMapValueSizeCallback(value), g.tsMapSetCallback(value), g.tsMapGetCallback(*t.Key), g.tsMapGetCallback(value), g.tsMapKeyEqCallback(*t.Key), g.tsMapEqCallback(*t.Value), nullableArg)
	}
	elem := tplElement(t)
	elementType := elem
	nullableElement := needsNullBitmap(elem)
	elem.Nullable = false
	typeName := PascalCase(elem.Name)
	tsType := g.getTsType(elem)

	switch {
	case isTplList(t) && nullableElement:
		itemType := tsType + " | null"
		validate := "(item) => item === null ? undefined : " + g.tsNullableListValidateExpr(elem, "item")
		equal := "(left, right) => left === null ? right === null : right !== null && (" + g.tsMapEqExpr(nullablePlain(elem), "left", "right") + ")"
		return fmt.Sprintf("rm.defaultListField<%s, %s>(%q, %q, () => null, (buf, state) => rt.getNullableList<%s>(buf, state, %s), (buf, state, value) => rt.setNullableList<%s>(buf, state, value, %s), %s, (item) => item === null, %s)", structName, itemType, key, label, tsType, g.bitmapGetter(elem), tsType, g.bitmapSetter(elem), validate, equal)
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
		return fmt.Sprintf("rm.structField<%s, %s>(%q, %q, new%s, isZero%s, read%s, set%s, validate%s, eq%s)", structName, typeName, key, label, typeName, typeName, typeName, typeName, typeName, typeName)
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
		return fmt.Sprintf("rm.recursiveListField<%s, %s>(%q, %q, %s, %s, %s, %s)", structName, g.tsQualifiedType(elementType), key, label, g.tsMapValueSizeCallback(elementType), g.tsMapSetCallback(elementType), g.tsMapGetCallback(elementType), g.tsMapEqCallback(elementType))
	default:
		return fmt.Sprintf("rm.defaultListField<%s, %s>(%q, %q, new%s, get%sListBody, set%sListBody, validate%s, isZero%s, eq%s)", structName, typeName, key, label, typeName, typeName, typeName, typeName, typeName, typeName)
	}
}

func (g *TsGenerator) tsNullableListValidateExpr(t TplType, item string) string {
	if t.Kind == TplKindEnum {
		name := PascalCase(t.Name)
		return fmt.Sprintf("IsAssignable%s(%s as any) ? undefined : new Error(`非法枚举值: ${%s as any}`)", name, item, item)
	}
	if t.Kind == TplKindStruct {
		return fmt.Sprintf("validate%s(%s)", PascalCase(t.Name), item)
	}
	return "undefined"
}

func (g *TsGenerator) bitmapDefaultFactory(t TplType) string {
	t = tplElement(t)
	switch t.Kind {
	case TplKindEnum:
		return fmt.Sprintf("() => Default%s()", PascalCase(t.Name))
	case TplKindStruct:
		return fmt.Sprintf("() => new%s()", PascalCase(t.Name))
	default:
		return fmt.Sprintf("() => %s", g.primitiveDefault(t.Name))
	}
}

func (g *TsGenerator) bitmapIsDefault(t TplType) string {
	t = tplElement(t)
	switch t.Kind {
	case TplKindEnum:
		return fmt.Sprintf("(item) => IsDefault%s(item as any)", PascalCase(t.Name))
	case TplKindStruct:
		return fmt.Sprintf("(item) => isZero%s(item)", PascalCase(t.Name))
	default:
		if t.Name == "i64" || t.Name == "u64" {
			return "(item) => item === 0n"
		}
		return "(item) => item === 0"
	}
}

func (g *TsGenerator) bitmapGetter(t TplType) string {
	t = tplElement(t)
	if t.Name == "bool" {
		return "(buf) => { const [value, err] = rt.getU8(buf); if (err !== null) return [false, rt.errU(err)]; if (value > 1) return [false, new Error(`invalid bool: ${value}`)]; return [value !== 0, undefined]; }"
	}
	switch t.Kind {
	case TplKindEnum:
		return fmt.Sprintf("(buf) => { const [value, err] = rt.getU8(buf); if (err !== null) return [Default%s(), rt.errU(err)]; const item = value as %s; if (!Is%s(item)) return [Default%s(), new Error(`非法枚举值: ${item}`)]; return [item, undefined]; }", PascalCase(t.Name), PascalCase(t.Name), PascalCase(t.Name), PascalCase(t.Name))
	case TplKindStruct:
		return fmt.Sprintf("(buf) => read%s(buf)", PascalCase(t.Name))
	default:
		return fmt.Sprintf("(buf) => rt.resultU(...rt.%s(buf))", g.primitiveGetter(t.Name))
	}
}

func (g *TsGenerator) bitmapSetter(t TplType) string {
	t = tplElement(t)
	if t.Name == "bool" {
		return "(buf, item) => typeof item !== \"boolean\" ? new Error(\"value is not boolean\") : rt.setU8(buf, item ? 1 : 0)"
	}
	switch t.Kind {
	case TplKindEnum:
		return fmt.Sprintf("(buf, item) => { if (!Is%s(item as any)) return new Error(`非法枚举值: ${item}`); return rt.setU8(buf, item as any); }", PascalCase(t.Name))
	case TplKindStruct:
		return fmt.Sprintf("(buf, item) => set%s(buf, item)", PascalCase(t.Name))
	default:
		return fmt.Sprintf("(buf, item) => rt.errU(rt.%s(buf, item as any))", g.primitiveSetter(t.Name))
	}
}
