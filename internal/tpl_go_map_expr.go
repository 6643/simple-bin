package internal

import "fmt"

func (g *GoGenerator) goValueEqExpr(t TplType, left, right string) string {
	if needsNullBitmap(t) {
		plain := nullablePlain(t)
		leftValue := nullableListValueRef(t, left)
		rightValue := nullableListValueRef(t, right)
		return fmt.Sprintf("(%s == nil && %s == nil) || (%s != nil && %s != nil && %s)", left, right, left, right, g.goValueEqExpr(plain, leftValue, rightValue))
	}
	switch {
	case t.Kind == TplKindStruct:
		return fmt.Sprintf("%s(%s, %s)", g.structEqName(t.Name), left, right)
	case t.Kind == TplKindEnum:
		return fmt.Sprintf("%s(%s, %s)", g.enumEqValueName(PascalCase(t.Name)), left, right)
	case t.Name == "bin" && t.Kind == TplKindBase:
		return fmt.Sprintf("bytes.Equal(%s, %s)", left, right)
	case t.Name == "f32" && t.Kind == TplKindBase:
		return fmt.Sprintf("eqF32(%s, %s)", left, right)
	case t.Name == "f64" && t.Kind == TplKindBase:
		return fmt.Sprintf("eqF64(%s, %s)", left, right)
	case t.Kind == TplKindList && t.Element != nil:
		element := *t.Element
		return fmt.Sprintf("slices.EqualFunc(%s, %s, func(leftItem, rightItem %s) bool { return %s })", left, right, g.getGoType(element), g.goValueEqExpr(element, "leftItem", "rightItem"))
	case t.Kind == TplKindMap && t.Key != nil && t.Value != nil:
		equal := g.goValueEqExpr(*t.Value, "leftItem", "rightItem")
		keyEqual := g.goMapKeyEqExpr(*t.Key, "leftKey", "rightKey")
		return fmt.Sprintf("func() bool { if len(%s) != len(%s) { return false }; for leftKey, leftItem := range %s { matched := false; for rightKey, rightItem := range %s { if %s { if matched || !(%s) { return false }; matched = true } }; if !matched { return false } }; return true }()", left, right, left, right, keyEqual, equal)
	default:
		return fmt.Sprintf("%s == %s", left, right)
	}
}

func (g *GoGenerator) goMapKeyEqExpr(t TplType, left, right string) string {
	if t.Kind == TplKindEnum {
		return fmt.Sprintf("%s(%s) == %s(%s)", g.enumNormalizeName(PascalCase(t.Name)), left, g.enumNormalizeName(PascalCase(t.Name)), right)
	}
	return fmt.Sprintf("%s == %s", left, right)
}

func (g *GoGenerator) mapFieldSizeCallbacks(t TplType) (string, string) {
	key := *t.Key
	value := *t.Value
	keyType := g.getGoType(key)
	keyEncoder := g.mapKeyEncodeBody(key, "key")
	if needsNullBitmap(value) {
		plain := nullablePlain(value)
		valueSizer := g.mapValueSizeBody(plain, nullableListValueRef(value, "value"))
		return fmt.Sprintf("func(key %s) ([]byte, error) { var keyBuf bytes.Buffer; %s; return keyBuf.Bytes(), nil }", keyType, keyEncoder),
			fmt.Sprintf("func(value %s) (int, error) { if value == nil { return 0, nil }; %s }", g.getGoType(value), valueSizer)
	}
	valueSizer := g.mapValueSizeBody(value, "value")
	return fmt.Sprintf("func(key %s) ([]byte, error) { var keyBuf bytes.Buffer; %s; return keyBuf.Bytes(), nil }", keyType, keyEncoder),
		fmt.Sprintf("func(value %s) (int, error) { %s }", g.getGoType(value), valueSizer)
}

