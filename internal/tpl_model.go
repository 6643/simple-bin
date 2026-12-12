package internal

// TplTypeKind 类型分类。
type TplTypeKind int

const (
	TplKindBase TplTypeKind = iota
	TplKindStruct
	TplKindEnum
	TplKindNil
	TplKindList
	TplKindMap
)

// TplType 模板层抽象类型。
type TplType struct {
	Name     string
	Kind     TplTypeKind
	Element  *TplType
	Key      *TplType
	Value    *TplType
	Nullable bool
	// IsList is retained for compatibility with older hand-built template
	// models. Converted nodes use Kind == TplKindList and Element.
	IsList bool
}

// TplStructField 结构体字段。
type TplStructField struct {
	Name string
	Type TplType
	Tag  string
	Note string
}

// TplStruct 结构体定义。
type TplStruct struct {
	Name   string
	Fields []TplStructField
	Note   string
}

// TplEnumChild 枚举成员。
type TplEnumChild struct {
	ID   uint8
	Name string
	Note string
}

// TplEnum 枚举定义。
type TplEnum struct {
	Name     string
	Children []TplEnumChild
	Note     string
}

// TplApiArg API 参数。
type TplApiArg struct {
	Name string
	Type TplType
}

// TplApi API 定义。
type TplApi struct {
	Name   string
	Args   []TplApiArg
	Result TplType
	Note   string
}

// TplSchema 模板后端输入。
type TplSchema struct {
	Structs []TplStruct
	Enums   []TplEnum
	Apis    []TplApi
	Note    string
}

func fromIRSchema(src *IRSchema) *TplSchema {
	if src == nil {
		return &TplSchema{}
	}

	dst := &TplSchema{Note: src.Note}
	dst.Structs = convertStructs(src.Structs)
	dst.Enums = convertEnums(src.Enums)
	dst.Apis = convertAPIs(src.APIs)
	return dst
}

func convertStructs(items []IRStruct) []TplStruct {
	if len(items) == 0 {
		return nil
	}

	out := make([]TplStruct, 0, len(items))
	for _, it := range items {
		out = append(out, TplStruct{
			Name:   it.Name,
			Fields: convertFields(it.Fields),
			Note:   it.Note,
		})
	}
	return out
}

func convertFields(items []IRField) []TplStructField {
	if len(items) == 0 {
		return nil
	}

	out := make([]TplStructField, 0, len(items))
	for _, it := range items {
		out = append(out, TplStructField{
			Name: it.Name,
			Type: convertType(it.Type),
			Tag:  it.Tag,
			Note: it.Note,
		})
	}
	return out
}

func convertEnums(items []IREnum) []TplEnum {
	if len(items) == 0 {
		return nil
	}

	out := make([]TplEnum, 0, len(items))
	for _, it := range items {
		out = append(out, TplEnum{
			Name:     it.Name,
			Children: convertEnumMembers(it.Members),
			Note:     it.Note,
		})
	}
	return out
}

func convertEnumMembers(items []IREnumMember) []TplEnumChild {
	if len(items) == 0 {
		return nil
	}

	out := make([]TplEnumChild, 0, len(items))
	for _, it := range items {
		out = append(out, TplEnumChild{ID: it.ID, Name: it.Name, Note: it.Note})
	}
	return out
}

func convertAPIs(items []IRAPI) []TplApi {
	if len(items) == 0 {
		return nil
	}

	out := make([]TplApi, 0, len(items))
	for _, it := range items {
		out = append(out, TplApi{
			Name:   it.Name,
			Args:   convertAPIArgs(it.Args),
			Result: convertType(it.Result),
			Note:   it.Note,
		})
	}
	return out
}

func convertAPIArgs(items []IRAPIArg) []TplApiArg {
	if len(items) == 0 {
		return nil
	}

	out := make([]TplApiArg, 0, len(items))
	for _, it := range items {
		out = append(out, TplApiArg{Name: it.Name, Type: convertType(it.Type)})
	}
	return out
}

func convertType(t IRType) TplType {
	kind := TplKindBase
	switch t.Kind {
	case IRKindStruct:
		kind = TplKindStruct
	case IRKindEnum:
		kind = TplKindEnum
	case IRKindNil:
		return TplType{Name: "nil", Kind: TplKindNil}
	case IRKindList:
		var elem TplType
		if t.Element != nil {
			elem = convertType(*t.Element)
		}
		return TplType{Kind: TplKindList, Element: &elem, IsList: true, Nullable: t.Nullable}
	case IRKindMap:
		var key, value TplType
		if t.Key != nil {
			key = convertType(*t.Key)
		}
		if t.Value != nil {
			value = convertType(*t.Value)
		}
		return TplType{Kind: TplKindMap, Key: &key, Value: &value, Nullable: t.Nullable}
	}
	return TplType{Name: t.Name, Kind: kind, IsList: t.IsList, Nullable: t.Nullable}
}

func isTplList(t TplType) bool { return t.Kind == TplKindList || t.IsList }

func isTplMap(t TplType) bool { return t.Kind == TplKindMap }

func needsNullBitmap(t TplType) bool {
	if !t.Nullable {
		return false
	}
	switch t.Kind {
	case TplKindEnum, TplKindStruct:
		return true
	case TplKindBase:
		return t.Name != "text" && t.Name != "bin"
	default:
		return false
	}
}

func nullableBitmapFields(st TplStruct) []int {
	fields := make([]int, 0, len(st.Fields))
	for index, field := range st.Fields {
		if needsNullBitmap(field.Type) {
			fields = append(fields, index)
		}
	}
	return fields
}

func nullableBitIndex(st TplStruct, fieldIndex int) int {
	bit := 0
	for index := 0; index < fieldIndex; index++ {
		if needsNullBitmap(st.Fields[index].Type) {
			bit++
		}
	}
	return bit
}

// tplElement unwraps a container element for legacy list codec helpers. It
// also accepts the pre-recursive IsList representation used by older tests.
func tplElement(t TplType) TplType {
	if t.Kind == TplKindList && t.Element != nil {
		return *t.Element
	}
	if t.IsList {
		t.IsList = false
	}
	return t
}
