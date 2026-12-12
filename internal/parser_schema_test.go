package internal

import (
	"strings"
	"testing"
)

func TestParseSchema(t *testing.T) {
	input := `
		Status = Ok(0) | Err(1)
		User {
			id u32
			name text
		}
		user.get(id u32) => User
	`
	l := New(input)
	p := NewParser(l)
	s, err := p.ParseSchema()
	if err != nil {
		t.Fatalf("ParseSchema failed: %v", err)
	}
	if len(s.Enums) != 1 || len(s.Structs) != 1 || len(s.APIs) != 1 {
		t.Fatalf("unexpected schema counts: enums=%d structs=%d apis=%d", len(s.Enums), len(s.Structs), len(s.APIs))
	}
}

func TestParseRecursiveGenericTypes(t *testing.T) {
	input := "User {\n" +
		"a list<text>\n" +
		"b map<text, u32>\n" +
		"c list<\n map<text,\n u32>\n>\n" +
		"}\n"
	p := NewParser(New(input))
	s, err := p.ParseSchema()
	if err != nil {
		t.Fatalf("ParseSchema failed: %v", err)
	}
	fields := s.Structs[0].Fields
	if fields[0].Type.Kind != TypeRefList || fields[0].Type.Element == nil || fields[0].Type.Element.Name != "text" {
		t.Fatalf("unexpected list type: %+v", fields[0].Type)
	}
	if fields[1].Type.Kind != TypeRefMap || fields[1].Type.Key.Name != "text" || fields[1].Type.Value.Name != "u32" {
		t.Fatalf("unexpected map type: %+v", fields[1].Type)
	}
	nested := fields[2].Type
	if nested.Kind != TypeRefList || nested.Element == nil || nested.Element.Kind != TypeRefMap {
		t.Fatalf("unexpected nested type: %+v", nested)
	}
	if nested.Element.Key.Name != "text" || nested.Element.Value.Name != "u32" {
		t.Fatalf("unexpected nested map members: %+v", *nested.Element)
	}
}

func TestParseOldListSyntaxRejected(t *testing.T) {
	p := NewParser(New("User {\nitems [text]\n}"))
	if _, err := p.ParseSchema(); err == nil {
		t.Fatal("expected old list syntax to be rejected")
	} else if !strings.Contains(err.Error(), "旧数组类型语法已废弃") {
		t.Fatalf("unexpected old list syntax error: %v", err)
	}
}

func TestParseMalformedGenericTypesRejected(t *testing.T) {
	for _, source := range []string{
		"S {\n  a list<text\n}\n",
		"S {\n  a map<text>\n}\n",
		"S {\n  a map<text,u8,u16>\n}\n",
		"S {\n  a list<text>>\n}\n",
	} {
		t.Run(source, func(t *testing.T) {
			if _, err := NewParser(New(source)).ParseSchema(); err == nil {
				t.Fatalf("accepted malformed generic schema %q", source)
			}
		})
	}
}

func TestParseNullableRecursiveTypes(t *testing.T) {
	p := NewParser(New("" +
		"Entry {\n" +
		"  scalar i8 | nil\n" +
		"  values list<u32 | nil>\n" +
		"  nullable_map map<text, u32 | nil>\n" +
		"  nullable_list list<map<text, u32> | nil>\n" +
		"  optional_map map<text, u32> | nil\n" +
		"}\n"))
	schema, err := p.ParseSchema()
	if err != nil {
		t.Fatalf("ParseSchema failed: %v", err)
	}
	fields := schema.Structs[0].Fields
	if !fields[0].Type.Nullable || fields[0].Type.Name != "i8" {
		t.Fatalf("scalar nullable type = %+v", fields[0].Type)
	}
	if !fields[1].Type.Element.Nullable || fields[1].Type.Element.Name != "u32" {
		t.Fatalf("nullable list element = %+v", fields[1].Type)
	}
	if !fields[2].Type.Value.Nullable || fields[2].Type.Value.Name != "u32" {
		t.Fatalf("nullable map value = %+v", fields[2].Type)
	}
	if !fields[3].Type.Element.Nullable || fields[3].Type.Element.Kind != TypeRefMap {
		t.Fatalf("nullable nested map element = %+v", fields[3].Type)
	}
	if !fields[4].Type.Nullable || fields[4].Type.Kind != TypeRefMap {
		t.Fatalf("nullable map field = %+v", fields[4].Type)
	}
}

