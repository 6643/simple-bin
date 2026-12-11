package internal

import (
	"fmt"
	"strings"
)

func (g *TsGenerator) rpcArgList(args []TplApiArg) string {
	parts := make([]string, 0, len(args))
	for _, arg := range args {
		parts = append(parts, fmt.Sprintf("%s: %s", CamelCase(arg.Name), g.getTsLogicType(arg.Type)))
	}
	return strings.Join(parts, ", ")
}

func (g *TsGenerator) rpcPromiseType(result TplType) string {
	if result.Name == "nil" {
		return "RpcErrCode"
	}
	return fmt.Sprintf("[%s, RpcErrCode]", g.getTsLogicType(result))
}

func (g *TsGenerator) rpcDefaultValue(result TplType) string {
	if result.Kind == TplKindMap {
		return "new Map()"
	}
	if isTplList(result) {
		return "[]"
	}
	switch result.Kind {
	case TplKindBase:
		return g.getTsValue(result.Name)
	case TplKindEnum:
		return fmt.Sprintf("Default%s()", PascalCase(result.Name))
	case TplKindStruct:
		return fmt.Sprintf("new%s()", PascalCase(result.Name))
	default:
		return "null"
	}
}

func (g *TsGenerator) rpcReqErrReturn(result TplType, defaultVal string) string {
	if result.Name == "nil" {
		return "RpcErrCode.ReqErr"
	}
	return fmt.Sprintf("[%s, RpcErrCode.ReqErr]", defaultVal)
}

func (g *TsGenerator) rpcStatusReturn(result TplType, defaultVal string) string {
	if result.Name == "nil" {
		return "status"
	}
	return fmt.Sprintf("[%s, status]", defaultVal)
}
