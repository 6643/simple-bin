package internal

import "fmt"

func (r *resolver) resolveType(t TypeRef, allowNil bool) (IRType, error) {
	// ASTs produced before generic syntax used IsList on a named node. Fold
	// that representation into the recursive form at the semantic boundary.
	if t.Kind == TypeRefNamed && t.IsList {
		t = TypeRef{Kind: TypeRefList, Element: &TypeRef{Kind: TypeRefNamed, Name: t.Name}, Nullable: t.Nullable}
	}
	switch t.Kind {
	case TypeRefList:
		if t.Element == nil {
			return IRType{}, fmt.Errorf("list 缺少元素类型")
		}
		child, err := r.resolveType(*t.Element, false)
		if err != nil {
			return IRType{}, fmt.Errorf("列表元素: %w", err)
		}
		return IRType{Kind: IRKindList, Element: &child, Nullable: t.Nullable}, nil
	case TypeRefMap:
		if t.Key == nil || t.Value == nil {
			return IRType{}, fmt.Errorf("map 缺少键或值类型")
		}
		key, err := r.resolveType(*t.Key, false)
		if err != nil {
			return IRType{}, fmt.Errorf("Map 键: %w", err)
		}
		if key.Nullable {
			return IRType{}, fmt.Errorf("map 键不能声明为 nil")
		}
		if !validMapKey(key) {
			return IRType{}, fmt.Errorf("不支持的 map 键类型: %s", irTypeDisplayName(key))
		}
		value, err := r.resolveType(*t.Value, false)
		if err != nil {
			return IRType{}, fmt.Errorf("Map 值: %w", err)
		}
		return IRType{Kind: IRKindMap, Key: &key, Value: &value, Nullable: t.Nullable}, nil
	case TypeRefNamed:
		if t.Name == "" {
			return IRType{}, fmt.Errorf("类型名为空")
		}
		if t.Name == "nil" {
			if !allowNil {
				return IRType{}, fmt.Errorf("nil 仅允许作为 API 非数组返回类型")
			}
			return IRType{Name: "nil", Kind: IRKindNil}, nil
		}
		if _, ok := baseTypes[t.Name]; ok {
			return IRType{Name: t.Name, Kind: IRKindBase, Nullable: t.Nullable}, nil
		}
		if _, ok := r.structDefs[t.Name]; ok {
			return IRType{Name: t.Name, Kind: IRKindStruct, Nullable: t.Nullable}, nil
		}
		if _, ok := r.enumDefs[t.Name]; ok {
			return IRType{Name: t.Name, Kind: IRKindEnum, Nullable: t.Nullable}, nil
		}
		return IRType{}, fmt.Errorf("未定义类型: %s", t.Name)
	default:
		return IRType{}, fmt.Errorf("未知类型节点")
	}
}

func validMapKey(t IRType) bool {
	if t.Kind == IRKindEnum {
		return true
	}
	return t.Kind == IRKindBase && (t.Name == "i8" || t.Name == "u8" || t.Name == "i16" || t.Name == "u16" || t.Name == "i32" || t.Name == "u32" || t.Name == "i64" || t.Name == "u64" || t.Name == "text" || t.Name == "bool")
}

func irTypeDisplayName(t IRType) string {
	if t.Name != "" {
		return t.Name
	}
	if t.Kind == IRKindList {
		return "list"
	}
	if t.Kind == IRKindMap {
		return "map"
	}
	return "unknown"
}
