package internal

import "fmt"

func (g *TsGenerator) tsDirectRead(w *sourceWriter, t TplType, target, bufVar, errReturn string) {
	if needsNullBitmap(t) {
		w.Line("        {")
		w.Linef("            const [marker, markerErr] = rt.getU8(%s);", bufVar)
		w.Linef("            if (markerErr !== null) return %s;", errReturn)
		w.Linef("            if (marker === 0x80) { %s = null as any; } else if (marker !== 0) return %s; else {", target, errReturn)
		g.tsDirectRead(w, nullablePlain(t), target, bufVar, errReturn)
		w.Line("            }")
		w.Line("        }")
		return
	}
	w.Line("        {")
	switch {
	case t.Name == "bool" && !isTplList(t):
		w.Linef("            const [value, err] = rt.getU8(%s);", bufVar)
		w.Linef("            if (err !== null) return %s;", errReturn)
		w.Linef("            if (value > 1) return %s;", errReturn)
		w.Linef("            %s = (value !== 0) as any;", target)
	case t.Kind == TplKindBase && !isTplList(t) && t.Name == "text":
		w.Linef("            const [value, err] = rt.getText(%s);", bufVar)
		w.Linef("            if (err !== null) return %s;", errReturn)
		w.Linef("            %s = value as any;", target)
	case t.Kind == TplKindBase && !isTplList(t) && t.Name == "bin":
		w.Linef("            const [value, err] = rt.getBin(%s);", bufVar)
		w.Linef("            if (err !== null) return %s;", errReturn)
		w.Linef("            %s = value as any;", target)
	case isTplList(t):
		if t.Kind == TplKindList && t.Element != nil && (t.Element.Kind == TplKindMap || t.Element.Kind == TplKindList) {
			w.Linef("            const [value, err] = %s;", g.tsMapGetValue(t, bufVar))
			w.Linef("            if (err !== undefined) return %s;", errReturn)
			w.Linef("            %s = value as any;", target)
			break
		}
		w.Linef("            const [state, errState] = rt.getU8(%s);", bufVar)
		w.Linef("            if (errState !== null) return %s;", errReturn)
		w.Linef("            const [value, err] = %s;", g.tsDirectListGetExpr(t, "state", bufVar))
		if tplElement(t).Name == "bool" || tplElement(t).Name == "text" || tplElement(t).Name == "bin" {
			w.Linef("            if (err !== null) return %s;", errReturn)
		} else {
			w.Linef("            if (err !== undefined) return %s;", errReturn)
		}
		w.Linef("            %s = value as any;", target)
	case t.Kind == TplKindStruct:
		w.Linef("            const [value, err] = read%s(%s);", PascalCase(t.Name), bufVar)
		w.Linef("            if (err !== undefined) return %s;", errReturn)
		w.Linef("            %s = value as any;", target)
	case t.Kind == TplKindMap:
		w.Linef("            const [state, stateErr] = rt.getU8(%s);", bufVar)
		w.Linef("            if (stateErr !== null) return %s;", errReturn)
		w.Linef("            const [count, countErr] = rt.getMapCount(%s, state);", bufVar)
		w.Linef("            if (countErr !== undefined) return %s;", errReturn)
		body := "getMapBody"
		value := *t.Value
		if needsNullBitmap(value) {
			body = "getNullableMapBody"
			value = nullablePlain(value)
		}
		w.Linef("            const [value, err] = count === 0 ? [new Map(), undefined] : rt.%s(%s, count, %s, %s);", body, bufVar, g.tsMapGetCallback(*t.Key), g.tsMapGetCallback(value))
		w.Linef("            if (err !== undefined) return %s;", errReturn)
		w.Linef("            %s = value as any;", target)
	case t.Kind == TplKindEnum:
		typeName := PascalCase(t.Name)
		w.Linef("            const [value, err] = rt.getU8(%s);", bufVar)
		w.Linef("            if (err !== null) return %s;", errReturn)
		w.Linef("            const item = value as %s;", typeName)
		w.Linef("            if (!Is%s(item)) return %s;", typeName, errReturn)
		w.Linef("            %s = item as any;", target)
	default:
		w.Linef("            const [value, err] = rt.%s(%s);", g.primitiveGetter(t.Name), bufVar)
		w.Linef("            if (err !== null) return %s;", errReturn)
		w.Linef("            %s = value as any;", target)
	}
	w.Line("        }")
}