func TestParseSchemaMissingBrace(t *testing.T) {
	input := `User { id u32`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
}

func TestParseCommentLineWithoutTrailingNewlineRejected(t *testing.T) {
	input := `// only comment`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "注释行必须以换行结束") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseStructCommentLineWithoutTrailingNewlineRejected(t *testing.T) {
	input := `User {
// only comment`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "注释行必须以换行结束") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseAPIHeaderMultiLineNote(t *testing.T) {
	input := `
	// 第一行
	// 第二行
	user.get_count(page u8) => u8
	`
	l := New(input)
	p := NewParser(l)
	s, err := p.ParseSchema()
	if err != nil {
		t.Fatalf("ParseSchema failed: %v", err)
	}
	if len(s.APIs) != 1 {
		t.Fatalf("unexpected api count: %d", len(s.APIs))
	}
	if s.APIs[0].Note != "第一行\n第二行" {
		t.Fatalf("unexpected api note: %q", s.APIs[0].Note)
	}
}

func TestParseAPITailCommentRejected(t *testing.T) {
	input := `user.get_count(page u8) => u8 // 尾部注释`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "API 注释必须写在定义前") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseAPITailCommentRejectedOnResultNextLine(t *testing.T) {
	input := `user.get_count(page u8) =>
u8 // 尾部注释`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "API 注释必须写在定义前") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseAPIAllowsCommentLineAfterDefinition(t *testing.T) {
	input := `get_count(page u8) => u8
// 第二个 API 注释
get_bin(page u8) => bin`
	l := New(input)
	p := NewParser(l)
	s, err := p.ParseSchema()
	if err != nil {
		t.Fatalf("ParseSchema failed: %v", err)
	}
	if len(s.APIs) != 2 {
		t.Fatalf("unexpected api count: %d", len(s.APIs))
	}
	if s.APIs[1].Note != "第二个 API 注释" {
		t.Fatalf("unexpected api note: %q", s.APIs[1].Note)
	}
}

func TestParseEnumRequiresAssign(t *testing.T) {
	input := `Status = Ok | Err`
	l := New(input)
	p := NewParser(l)
	s, err := p.ParseSchema()
	if err != nil {
		t.Fatalf("ParseSchema failed: %v", err)
	}
	if len(s.Enums) != 1 {
		t.Fatalf("unexpected enum count: %d", len(s.Enums))
	}
}

func TestParseEnumHeaderCommentAccepted(t *testing.T) {
	input := `// 状态定义
Status = Ok(0) | Err(1)`
	l := New(input)
	p := NewParser(l)
	s, err := p.ParseSchema()
	if err != nil {
		t.Fatalf("ParseSchema failed: %v", err)
	}
	if len(s.Enums) != 1 {
		t.Fatalf("unexpected enum count: %d", len(s.Enums))
	}
	if s.Enums[0].Note != "状态定义" {
		t.Fatalf("unexpected enum note: %q", s.Enums[0].Note)
	}
	if len(s.Enums[0].Members) != 2 {
		t.Fatalf("unexpected enum member count: %d", len(s.Enums[0].Members))
	}
}