func (g *GoGenerator) mapKeyEncodeBody(t TplType, ref string) string {
	if t.Kind == TplKindEnum {
		name := PascalCase(t.Name)
		return fmt.Sprintf("if !%s(%s) { return nil, fmt.Errorf(\"非法枚举值: %%d\", %s) }; if err := SetU8(&keyBuf, uint8(%s(%s))); err != nil { return nil, err }", g.enumIsAssignableName(name), ref, ref, g.enumNormalizeName(name), ref)
	}
	switch t.Name {
	case "text":
		return fmt.Sprintf("if err := SetText(&keyBuf, %s); err != nil { return nil, err }", ref)
	case "bool":
		return fmt.Sprintf("var encoded uint8; if %s { encoded = 1 }; if err := SetU8(&keyBuf, encoded); err != nil { return nil, err }", ref)
	default:
		return fmt.Sprintf("if err := %s(&keyBuf, %s); err != nil { return nil, err }", g.primitiveSetter(t.Name), ref)
	}
}

func (g *GoGenerator) mapFieldSetCallbacks(t TplType) (string, string) {
	key, _ := g.mapFieldSizeCallbacks(t)
	value := *t.Value
	if needsNullBitmap(value) {
		value = nullablePlain(value)
		return key, fmt.Sprintf("func(valueBuf *bytes.Buffer, value %s) error { %s }", g.getGoType(*t.Value), g.mapSetBody(value, "valueBuf", nullableListValueRef(*t.Value, "value")))
	}
	return key, fmt.Sprintf("func(valueBuf *bytes.Buffer, value %s) error { %s }", g.getGoType(value), g.mapSetBody(value, "valueBuf", "value"))
}

func (g *GoGenerator) mapSetBody(t TplType, buf, ref string) string {
	if t.Kind == TplKindMap && t.Key != nil && t.Value != nil {
		key, value := g.mapFieldSetCallbacks(t)
		setBody := "SetMapBody"
		args := fmt.Sprintf("%s, %s, %s, %s", buf, ref, key, value)
		if needsNullBitmap(*t.Value) {
			setBody = "SetNullableMapBody"
			args = fmt.Sprintf("%s, %s, %s, func(value %s) bool { return value == nil }, %s", buf, ref, key, g.getGoType(*t.Value), value)
		}
		return fmt.Sprintf("state, err := ListCountState(len(%s)); if err != nil { return err }; if err := SetU8(%s, state); err != nil { return err }; if state == 1 { return %s(%s) }; return nil", ref, buf, setBody, args)
	}
	if t.Kind == TplKindList && t.Element != nil {
		stateExpr := fmt.Sprintf("ListCountState(len(%s))", ref)
		if elem := *t.Element; elem.Kind == TplKindMap || elem.Kind == TplKindList {
			elemSet := g.mapSetBody(elem, "itemBuf", "item")
			return fmt.Sprintf("state, err := %s; if err != nil { return err }; if err := SetU8(%s, state); err != nil { return err }; if state == 0 { return nil }; if err := SetU8(%s, uint8(len(%s))); err != nil { return err }; return SetValueList(%s, %s, func(itemBuf *bytes.Buffer, item %s) error { %s })", stateExpr, buf, buf, ref, buf, ref, g.getGoType(elem), elemSet)
		}
		if tplElement(t).Kind == TplKindBase {
			elem := tplElement(t)
			var listCall string
			switch elem.Name {
			case "bool":
				listCall = fmt.Sprintf("SetBoolList(%s, state, %s)", buf, ref)
			case "text":
				listCall = fmt.Sprintf("SetTextList(%s, state, %s)", buf, ref)
			case "bin":
				listCall = fmt.Sprintf("SetBinList(%s, state, %s)", buf, ref)
			default:
				width, _ := goBaseEncodedWidth(elem.Name)
				listCall = fmt.Sprintf("SetZeroList(%s, state, %s, %d, %s)", buf, ref, width, g.primitiveSetter(elem.Name))
			}
			return fmt.Sprintf("state, err := %s; if err != nil { return err }; if err := SetU8(%s, state); err != nil { return err }; return %s", stateExpr, buf, listCall)
		}
		if elem := *t.Element; elem.Kind == TplKindStruct || elem.Kind == TplKindEnum {
			name := PascalCase(elem.Name)
			return fmt.Sprintf("state, err := %s; if err != nil { return err }; if err := SetU8(%s, state); err != nil { return err }; return set%sListBody(%s, state, %s)", stateExpr, buf, name, buf, ref)
		}
	}
	if t.Kind == TplKindStruct {
		return fmt.Sprintf("if %s == nil { %s = %s() }; return %s(%s, %s)", ref, ref, g.structDefaultName(PascalCase(t.Name)), g.structSetName(t.Name), buf, ref)
	}
	if t.Kind == TplKindEnum {
		name := PascalCase(t.Name)
		return fmt.Sprintf("if !%s(%s) { return fmt.Errorf(\"非法枚举值: %%d\", %s) }; return SetU8(%s, uint8(%s(%s)))", g.enumIsAssignableName(name), ref, ref, buf, g.enumNormalizeName(name), ref)
	}
	switch t.Name {
	case "text":
		return fmt.Sprintf("return SetText(%s, %s)", buf, ref)
	case "bin":
		return fmt.Sprintf("return SetBin(%s, %s)", buf, ref)
	case "bool":
		return fmt.Sprintf("var encoded uint8; if %s { encoded = 1 }; return SetU8(%s, encoded)", ref, buf)
	default:
		return fmt.Sprintf("return %s(%s, %s)", g.primitiveSetter(t.Name), buf, ref)
	}
}

