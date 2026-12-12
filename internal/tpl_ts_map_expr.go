package internal

import "fmt"

func (g *TsGenerator) tsMapSizeCallback(t TplType) string {
	return fmt.Sprintf("(value) => { const buf = new rt.Buffer(); const err = %s; return [buf.bytes, err] }", g.tsMapSetValue(t, "buf", "value"))
}

func (g *TsGenerator) tsMapSetCallback(t TplType) string {
	if needsNullBitmap(t) {
		t.Nullable = false
		return fmt.Sprintf("(buf, value) => { const err = %s; return err === null ? undefined : err }", g.tsMapSetValue(t, "buf", "value"))
	}
	return fmt.Sprintf("(buf, value) => { const err = %s; return err === null ? undefined : err }", g.tsMapSetValue(t, "buf", "value"))
}

func (g *TsGenerator) tsMapValueSizeCallback(t TplType) string {
	return fmt.Sprintf("(value) => { const buf = new rt.Buffer(); const err = %s; return [buf.writeOffset, err === null ? undefined : err] }", g.tsMapSetValue(t, "buf", "value"))
}

func (g *TsGenerator) tsMapGetCallback(t TplType) string {
	return fmt.Sprintf("(buf) => { const [value, err] = %s; return [value, err === null ? undefined : err] }", g.tsMapGetValue(t, "buf"))
}

func (g *TsGenerator) tsMapEqCallback(t TplType) string {
	return fmt.Sprintf("(left, right) => %s", g.tsMapEqExpr(t, "left", "right"))
}

func (g *TsGenerator) tsMapKeyEqCallback(t TplType) string {
	return fmt.Sprintf("(left, right) => %s", g.tsMapKeyEqExpr(t, "left", "right"))
}

func (g *TsGenerator) tsMapKeyEqExpr(t TplType, left, right string) string {
	if t.Kind == TplKindEnum {
		return fmt.Sprintf("eq%sValue(%s as any, %s as any)", PascalCase(t.Name), left, right)
	}
	return fmt.Sprintf("%s === %s", left, right)
}

func (g *TsGenerator) tsMapEqExpr(t TplType, left, right string) string {
	if t.Nullable && !needsNullBitmap(t) {
		plain := nullablePlain(t)
		var empty string
		switch {
		case t.Kind == TplKindList:
			empty = "[]"
		case t.Kind == TplKindMap:
			empty = "new Map()"
		case t.Name == "text":
			empty = "\"\""
		case t.Name == "bin":
			empty = "new Uint8Array()"
		}
		if empty != "" {
			return g.tsMapEqExpr(plain, "("+left+" ?? "+empty+")", "("+right+" ?? "+empty+")")
		}
	}
	switch {
	case t.Kind == TplKindMap && t.Key != nil && t.Value != nil:
		keyEq := g.tsMapKeyEqExpr(*t.Key, "key", "rightKey")
		valueEq := g.tsMapEqExpr(*t.Value, "value", "rightValue")
		return fmt.Sprintf("%s instanceof Map && %s instanceof Map && %s.size === %s.size && Array.from(%s).every(([key, value]) => Array.from(%s).filter(([rightKey]) => %s).length === 1 && Array.from(%s).some(([rightKey, rightValue]) => %s && (%s)))", left, right, left, right, left, right, keyEq, right, keyEq, valueEq)
	case isTplList(t):
		element := tplElement(t)
		itemEq := g.tsMapEqExpr(element, "leftItem", "rightItem")
		return fmt.Sprintf("rt.isArrayValue(%s) && rt.isArrayValue(%s) && rt.eqList(%s as any[], %s as any[], (leftItem, rightItem) => %s)", left, right, left, right, itemEq)
	case t.Kind == TplKindEnum:
		return fmt.Sprintf("eq%sValue(%s as any, %s as any)", PascalCase(t.Name), left, right)
	case t.Kind == TplKindStruct:
		return fmt.Sprintf("eq%s(%s as any, %s as any)", PascalCase(t.Name), left, right)
	case t.Kind == TplKindBase:
		return fmt.Sprintf("%s(%s as any, %s as any)", g.primitiveEq(t.Name), left, right)
	default:
		return "false"
	}
}