func TestParseEnumWithoutAssignRejected(t *testing.T) {
	input := `Status | Ok | Err`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "枚举定义必须包含 =") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseEnumInternalRequiresAssign(t *testing.T) {
	l := New(`Status Ok`)
	p := NewParser(l)
	_, err := p.parseEnum("")
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "枚举定义必须包含 =") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseAPIMissingArrowRejected(t *testing.T) {
	input := `user.get_count(page u8) u8`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "API 定义缺少 =>") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseAPIArgNilRejected(t *testing.T) {
	input := `user.set(v nil) => u8`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "nil 仅允许作为 API 返回类型") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseFieldListNilRejected(t *testing.T) {
	input := `User {
items [nil]
}`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "nil 不能作为数组元素类型") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseFieldNilRejected(t *testing.T) {
	input := `User {
v nil
}`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "nil 仅允许作为 API 返回类型") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseStructCommentLineBindsFieldHeadNote(t *testing.T) {
	input := `User {
// 第一行
// 第二行
id u32
}`
	l := New(input)
	p := NewParser(l)
	s, err := p.ParseSchema()
	if err != nil {
		t.Fatalf("ParseSchema failed: %v", err)
	}
	if len(s.Structs) != 1 || len(s.Structs[0].Fields) != 1 {
		t.Fatalf("unexpected schema: %+v", s)
	}
	if s.Structs[0].Fields[0].Note != "第一行\n第二行" {
		t.Fatalf("unexpected field note: %q", s.Structs[0].Fields[0].Note)
	}
}

func TestParseStructEmbeddedFieldWithEllipsisAccepted(t *testing.T) {
	input := `User {
id u32
}
Admin {
...User
role text
}`
	l := New(input)
	p := NewParser(l)
	s, err := p.ParseSchema()
	if err != nil {
		t.Fatalf("ParseSchema failed: %v", err)
	}
	if len(s.Structs) != 2 {
		t.Fatalf("unexpected struct count: %d", len(s.Structs))
	}
	fields := s.Structs[1].Fields
	if len(fields) != 2 {
		t.Fatalf("unexpected field count: %d", len(fields))
	}
	if !fields[0].Embedded || fields[0].Type.Name != "User" || fields[0].Name != "" {
		t.Fatalf("unexpected embedded field: %+v", fields[0])
	}
}

func TestParseStructEmbeddedFieldWithoutEllipsisRejected(t *testing.T) {
	input := `User {
id u32
}
Admin {
User
role text
}`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "字段 User 缺少类型") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseStructInlineFieldCommentRejected(t *testing.T) {
	input := `User {
id u32 // inline
}`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "字段注释必须独占一行并写在字段前") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseStructEmbeddedFieldEllipsisRequiresTypeName(t *testing.T) {
	input := `Admin {
...
role text
}`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "嵌入字段必须写为 ...TypeName") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseAPINamedSingleSegmentAccepted(t *testing.T) {
	input := `get_count(page u8) => u8`
	l := New(input)
	p := NewParser(l)
	s, err := p.ParseSchema()
	if err != nil {
		t.Fatalf("ParseSchema failed: %v", err)
	}
	if len(s.APIs) != 1 || s.APIs[0].Name != "get_count" {
		t.Fatalf("unexpected apis: %+v", s.APIs)
	}
}

func TestParseAPINamedTwoSegmentsAccepted(t *testing.T) {
	input := `user.get_count(page u8) => u8`
	l := New(input)
	p := NewParser(l)
	s, err := p.ParseSchema()
	if err != nil {
		t.Fatalf("ParseSchema failed: %v", err)
	}
	if len(s.APIs) != 1 || s.APIs[0].Name != "user.get_count" {
		t.Fatalf("unexpected apis: %+v", s.APIs)
	}
}