func (g *TsGenerator) tsDirectWrite(w *sourceWriter, t TplType, ref, bufVar, errReturn string) {
	if needsNullBitmap(t) {
		w.Line("        {")
		w.Linef("            if (%s === null) {", ref)
		w.Linef("                const markerErr = rt.setU8(%s, 0x80);", bufVar)
		w.Linef("                if (markerErr !== null) return %s;", errReturn)
		w.Line("            } else {")
		w.Linef("                const markerErr = rt.setU8(%s, 0);", bufVar)
		w.Linef("                if (markerErr !== null) return %s;", errReturn)
		g.tsDirectWrite(w, nullablePlain(t), ref, bufVar, errReturn)
		w.Line("            }")
		w.Line("        }")
		return
	}
	if t.Nullable {
		var empty string
		switch {
		case t.Kind == TplKindBase && t.Name == "text":
			empty = "\"\""
		case t.Kind == TplKindBase && t.Name == "bin":
			empty = "new Uint8Array(0)"
		case t.Kind == TplKindList:
			empty = "[]"
		case t.Kind == TplKindMap:
			empty = "new Map()"
		}
		if empty != "" {
			ref = "(" + ref + " ?? " + empty + ")"
			t = nullablePlain(t)
		}
	}
	w.Line("        {")
	switch {
	case t.Name == "bool" && !isTplList(t):
		w.Linef("            const encodeErr = rt.setU8(%s, %s ? 1 : 0);", bufVar, ref)
		w.Linef("            if (encodeErr !== null) return %s;", errReturn)
	case t.Kind == TplKindBase && !isTplList(t) && t.Name == "text":
		w.Linef("            const encodeErr = rt.setText(%s, %s);", bufVar, ref)
		w.Linef("            if (encodeErr !== null) return %s;", errReturn)
	case t.Kind == TplKindBase && !isTplList(t) && t.Name == "bin":
		w.Linef("            const encodeErr = rt.setBin(%s, %s);", bufVar, ref)
		w.Linef("            if (encodeErr !== null) return %s;", errReturn)
	case isTplList(t):
		if t.Kind == TplKindList && t.Element != nil && (t.Element.Kind == TplKindMap || t.Element.Kind == TplKindList) {
			w.Linef("            const encodeErr = %s;", g.tsMapSetValue(t, bufVar, ref))
			w.Linef("            if (encodeErr !== undefined) return %s;", errReturn)
			break
		}
		w.Linef("            const [state, errState] = rt.listCountState(%s.length);", ref)
		w.Linef("            if (errState !== null) return %s;", errReturn)
		w.Linef("            const err0 = rt.setU8(%s, state);", bufVar)
		w.Linef("            if (err0 !== null) return %s;", errReturn)
		w.Linef("            const err1 = %s;", g.tsDirectListSetExpr(t, ref, "state", bufVar))
		if tplElement(t).Name == "bool" || tplElement(t).Name == "text" || tplElement(t).Name == "bin" {
			w.Linef("            if (err1 !== null) return %s;", errReturn)
		} else {
			w.Linef("            if (err1 !== undefined) return %s;", errReturn)
		}
	case t.Kind == TplKindMap:
		w.Linef("            const encodeErr = %s;", g.tsMapSetValue(t, bufVar, ref))
		w.Linef("            if (encodeErr !== undefined) return %s;", errReturn)
	case t.Kind == TplKindStruct:
		w.Linef("            const encodeErr = set%s(%s, %s);", PascalCase(t.Name), bufVar, ref)
		w.Linef("            if (encodeErr !== undefined) return %s;", errReturn)
	case t.Kind == TplKindEnum:
		typeName := PascalCase(t.Name)
		w.Linef("            if (!IsAssignable%s(%s as any)) return %s;", typeName, ref, errReturn)
		w.Linef("            const encodeErr = rt.setU8(%s, Normalize%s(%s as any) as any);", bufVar, typeName, ref)
		w.Linef("            if (encodeErr !== null) return %s;", errReturn)
	default:
		w.Linef("            const encodeErr = rt.%s(%s, %s as any);", g.primitiveSetter(t.Name), bufVar, ref)
		w.Linef("            if (encodeErr !== null) return %s;", errReturn)
	}
	w.Line("        }")
}

func (g *TsGenerator) tsDirectListGetExpr(t TplType, stateVar, bufVar string) string {
	elem := tplElement(t)
	if needsNullBitmap(elem) {
		return fmt.Sprintf("rt.getNullableList<%s>(%s, %s, %s)", g.getTsType(elem), bufVar, stateVar, g.bitmapGetter(elem))
	}
	t = elem
	switch {
	case t.Name == "bool":
		return fmt.Sprintf("rt.getBoolList(%s, %s)", bufVar, stateVar)
	case t.Name == "text":
		return fmt.Sprintf("rt.getTextList(%s, %s)", bufVar, stateVar)
	case t.Name == "bin":
		return fmt.Sprintf("rt.getBinList(%s, %s)", bufVar, stateVar)
	case t.Kind == TplKindBase:
		return fmt.Sprintf("rt.getDefaultList<%s>(%s, %s, %s, %s)", g.getTsType(t), bufVar, stateVar, g.bitmapDefaultFactory(t), g.bitmapGetter(t))
	case t.Kind == TplKindEnum:
		return fmt.Sprintf("get%sListBody(%s, %s)", PascalCase(t.Name), bufVar, stateVar)
	default:
		return fmt.Sprintf("get%sListBody(%s, %s)", PascalCase(t.Name), bufVar, stateVar)
	}
}

func (g *TsGenerator) tsDirectListSetExpr(t TplType, ref, stateVar, bufVar string) string {
	elem := tplElement(t)
	if needsNullBitmap(elem) {
		return fmt.Sprintf("rt.setNullableList<%s>(%s, %s, %s, %s)", g.getTsType(elem), bufVar, stateVar, ref, g.bitmapSetter(elem))
	}
	t = elem
	switch {
	case t.Name == "bool":
		return fmt.Sprintf("rt.setBoolList(%s, %s, %s)", bufVar, stateVar, ref)
	case t.Name == "text":
		return fmt.Sprintf("rt.setTextList(%s, %s, %s)", bufVar, stateVar, ref)
	case t.Name == "bin":
		return fmt.Sprintf("rt.setBinList(%s, %s, %s)", bufVar, stateVar, ref)
	case t.Kind == TplKindBase:
		return fmt.Sprintf("rt.setDefaultList<%s>(%s, %s, %s, %s, %s)", g.getTsType(t), bufVar, stateVar, ref, g.bitmapIsDefault(t), g.bitmapSetter(t))
	case t.Kind == TplKindEnum:
		return fmt.Sprintf("set%sListBody(%s, %s, %s)", PascalCase(t.Name), bufVar, stateVar, ref)
	default:
		return fmt.Sprintf("set%sListBody(%s, %s, %s)", PascalCase(t.Name), bufVar, stateVar, ref)
	}
}
