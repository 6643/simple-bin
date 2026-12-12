package internal

import "fmt"

func (g *GoGenerator) directRead(w *sourceWriter, t TplType, target, bufVar, onErr string) {
	if needsNullBitmap(t) {
		w.Line("\t{")
		w.Linef("\t\tmarker, err := GetU8(%s)", bufVar)
		w.Linef("\t\tif err != nil { %s }", onErr)
		w.Linef("\t\tif marker == 0x80 { %s = nil } else if marker != 0 { %s } else {", target, onErr)
		plain := nullablePlain(t)
		if t.Kind == TplKindStruct {
			g.directRead(w, plain, target, bufVar, onErr)
		} else {
			w.Linef("\t\t\tnullableDecoded := new(%s)", g.getGoType(plain))
			g.directRead(w, plain, "*nullableDecoded", bufVar, onErr)
			w.Linef("\t\t\t%s = nullableDecoded", target)
		}
		w.Line("\t\t}")
		w.Line("\t}")
		return
	}
	w.Line("\t{")
	switch {
	case t.Name == "bool" && !isTplList(t):
		w.Linef("\t\tvalue, err := GetU8(%s)", bufVar)
		w.Linef("\t\tif err != nil { %s }", onErr)
		w.Linef("\t\tif value > 1 { %s }", onErr)
		w.Linef("\t\t%s = value != 0", target)
	case t.Kind == TplKindBase && !isTplList(t) && t.Name == "text":
		w.Linef("\t\tvalue, err := GetText(%s)", bufVar)
		w.Linef("\t\tif err != nil { %s }", onErr)
		w.Linef("\t\t%s = value", target)
	case t.Kind == TplKindBase && !isTplList(t) && t.Name == "bin":
		w.Linef("\t\tvalue, err := GetBin(%s)", bufVar)
		w.Linef("\t\tif err != nil { %s }", onErr)
		w.Linef("\t\t%s = value", target)
	case isTplList(t):
		if t.Kind == TplKindList && t.Element != nil && (t.Element.Kind == TplKindMap || t.Element.Kind == TplKindList) {
			w.Linef("\t\tvalue, err := func() (%s, error) { %s }()", g.getGoType(t), g.mapGetBody(t, bufVar))
			w.Linef("\t\tif err != nil { %s }", onErr)
			w.Linef("\t\t%s = value", target)
			break
		}
		w.Linef("\t\tstate, err := GetU8(%s)", bufVar)
		w.Linef("\t\tif err != nil { %s }", onErr)
		w.Linef("\t\tvalue, err := %s", g.directListGetExpr(t, "state", bufVar))
		w.Linef("\t\tif err != nil { %s }", onErr)
		w.Linef("\t\t%s = value", target)
	case t.Kind == TplKindMap && t.Key != nil && t.Value != nil:
		w.Linef("\t\tvalue, err := func() (%s, error) { %s }()", g.getGoType(t), g.mapGetBody(t, bufVar))
		w.Linef("\t\tif err != nil { %s }", onErr)
		w.Linef("\t\t%s = value", target)
	case t.Kind == TplKindStruct:
		w.Linef("\t\tvalue, err := %s(%s)", g.structReadName(t.Name), bufVar)
		w.Linef("\t\tif err != nil { %s }", onErr)
		w.Linef("\t\t%s = value", target)
	case t.Kind == TplKindEnum:
		typeName := PascalCase(t.Name)
		w.Linef("\t\tvalue, err := GetU8(%s)", bufVar)
		w.Linef("\t\tif err != nil { %s }", onErr)
		w.Linef("\t\titem := %s(value)", typeName)
		w.Linef("\t\tif !%s(item) { %s }", g.enumIsName(typeName), onErr)
		w.Linef("\t\t%s = item", target)
	default:
		_, getter := g.primitiveGetter(t.Name)
		w.Linef("\t\tvalue, err := %s(%s)", getter, bufVar)
		w.Linef("\t\tif err != nil { %s }", onErr)
		w.Linef("\t\t%s = value", target)
	}
	w.Line("\t}")
}