func TestParseAPINamedThreeSegmentsRejected(t *testing.T) {
	input := `a.b.c(page u8) => u8`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "API 名称仅支持 1-2 段") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseEnumMissingPipeBetweenMembersRejected(t *testing.T) {
	input := `Status = Ok Err`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "成员之间缺少 |") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseEnumMemberHeadCommentRejected(t *testing.T) {
	input := `Status =
// 第一行
// 第二行
Ok(0)
| Err(1)`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "枚举仅支持定义前整体注释, 不支持成员注释") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseEnumInlineMemberCommentRejected(t *testing.T) {
	input := `Status = Ok(0) // inline`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "枚举仅支持定义前整体注释, 不支持成员注释") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseEnumCommentAfterPipeRejected(t *testing.T) {
	input := `Status = Ok(0) |
// 成员注释
Err(1)`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "枚举仅支持定义前整体注释, 不支持成员注释") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseStructFieldTagWithoutTypeRejected(t *testing.T) {
	input := `User { id "_id" }`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "缺少类型, 不允许直接写 tag") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseEnumCommaSeparatorRejected(t *testing.T) {
	input := `Status = Ok, Err`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "成员之间仅允许 |") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseEnumNegativeValueRejected(t *testing.T) {
	input := `Status = Ok(-1)`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "未预期字符 '-'") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseEnumValueOverflowRejected(t *testing.T) {
	input := `Status = Ok(256)`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "无效枚举值") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseEnumValueLeadingZeroRejected(t *testing.T) {
	input := `Status = Ok(01)`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "无效枚举值") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseSchemaWithNewLines(t *testing.T) {
	input := `
Status = Ok(0)
    | Err(1)

User {
    id u32
    name text
}

user.get(
    id u32
) => User
`
	l := New(input)
	p := NewParser(l)
	s, err := p.ParseSchema()
	if err != nil {
		t.Fatalf("ParseSchema failed: %v", err)
	}
	if len(s.Enums) != 1 || len(s.Structs) != 1 || len(s.APIs) != 1 {
		t.Fatalf("unexpected schema counts: enums=%d structs=%d apis=%d", len(s.Enums), len(s.Structs), len(s.APIs))
	}
	if len(s.Enums[0].Members) != 2 {
		t.Fatalf("unexpected enum member count: %d", len(s.Enums[0].Members))
	}
	if len(s.Structs[0].Fields) != 2 {
		t.Fatalf("unexpected struct field count: %d", len(s.Structs[0].Fields))
	}
}

func TestParseStructFieldsMustBeOnePerLine(t *testing.T) {
	input := `User { id u32 name text }`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "字段必须独占一行") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseStructCommaMustBeStandaloneLine(t *testing.T) {
	input := `User { id u32, name text }`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "逗号必须独占一行") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseStructFieldLineTrailingCommaRejected(t *testing.T) {
	input := `User {
id u32,
}`
	l := New(input)
	p := NewParser(l)
	_, err := p.ParseSchema()
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "逗号必须独占一行") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseStructStandaloneCommaLineAccepted(t *testing.T) {
	input := `User {
id u32
,
name text
}`
	l := New(input)
	p := NewParser(l)
	s, err := p.ParseSchema()
	if err != nil {
		t.Fatalf("ParseSchema failed: %v", err)
	}
	if len(s.Structs) != 1 {
		t.Fatalf("unexpected struct count: %d", len(s.Structs))
	}
	if len(s.Structs[0].Fields) != 2 {
		t.Fatalf("unexpected field count: %d", len(s.Structs[0].Fields))
	}
	if s.Structs[0].Fields[0].Name != "id" || s.Structs[0].Fields[1].Name != "name" {
		t.Fatalf("unexpected fields: %+v", s.Structs[0].Fields)
	}
}

func TestParseEnumAssignMustBeSameLine(t *testing.T) {
	l := New("Status\n= Ok")
	p := NewParser(l)
	_, err := p.parseEnum("")
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "枚举定义必须包含 =") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseAPINameAndLParenMustBeSameLine(t *testing.T) {
	l := New("user\n(id u8) => u8")
	p := NewParser(l)
	_, err := p.parseAPI("")
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if !strings.Contains(err.Error(), "期望 (") {
		t.Fatalf("unexpected error: %v", err)
	}
}
