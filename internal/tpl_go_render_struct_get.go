package internal

import "fmt"

func (g *GoGenerator) renderStructGet(w *sourceWriter, st TplStruct, structName, getFunc, resetFunc string, headerBits, nullableBitCount int, headerWidthsName string, headerFieldCount int) {
	w.Linef("func %s(buf *bytes.Buffer, s *%s) error {", getFunc, structName)
	w.Linef("\tif s == nil { return fmt.Errorf(\"Get%s: nil value\") }", structName)
	for _, field := range st.Fields {
		fieldName := PascalCase(field.Name)
		ref := "s." + fieldName
		switch {
		case field.Type.Kind == TplKindStruct && !isTplList(field.Type):
			w.Linef("\treuse%s := %s", fieldName, ref)
		case field.Type.Kind == TplKindBase && !isTplList(field.Type) && field.Type.Name == "bin":
			w.Linef("\treuse%s := %s", fieldName, ref)
		case isTplList(field.Type) && !g.isRecursiveValueList(field.Type) && !needsNullBitmap(tplElement(field.Type)):
			w.Linef("\treuse%s := %s", fieldName, ref)
		}
	}
	w.Linef("\t%s(s)", resetFunc)
	w.Linef("\tconst headerBits = %d", headerBits)
	w.Linef("\tconst nullableBitCount = %d", nullableBitCount)
	w.Line("\tnullableBytes := (nullableBitCount + 7) / 8")
	w.Line("\theaderSize := nullableBytes + HeaderSize(headerBits)")
	w.Linef("\tif buf.Len() < headerSize { return fmt.Errorf(\"Get%s header: %%d - %%d\", buf.Len(), headerSize) }", structName)
	w.Line("\theader := buf.Next(headerSize)")
	w.Linef("\tvar headerStates [%d]uint8", headerFieldCount)
	if nullableBitCount > 0 {
		w.Line("\tnullableBitmap := header[:nullableBytes]")
		w.Line("\tif err := ValidatePaddingZero(nullableBitmap, nullableBitCount, \"nullable bitmap\"); err != nil { return err }")
		w.Linef("\tif err := ReadHeader(header[nullableBytes:], %s[:], headerStates[:], \"%s header\"); err != nil { return err }", headerWidthsName, structName)
	} else {
		w.Linef("\tif err := ReadHeader(header, %s[:], headerStates[:], \"%s header\"); err != nil { return err }", headerWidthsName, structName)
	}
	for i, field := range st.Fields {
		fieldName := PascalCase(field.Name)
		if needsNullBitmap(field.Type) {
			bitIndex := nullableBitIndex(st, i)
			w.Linef("\t%sIsNil := nullableBitmap[%d]&(%d) != 0", CamelCase(fieldName), bitIndex/8, 1<<(7-bitIndex%8))
			w.Linef("\tif %sIsNil && headerStates[%d] != 0 { return fmt.Errorf(\"Get%s %s: null field has nonzero header state\") }", CamelCase(fieldName), i, structName, fieldName)
		}
		switch g.tagWidth(field.Type) {
		case 1:
			if field.Type.Name == "bool" {
				w.Linef("\t%sState := headerStates[%d] != 0", CamelCase(fieldName), i)
			} else {
				w.Linef("\t%sPresent := headerStates[%d] != 0", CamelCase(fieldName), i)
			}
		case 2:
			w.Linef("\t%sState := headerStates[%d]", CamelCase(fieldName), i)
		}
	}
	for _, field := range st.Fields {
		fieldName := PascalCase(field.Name)
		ref := "s." + fieldName
		if needsNullBitmap(field.Type) {
			w.Linef("\tif %sIsNil { %s = nil } else {", CamelCase(fieldName), ref)
			if field.Type.Kind == TplKindStruct {
				w.Linef("\tif %s == nil { %s = %s() }", ref, ref, g.structDefaultName(PascalCase(field.Type.Name)))
			} else if field.Type.Kind == TplKindEnum {
				w.Linef("\tif %s == nil { %s = new(%s); *%s = %s() }", ref, ref, PascalCase(field.Type.Name), ref, g.enumDefaultName(PascalCase(field.Type.Name)))
				ref = "*" + ref
			} else {
				w.Linef("\tif %s == nil { %s = new(%s) }", ref, ref, g.getGoType(TplType{Name: field.Type.Name, Kind: field.Type.Kind}))
				ref = "*" + ref
			}
		}
		switch {
		case isTplList(field.Type) && needsNullBitmap(tplElement(field.Type)):
			w.Linef("\tvalue%s, err := %s", fieldName, g.listGetReuseExpr(field.Type, CamelCase(fieldName)+"State", "nil"))
			w.Linef("\tif err != nil { return fmt.Errorf(\"Get%s %s: %%w\", err) }", structName, fieldName)
			w.Linef("\t%s = value%s", ref, fieldName)
		case isTplMap(field.Type):
			key, value := g.mapFieldGetCallbacks(field.Type)
			w.Linef("\tvar value%s map[%s]%s", fieldName, g.getGoType(*field.Type.Key), g.getGoType(*field.Type.Value))
			w.Linef("\tif %sState > 1 { return fmt.Errorf(\"Get%s %s: invalid map state %%d\", %sState) }", CamelCase(fieldName), structName, fieldName, CamelCase(fieldName))
			w.Linef("\tif %sState == 1 {", CamelCase(fieldName))
			w.Linef("\t\tcount, err := GetU8(buf); if err != nil { return fmt.Errorf(\"Get%s %s: %%w\", err) }", structName, fieldName)
			w.Linef("\t\tif count == 0 { return fmt.Errorf(\"Get%s %s: non-empty map has zero count\") }", structName, fieldName)
			body := "GetMapBody"
			args := fmt.Sprintf("%s, %s", key, value)
			if needsNullBitmap(*field.Type.Value) {
				body = "GetNullableMapBody"
				args = fmt.Sprintf("%s, %s, func() %s { return nil }", key, value, g.getGoType(*field.Type.Value))
			}
			w.Linef("\t\tvalue%s, err = %s(buf, int(count), %s); if err != nil { return fmt.Errorf(\"Get%s %s: %%w\", err) }", fieldName, body, args, structName, fieldName)
			w.Line("\t}")
			w.Linef("\t%s = value%s", ref, fieldName)
		case field.Type.Name == "bool":
			w.Linef("\t%s = %sState", ref, CamelCase(fieldName))
		case field.Type.Kind == TplKindBase && !isTplList(field.Type) && field.Type.Name == "text":
			w.Linef("\tvalue%s, err := GetText(buf)", fieldName)
			w.Linef("\tif err != nil { return fmt.Errorf(\"Get%s %s: %%w\", err) }", structName, fieldName)
			w.Linef("\t%s = value%s", ref, fieldName)
		case field.Type.Kind == TplKindBase && !isTplList(field.Type) && field.Type.Name == "bin":
			w.Linef("\tvalue%s, err := GetBinInto(buf, reuse%s)", fieldName, fieldName)
			w.Linef("\tif err != nil { return fmt.Errorf(\"Get%s %s: %%w\", err) }", structName, fieldName)
			w.Linef("\t%s = value%s", ref, fieldName)
		case isTplList(field.Type) && needsNullBitmap(tplElement(field.Type)):
			w.Linef("\tvalue%s, err := %s", fieldName, g.listGetReuseExpr(field.Type, CamelCase(fieldName)+"State", "reuse"+fieldName))
			w.Linef("\tif err != nil { return fmt.Errorf(\"Get%s %s: %%w\", err) }", structName, fieldName)
			w.Linef("\t%s = value%s", ref, fieldName)
		case isTplList(field.Type) && tplElement(field.Type).Kind == TplKindBase:
			w.Linef("\tvalue%s, err := %s", fieldName, g.listGetReuseExpr(field.Type, CamelCase(fieldName)+"State", "reuse"+fieldName))
			w.Linef("\tif err != nil { return fmt.Errorf(\"Get%s %s: %%w\", err) }", structName, fieldName)
			w.Linef("\t%s = value%s", ref, fieldName)
		case g.isRecursiveValueList(field.Type):
			elem := tplElement(field.Type)
			w.Linef("\tvalue%s := make(%s, 0)", fieldName, g.getGoType(field.Type))
			w.Linef("\tif %sState != 0 {", CamelCase(fieldName))
			w.Linef("\t\tcount, err := GetU8(buf); if err != nil { return fmt.Errorf(\"Get%s %s: %%w\", err) }", structName, fieldName)
			w.Linef("\t\tif count == 0 { return fmt.Errorf(\"Get%s %s: non-empty list has zero count\") }", structName, fieldName)
			w.Linef("\t\tvalue%s, err = GetValueList(buf, int(count), func(itemBuf *bytes.Buffer) (%s, error) { %s }); if err != nil { return fmt.Errorf(\"Get%s %s: %%w\", err) }", fieldName, g.getGoType(elem), g.mapGetBody(elem, "itemBuf"), structName, fieldName)
			w.Line("\t}")
			w.Linef("\t%s = value%s", ref, fieldName)
		case isTplList(field.Type) && tplElement(field.Type).Kind == TplKindStruct:
			typeName := PascalCase(tplElement(field.Type).Name)
			w.Linef("\tvalue%s, err := get%sListBodyReuse(buf, %sState, reuse%s)", fieldName, typeName, CamelCase(fieldName), fieldName)
			w.Linef("\tif err != nil { return fmt.Errorf(\"Get%s %s: %%w\", err) }", structName, fieldName)
			w.Linef("\t%s = value%s", ref, fieldName)
		case isTplList(field.Type) && tplElement(field.Type).Kind == TplKindEnum:
			typeName := PascalCase(tplElement(field.Type).Name)
			w.Linef("\tvalue%s, err := get%sListBodyReuse(buf, %sState, reuse%s)", fieldName, typeName, CamelCase(fieldName), fieldName)
			w.Linef("\tif err != nil { return fmt.Errorf(\"Get%s %s: %%w\", err) }", structName, fieldName)
			w.Linef("\t%s = value%s", ref, fieldName)
		case field.Type.Kind == TplKindStruct:
			typeName := PascalCase(field.Type.Name)
			w.Linef("\tif %sPresent {", CamelCase(fieldName))
			w.Linef("\t\tvalue%s := reuse%s", fieldName, fieldName)
			w.Linef("\t\tif value%s == nil { value%s = %s() }", fieldName, fieldName, g.structDefaultName(typeName))
			w.Linef("\t\tif err := %s(buf, value%s); err != nil { return fmt.Errorf(\"Get%s %s: %%w\", err) }", g.structGetName(field.Type.Name), fieldName, structName, fieldName)
			w.Linef("\t\t%s = value%s", ref, fieldName)
			w.Line("\t}")
		case field.Type.Kind == TplKindEnum:
			typeName := PascalCase(field.Type.Name)
			w.Linef("\tif %sPresent {", CamelCase(fieldName))
			w.Line("\t\tvalue, err := GetU8(buf)")
			w.Linef("\t\tif err != nil { return fmt.Errorf(\"Get%s %s: %%w\", err) }", structName, fieldName)
			w.Linef("\t\titem := %s(value)", typeName)
			w.Linef("\t\tif !%s(item) { return fmt.Errorf(\"Get%s %s: 非法枚举值: %%d\", item) }", g.enumIsName(typeName), structName, fieldName)
			w.Linef("\t\t%s = item", ref)
			w.Line("\t}")
		default:
			if width, getter := g.primitiveGetter(field.Type.Name); width > 0 {
				w.Linef("\tif %sPresent {", CamelCase(fieldName))
				w.Linef("\t\tvalue, err := %s(buf)", getter)
				w.Linef("\t\tif err != nil { return fmt.Errorf(\"Get%s %s: %%w\", err) }", structName, fieldName)
				w.Linef("\t\t%s = value", ref)
				w.Line("\t}")
			}
		}
		if needsNullBitmap(field.Type) {
			w.Line("\t}")
		}
	}
	w.Line("\treturn nil")
	w.Line("}")
	w.Blank()
}
