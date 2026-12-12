package internal

import "fmt"

func apisUseMapTypes(apis []TplApi) bool {
	for _, api := range apis {
		for _, arg := range api.Args {
			if tplTypeUsesMap(arg.Type) {
				return true
			}
		}
		if tplTypeUsesMap(api.Result) {
			return true
		}
	}
	return false
}

func tplTypeUsesMap(t TplType) bool {
	if t.Kind == TplKindMap {
		return true
	}
	return t.Kind == TplKindList && t.Element != nil && tplTypeUsesMap(*t.Element)
}

func (g *GoGenerator) logicType(t TplType) string {
	return g.getGoLogicType(t)
}

func (g *GoGenerator) defaultReturn(t TplType) string {
	if needsNullBitmap(t) || t.Kind == TplKindStruct || t.Kind == TplKindMap || isTplList(t) {
		return "nil"
	}
	return g.getGoValue(t.Name)
}

func (g *GoGenerator) stubArgs(args []TplApiArg) string {
	if len(args) == 0 {
		return ""
	}
	parts := make([]string, 0, len(args))
	for _, arg := range args {
		parts = append(parts, fmt.Sprintf("%s %s", arg.Name, g.logicType(arg.Type)))
	}
	return ", " + joinWithComma(parts)
}

func (g *GoGenerator) rpcArgs(args []TplApiArg) string {
	if len(args) == 0 {
		return ""
	}
	parts := make([]string, 0, len(args))
	for _, arg := range args {
		parts = append(parts, fmt.Sprintf("%s %s", CamelCase(arg.Name), g.logicType(arg.Type)))
	}
	return ", " + joinWithComma(parts)
}

func (g *GoGenerator) rpcReturn(result TplType) string {
	if result.Name == "nil" {
		return "errCode RpcErrCode"
	}
	return fmt.Sprintf("result %s, errCode RpcErrCode", g.logicType(result))
}

func (g *GoGenerator) rpcReqErrReturn(result TplType) string {
	if result.Name == "nil" {
		return "RpcReqErr"
	}
	return "result, RpcReqErr"
}

func (g *GoGenerator) rpcStatusReturn(result TplType) string {
	if result.Name == "nil" {
		return "status"
	}
	return "result, status"
}

func (g *GoGenerator) callArgNames(args []TplApiArg) string {
	if len(args) == 0 {
		return ""
	}
	parts := make([]string, 0, len(args))
	for _, arg := range args {
		parts = append(parts, CamelCase(arg.Name))
	}
	return ", " + joinWithComma(parts)
}