func (g *TsGenerator) tsMapSetValue(t TplType, buf, value string) string {
	if t.Nullable && !needsNullBitmap(t) {
		plain := t
		plain.Nullable = false
		var empty string
		switch {
		case t.Kind == TplKindList:
			empty = "[]"
		case t.Kind == TplKindMap:
			empty = "new Map()"
		case t.Name == "text":
			empty = "\"\""
		case t.Name == "bin":
			empty = "new Uint8Array()"
		}
		if empty != "" {
			return g.tsMapSetValue(plain, buf, "("+value+" ?? "+empty+")")
		}
	}
	switch {
	case t.Kind == TplKindMap && t.Key != nil && t.Value != nil:
		body := "setMapBody"
		setValue := g.tsMapSetCallback(*t.Value)
		if needsNullBitmap(*t.Value) {
			body = "setNullableMapBody"
			setValue = g.tsMapSetCallback(nullablePlain(*t.Value))
		}
		return fmt.Sprintf("(() => { if (!(%s instanceof Map)) return new Error(\"value is not Map\"); const [state, err] = rt.listCountState(%s.size); if (err !== null) return rt.errU(err); const err0 = rt.setU8(%s, state); if (err0 !== null || state === rt.StateZero) return rt.errU(err0); return rt.%s(%s, %s, %s, %s) })()", value, value, buf, body, buf, value, g.tsMapSizeCallback(*t.Key), setValue)
	case t.Kind == TplKindList && t.Element != nil:
		arrayGuard := fmt.Sprintf("if (!rt.isArrayValue(%s)) return new Error(\"value is not array\"); ", value)
		if t.Element.Kind == TplKindMap || t.Element.Kind == TplKindList {
			return fmt.Sprintf("(() => { %sconst [state, err] = rt.listCountState(%s.length); if (err !== null) return rt.errU(err); const err0 = rt.setU8(%s, state); if (err0 !== null || state === rt.StateZero) return rt.errU(err0); const err1 = rt.setU8(%s, %s.length); if (err1 !== null) return rt.errU(err1); for (let i = 0; i < %s.length; i++) { const itemErr = %s; if (itemErr !== undefined) return new Error(`[${i}]: ${itemErr.message}`); } return undefined })()", arrayGuard, value, buf, buf, value, value, g.tsMapSetValue(*t.Element, buf, fmt.Sprintf("%s[i]", value)))
		}
		return fmt.Sprintf("(() => { %sconst [state, err] = rt.listCountState(%s.length); if (err !== null) return rt.errU(err); const err0 = rt.setU8(%s, state); if (err0 !== null) return rt.errU(err0); const err1 = %s; return err1 === null ? undefined : err1 })()", arrayGuard, value, buf, g.tsDirectListSetExpr(t, value, "state", buf))
	case t.Kind == TplKindEnum:
		name := PascalCase(t.Name)
		return fmt.Sprintf("!IsAssignable%s(%s as any) ? new Error(`非法枚举值: ${%s as any}`) : rt.errU(rt.setU8(%s, Normalize%s(%s as any) as any))", name, value, value, buf, name, value)
	case t.Kind == TplKindStruct:
		return fmt.Sprintf("set%s(%s, %s ?? new%s())", PascalCase(t.Name), buf, value, PascalCase(t.Name))
	case t.Name == "text":
		return fmt.Sprintf("rt.errU(rt.setText(%s, %s))", buf, value)
	case t.Name == "bin":
		return fmt.Sprintf("rt.errU(rt.setBin(%s, %s))", buf, value)
	case t.Name == "bool":
		return fmt.Sprintf("typeof %s !== \"boolean\" ? new Error(\"value is not boolean\") : rt.errU(rt.setU8(%s, %s ? 1 : 0))", value, buf, value)
	default:
		return fmt.Sprintf("rt.errU(rt.%s(%s, %s as any))", g.primitiveSetter(t.Name), buf, value)
	}
}

func (g *TsGenerator) tsMapGetValue(t TplType, buf string) string {
	switch {
	case t.Kind == TplKindMap && t.Key != nil && t.Value != nil:
		body := "getMapBody"
		getValue := g.tsMapGetCallback(*t.Value)
		if needsNullBitmap(*t.Value) {
			body = "getNullableMapBody"
			getValue = g.tsMapGetCallback(nullablePlain(*t.Value))
		}
		return fmt.Sprintf("(() => { const [state, err] = rt.getU8(%s); if (err !== null) return [new Map(), rt.errU(err)]; const [count, countErr] = rt.getMapCount(%s, state); if (countErr !== undefined) return [new Map(), countErr]; return count === 0 ? [new Map(), undefined] : rt.%s(%s, count, %s, %s) })()", buf, buf, body, buf, g.tsMapGetCallback(*t.Key), getValue)
	case t.Kind == TplKindList && t.Element != nil:
		if t.Element.Kind == TplKindMap || t.Element.Kind == TplKindList {
			return fmt.Sprintf("(() => { const [state, stateErr] = rt.getU8(%s); if (stateErr !== null) return [[], rt.errU(stateErr)]; const [count, err] = rt.getListCount(%s, state); if (err !== null) return [[], rt.errU(err)]; const values: any[] = new Array(count); for (let i = 0; i < count; i++) { const [item, itemErr] = %s; if (itemErr !== undefined) return [[], new Error(`[${i}]: ${itemErr.message}`)]; values[i] = item; } return [values, undefined] })()", buf, buf, g.tsMapGetValue(*t.Element, buf))
		}
		return fmt.Sprintf("(() => { const [state, err] = rt.getU8(%s); if (err !== null) return [[], rt.errU(err)]; const [values, listErr] = %s; return [values, listErr === null ? undefined : listErr] })()", buf, g.tsDirectListGetExpr(t, "state", buf))
	case t.Kind == TplKindEnum:
		name := PascalCase(t.Name)
		return fmt.Sprintf("(() => { const [raw, err] = rt.getU8(%s); if (err !== null) return [Default%s(), rt.errU(err)]; const value = raw as %s; return Is%s(value) ? [value, undefined] : [Default%s(), new Error(`非法枚举值: ${value}`)] })()", buf, name, name, name, name)
	case t.Kind == TplKindStruct:
		return fmt.Sprintf("read%s(%s)", PascalCase(t.Name), buf)
	case t.Name == "text":
		return fmt.Sprintf("rt.resultU(...rt.getText(%s))", buf)
	case t.Name == "bin":
		return fmt.Sprintf("rt.resultU(...rt.getBin(%s))", buf)
	case t.Name == "bool":
		return fmt.Sprintf("(() => { const [value, err] = rt.getU8(%s); if (err !== null) return [false, rt.errU(err)]; return value <= 1 ? [value !== 0, undefined] : [false, new Error(`invalid bool: ${value}`)] })()", buf)
	default:
		return fmt.Sprintf("rt.resultU(...rt.%s(%s))", g.primitiveGetter(t.Name), buf)
	}
}