func (g *GoGenerator) mapFieldGetCallbacks(t TplType) (string, string) {
	key := *t.Key
	value := *t.Value
	keyExpr := g.mapGetBody(key, "keyBuf")
	valueExpr := g.mapGetBody(value, "valueBuf")
	if needsNullBitmap(value) {
		valueExpr = g.nullableListGoGetBody(nullablePlain(value), "valueBuf")
	}
	return fmt.Sprintf("func(keyBuf *bytes.Buffer) (%s, error) { %s }", g.getGoType(key), keyExpr),
		fmt.Sprintf("func(valueBuf *bytes.Buffer) (%s, error) { %s }", g.getGoType(value), valueExpr)
}

func (g *GoGenerator) mapGetBody(t TplType, buf string) string {
	if t.Kind == TplKindMap && t.Key != nil && t.Value != nil {
		key, value := g.mapFieldGetCallbacks(t)
		getBody := "GetMapBody"
		if needsNullBitmap(*t.Value) {
			getBody = "GetNullableMapBody"
		}
		getArgs := key + ", " + value
		if needsNullBitmap(*t.Value) {
			getArgs += fmt.Sprintf(", func() %s { return nil }", g.getGoType(*t.Value))
		}
		return fmt.Sprintf("state, err := GetU8(%s); if err != nil { return nil, err }; if state == 0 { return nil, nil }; if state != 1 { return nil, fmt.Errorf(\"invalid map state: %%d\", state) }; count, err := GetU8(%s); if err != nil { return nil, err }; if count == 0 { return nil, fmt.Errorf(\"non-empty map has zero count\") }; return %s(%s, int(count), %s)", buf, buf, getBody, buf, getArgs)
	}
	if t.Kind == TplKindList && t.Element != nil {
		if elem := *t.Element; elem.Kind == TplKindMap || elem.Kind == TplKindList {
			elemGet := g.mapGetBody(elem, "itemBuf")
			return fmt.Sprintf("state, err := GetU8(%s); if err != nil { return nil, err }; if state == 0 { return []%s{}, nil }; if state != 1 { return nil, fmt.Errorf(\"invalid list state: %%d\", state) }; count, err := GetU8(%s); if err != nil { return nil, err }; if count == 0 { return nil, fmt.Errorf(\"non-empty list has zero count\") }; return GetValueList(%s, int(count), func(itemBuf *bytes.Buffer) (%s, error) { %s })", buf, g.getGoType(elem), buf, buf, g.getGoType(elem), elemGet)
		}
		if elem := *t.Element; elem.Kind == TplKindBase {
			return fmt.Sprintf("state, err := GetU8(%s); if err != nil { return nil, err }; return %s", buf, g.directListGetExpr(elem, "state", buf))
		}
		if elem := *t.Element; elem.Kind == TplKindStruct || elem.Kind == TplKindEnum {
			return fmt.Sprintf("state, err := GetU8(%s); if err != nil { return nil, err }; return get%sListBody(%s, state)", buf, PascalCase(elem.Name), buf)
		}
	}
	if t.Kind == TplKindStruct {
		return fmt.Sprintf("return %s(%s)", g.structReadName(t.Name), buf)
	}
	if t.Kind == TplKindEnum {
		name := PascalCase(t.Name)
		return fmt.Sprintf("value, err := GetU8(%s); if err != nil { return 0, err }; item := %s(value); if !%s(item) { return 0, fmt.Errorf(\"非法枚举值: %%d\", item) }; return item, nil", buf, name, g.enumIsName(name))
	}
	switch t.Name {
	case "text":
		return fmt.Sprintf("return GetText(%s)", buf)
	case "bin":
		return fmt.Sprintf("return GetBin(%s)", buf)
	case "bool":
		return fmt.Sprintf("value, err := GetU8(%s); if err != nil { return false, err }; if value > 1 { return false, fmt.Errorf(\"invalid bool: %%d\", value) }; return value != 0, nil", buf)
	default:
		_, getter := g.primitiveGetter(t.Name)
		return fmt.Sprintf("return %s(%s)", getter, buf)
	}
}