func (g *GoGenerator) directWrite(w *sourceWriter, t TplType, ref, bufVar, onErr string) {
	if needsNullBitmap(t) {
		w.Line("\t{")
		w.Linef("\t\tif %s == nil {", ref)
		w.Linef("\t\t\tif err := SetU8(%s, 0x80); err != nil { %s }", bufVar, onErr)
		w.Line("\t\t} else {")
		w.Linef("\t\t\tif err := SetU8(%s, 0); err != nil { %s }", bufVar, onErr)
		plainRef := ref
		if t.Kind != TplKindStruct {
			plainRef = "*" + ref
		}
		g.directWrite(w, nullablePlain(t), plainRef, bufVar, onErr)
		w.Line("\t\t}")
		w.Line("\t}")
		return
	}
	w.Line("\t{")
	switch {
	case t.Name == "bool" && !isTplList(t):
		w.Line("\t\tvar encodedBool uint8")
		w.Linef("\t\tif %s { encodedBool = 1 }", ref)
		w.Linef("\t\tif err := SetU8(%s, encodedBool); err != nil { %s }", bufVar, onErr)
	case t.Kind == TplKindBase && !isTplList(t) && t.Name == "text":
		w.Linef("\t\tif err := SetText(%s, %s); err != nil { %s }", bufVar, ref, onErr)
	case t.Kind == TplKindBase && !isTplList(t) && t.Name == "bin":
		w.Linef("\t\tif err := SetBin(%s, %s); err != nil { %s }", bufVar, ref, onErr)
	case isTplList(t):
		if t.Kind == TplKindList && t.Element != nil && (t.Element.Kind == TplKindMap || t.Element.Kind == TplKindList) {
			w.Linef("\t\tif err := func() error { %s }(); err != nil { %s }", g.mapSetBody(t, bufVar, ref), onErr)
			break
		}
		w.Linef("\t\tstate, err := ListCountState(len(%s))", ref)
		w.Linef("\t\tif err != nil { %s }", onErr)
		w.Linef("\t\tif err := SetU8(%s, state); err != nil { %s }", bufVar, onErr)
		w.Linef("\t\tif err := %s; err != nil { %s }", g.directListSetExpr(t, ref, "state", bufVar), onErr)
	case t.Kind == TplKindMap && t.Key != nil && t.Value != nil:
		w.Linef("\t\tif err := func() error { %s }(); err != nil { %s }", g.mapSetBody(t, bufVar, ref), onErr)
	case t.Kind == TplKindStruct:
		w.Linef("\t\tif err := %s(%s, %s); err != nil { %s }", g.structSetName(t.Name), bufVar, ref, onErr)
	case t.Kind == TplKindEnum:
		typeName := PascalCase(t.Name)
		w.Linef("\t\tif !%s(%s) { %s }", g.enumIsAssignableName(typeName), ref, onErr)
		w.Linef("\t\tif err := SetU8(%s, uint8(%s(%s))); err != nil { %s }", bufVar, g.enumNormalizeName(typeName), ref, onErr)
	default:
		w.Linef("\t\tif err := %s(%s, %s); err != nil { %s }", g.primitiveSetter(t.Name), bufVar, ref, onErr)
	}
	w.Line("\t}")
}

func (g *GoGenerator) directListGetExpr(t TplType, stateVar, bufVar string) string {
	elem := tplElement(t)
	if needsNullBitmap(elem) {
		return fmt.Sprintf("GetNullableList(%s, %s, func(itemBuf *bytes.Buffer) (%s, error) { %s }, func() %s { return nil })", bufVar, stateVar, g.getGoType(elem), g.nullableListGoGetBody(nullablePlain(elem), "itemBuf"), g.getGoType(elem))
	}
	t = elem
	switch {
	case t.Name == "bool":
		return fmt.Sprintf("GetBoolListInto(%s, %s, nil)", bufVar, stateVar)
	case t.Name == "text":
		return fmt.Sprintf("GetTextListInto(%s, %s, nil)", bufVar, stateVar)
	case t.Name == "bin":
		return fmt.Sprintf("GetBinListInto(%s, %s, nil)", bufVar, stateVar)
	case t.Kind == TplKindBase:
		_, getter := g.primitiveGetter(t.Name)
		return fmt.Sprintf("GetZeroListInto(%s, %s, nil, %s)", bufVar, stateVar, getter)
	case t.Kind == TplKindEnum:
		return fmt.Sprintf("get%sListBody(%s, %s)", PascalCase(t.Name), bufVar, stateVar)
	default:
		return fmt.Sprintf("get%sListBody(%s, %s)", PascalCase(t.Name), bufVar, stateVar)
	}
}

func (g *GoGenerator) directListSetExpr(t TplType, ref, stateVar, bufVar string) string {
	elem := tplElement(t)
	if needsNullBitmap(elem) {
		itemRef := nullableListValueRef(elem, "item")
		return fmt.Sprintf("SetNullableList(%s, %s, %s, func(item %s) bool { return item == nil }, func(item %s) (int, error) { %s }, func(itemBuf *bytes.Buffer, item %s) error { %s })", bufVar, stateVar, ref, g.getGoType(elem), g.getGoType(elem), g.mapValueSizeBody(nullablePlain(elem), itemRef), g.getGoType(elem), g.mapSetBody(nullablePlain(elem), "itemBuf", itemRef))
	}
	t = elem
	switch {
	case t.Name == "bool":
		return fmt.Sprintf("SetBoolList(%s, %s, %s)", bufVar, stateVar, ref)
	case t.Name == "text":
		return fmt.Sprintf("SetTextList(%s, %s, %s)", bufVar, stateVar, ref)
	case t.Name == "bin":
		return fmt.Sprintf("SetBinList(%s, %s, %s)", bufVar, stateVar, ref)
	case t.Kind == TplKindBase:
		width, _ := goBaseEncodedWidth(t.Name)
		return fmt.Sprintf("SetZeroList(%s, %s, %s, %d, %s)", bufVar, stateVar, ref, width, g.primitiveSetter(t.Name))
	case t.Kind == TplKindEnum:
		return fmt.Sprintf("set%sListBody(%s, %s, %s)", PascalCase(t.Name), bufVar, stateVar, ref)
	default:
		return fmt.Sprintf("set%sListBody(%s, %s, %s)", PascalCase(t.Name), bufVar, stateVar, ref)
	}
}
