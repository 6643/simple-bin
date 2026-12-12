package internal

import "fmt"

func (g *GoGenerator) renderStructSet(w *sourceWriter, st TplStruct, structName, setFunc, setValidatedFunc, validateFunc, sizeValidatedFunc string, headerSize, headerBits int, headerWidthsName string, headerFieldCount int) {
	w.Linef("func %s(buf *bytes.Buffer, s *%s) error {", setValidatedFunc, structName)
	w.Linef("\tif s == nil { return fmt.Errorf(\"Set%s: nil value\") }", structName)
	for _, field := range st.Fields {
		if g.tagWidth(field.Type) == 2 {
			w.Linef("\t%s", g.stateInitLine(field, "return err"))
		}
	}
	w.Linef("\tsize, err := %s(s)", sizeValidatedFunc)
	w.Line("\tif err != nil { return err }")
	w.Linef("\tvar headerData [%d]byte", headerSize)
	w.Linef("\tvar headerStates [%d]uint8", headerFieldCount)
	nullableFields := nullableBitmapFields(st)
	nullableBytes := (len(nullableFields) + 7) / 8
	if nullableBytes > 0 {
		w.Linef("\tvar nullableBitmap [%d]byte", nullableBytes)
		for bitIndex, fieldIndex := range nullableFields {
			fieldRef := "s." + PascalCase(st.Fields[fieldIndex].Name)
			w.Linef("\tif %s == nil { nullableBitmap[%d] |= 1 << %d }", fieldRef, bitIndex/8, 7-bitIndex%8)
		}
	}
	for i, field := range st.Fields {
		fieldName := PascalCase(field.Name)
		ref := "s." + fieldName
		if needsNullBitmap(field.Type) {
			if field.Type.Kind == TplKindStruct {
				w.Linef("\tif %s != nil && !%s(%s) { headerStates[%d] = 1 }", ref, g.structIsZeroName(PascalCase(field.Type.Name)), ref, i)
			} else if field.Type.Kind == TplKindEnum {
				w.Linef("\tif %s != nil && !%s(*%s) { headerStates[%d] = 1 }", ref, g.enumIsDefaultName(PascalCase(field.Type.Name)), ref, i)
			} else {
				plainType := field.Type
				plainType.Nullable = false
				w.Linef("\tif %s != nil && %s { headerStates[%d] = 1 }", ref, g.nonDefaultExpr(plainType, "*"+ref), i)
			}
			continue
		}
		switch {
		case field.Type.Name == "bool":
			w.Linef("\tif %s { headerStates[%d] = 1 }", ref, i)
		case g.tagWidth(field.Type) == 1:
			w.Linef("\tif %s { headerStates[%d] = 1 }", g.nonDefaultExpr(field.Type, ref), i)
		case g.tagWidth(field.Type) == 2:
			stateVar := CamelCase(fieldName) + "State"
			w.Linef("\theaderStates[%d] = %s", i, stateVar)
		}
	}
	w.Line("\tbuf.Grow(size)")
	if nullableBytes > 0 {
		w.Linef("\tif err := WriteHeader(headerData[%d:], %s[:], headerStates[:]); err != nil { return fmt.Errorf(\"Set%s write header: %%w\", err) }", nullableBytes, headerWidthsName, structName)
		w.Linef("\tcopy(headerData[:%d], nullableBitmap[:])", nullableBytes)
	} else {
		w.Linef("\tif err := WriteHeader(headerData[:], %s[:], headerStates[:]); err != nil { return fmt.Errorf(\"Set%s write header: %%w\", err) }", headerWidthsName, structName)
	}
	w.Linef("\tif _, err := buf.Write(headerData[:]); err != nil { return fmt.Errorf(\"Set%s write header: %%w\", err) }", structName)
	for _, field := range st.Fields {
		fieldName := PascalCase(field.Name)
		ref := "s." + fieldName
		if needsNullBitmap(field.Type) {
			w.Linef("\tif %s != nil {", ref)
			if field.Type.Kind != TplKindStruct {
				ref = "*" + ref
			}
		}
		switch {
		case isTplList(field.Type) && needsNullBitmap(tplElement(field.Type)):
			w.Linef("\tif err := %s; err != nil { return fmt.Errorf(\"Set%s %s: %%w\", err) }", g.listSetCall(field.Type, ref, CamelCase(fieldName)+"State"), structName, fieldName)
		case isTplMap(field.Type):
			key, value := g.mapFieldSetCallbacks(field.Type)
			body := "SetMapBody"
			args := fmt.Sprintf("%s, %s, %s", ref, key, value)
			if needsNullBitmap(*field.Type.Value) {
				body = "SetNullableMapBody"
				args = fmt.Sprintf("%s, %s, func(value %s) bool { return value == nil }, %s", ref, key, g.getGoType(*field.Type.Value), value)
			}
			w.Linef("\tif err := %s(buf, %s); err != nil { return fmt.Errorf(\"Set%s %s: %%w\", err) }", body, args, structName, fieldName)
		case field.Type.Name == "bool":
		case field.Type.Kind == TplKindBase && !isTplList(field.Type) && field.Type.Name == "text":
			w.Linef("\tif err := SetText(buf, %s); err != nil { return fmt.Errorf(\"Set%s %s: %%w\", err) }", ref, structName, fieldName)
		case field.Type.Kind == TplKindBase && !isTplList(field.Type) && field.Type.Name == "bin":
			w.Linef("\tif err := SetBin(buf, %s); err != nil { return fmt.Errorf(\"Set%s %s: %%w\", err) }", ref, structName, fieldName)
		case isTplList(field.Type) && tplElement(field.Type).Kind == TplKindBase:
			w.Linef("\tif err := %s; err != nil { return fmt.Errorf(\"Set%s %s: %%w\", err) }", g.listSetCall(field.Type, ref, CamelCase(fieldName)+"State"), structName, fieldName)
		case g.isRecursiveValueList(field.Type):
			elem := tplElement(field.Type)
			w.Linef("\tif %sState != 0 {", CamelCase(fieldName))
			w.Linef("\t\tif err := SetU8(buf, uint8(len(%s))); err != nil { return fmt.Errorf(\"Set%s %s: %%w\", err) }", ref, structName, fieldName)
			w.Linef("\t\tif err := SetValueList(buf, %s, func(itemBuf *bytes.Buffer, item %s) error { %s }); err != nil { return fmt.Errorf(\"Set%s %s: %%w\", err) }", ref, g.getGoType(elem), g.mapSetBody(elem, "itemBuf", "item"), structName, fieldName)
			w.Line("\t}")
		case isTplList(field.Type) && tplElement(field.Type).Kind == TplKindStruct:
			typeName := PascalCase(tplElement(field.Type).Name)
			w.Linef("\tif err := set%sListBody(buf, %sState, %s); err != nil { return fmt.Errorf(\"Set%s %s: %%w\", err) }", typeName, CamelCase(fieldName), ref, structName, fieldName)
		case isTplList(field.Type) && tplElement(field.Type).Kind == TplKindEnum:
			typeName := PascalCase(tplElement(field.Type).Name)
			w.Linef("\tif err := set%sListBody(buf, %sState, %s); err != nil { return fmt.Errorf(\"Set%s %s: %%w\", err) }", typeName, CamelCase(fieldName), ref, structName, fieldName)
		case field.Type.Kind == TplKindStruct:
			typeName := PascalCase(field.Type.Name)
			w.Linef("\tif !%s(%s) {", g.structIsZeroName(typeName), ref)
			w.Linef("\t\tif err := %s(buf, %s); err != nil { return fmt.Errorf(\"Set%s %s: %%w\", err) }", g.structSetName(field.Type.Name), ref, structName, fieldName)
			w.Line("\t}")
		case field.Type.Kind == TplKindEnum:
			typeName := PascalCase(field.Type.Name)
			w.Linef("\tif !%s(%s) {", g.enumIsDefaultName(typeName), ref)
			w.Linef("\t\tif err := SetU8(buf, uint8(%s(%s))); err != nil { return fmt.Errorf(\"Set%s %s: %%w\", err) }", g.enumNormalizeName(typeName), ref, structName, fieldName)
			w.Line("\t}")
		default:
			if _, setter := g.primitiveGetter(field.Type.Name); setter != "" {
				w.Linef("\tif %s {", g.nonDefaultExpr(field.Type, ref))
				w.Linef("\t\tif err := %s(buf, %s); err != nil { return fmt.Errorf(\"Set%s %s: %%w\", err) }", g.primitiveSetter(field.Type.Name), ref, structName, fieldName)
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
	w.Linef("func %s(buf *bytes.Buffer, s *%s) error {", setFunc, structName)
	w.Linef("\tif s == nil { return fmt.Errorf(\"Set%s: nil value\") }", structName)
	w.Linef("\tif err := %s(s); err != nil { return fmt.Errorf(\"Validate%s: %%w\", err) }", validateFunc, structName)
	w.Linef("\treturn %s(buf, s)", setValidatedFunc)
	w.Line("}")
	w.Blank()
}