func (g *GoGenerator) mapValueSizeBody(t TplType, ref string) string {
	if t.Kind == TplKindMap && t.Key != nil && t.Value != nil {
		key, value := g.mapFieldSizeCallbacks(t)
		sizeBody := "SizeMapBody"
		if needsNullBitmap(*t.Value) {
			sizeBody = "SizeNullableMapBody"
		}
		args := ref + ", " + key + ", " + value
		if needsNullBitmap(*t.Value) {
			args = ref + ", " + key + ", func(value " + g.getGoType(*t.Value) + ") bool { return value == nil }, " + value
		}
		return fmt.Sprintf("state, err := ListCountState(len(%s)); if err != nil { return 0, err }; if state == 0 { return 1, nil }; size, err := %s(%s); return 1 + size, err", ref, sizeBody, args)
	}
	if t.Kind == TplKindList && t.Element != nil {
		elem := *t.Element
		if elem.Kind == TplKindMap || elem.Kind == TplKindList {
			elemSize := g.mapValueSizeBody(elem, "item")
			return fmt.Sprintf("state, err := ListCountState(len(%s)); if err != nil { return 0, err }; if state == 0 { return 1, nil }; size, err := SizeValueList(%s, func(item %s) (int, error) { %s }); return 2 + size, err", ref, ref, g.getGoType(elem), elemSize)
		}
		return fmt.Sprintf("size, err := %s; return 1 + size, err", g.listSizeExpr(t, ref))
	}
	if t.Kind == TplKindStruct {
		return fmt.Sprintf("if %s == nil { return %s(%s()) }; return %s(%s)", ref, g.structSizeName(t.Name), g.structDefaultName(PascalCase(t.Name)), g.structSizeName(t.Name), ref)
	}
	if t.Kind == TplKindEnum {
		name := PascalCase(t.Name)
		return fmt.Sprintf("if !%s(%s) { return 0, fmt.Errorf(\"非法枚举值: %%d\", %s) }; return 1, nil", g.enumIsAssignableName(name), ref, ref)
	}
	switch t.Name {
	case "text":
		return fmt.Sprintf("return SizeText(%s)", ref)
	case "bin":
		return fmt.Sprintf("return SizeBin(%s)", ref)
	case "bool":
		return "return 1, nil"
	default:
		if width, ok := goBaseEncodedWidth(t.Name); ok {
			return fmt.Sprintf("return %d, nil", width)
		}
		return "return 0, nil"
	}
}
