package internal

import (
	"strings"
	"testing"
)

func TestRenderDocUsesSbPublicImports(t *testing.T) {
	text := renderDoc(&TplSchema{
		Apis: []TplApi{{
			Name:   "user.get_count",
			Result: TplType{Name: "u8", Kind: TplKindBase},
		}},
	})

	if got := strings.Count(text, "\"your_project/sb\""); got != 2 {
		t.Fatalf("expected Go public import path twice, got %d", got)
	}
	assertContains(t, text, "import * as sb from \"./sb/_.ts\";")
	assertContains(t, text, "client := sb.NewClient")
	assertNotContains(t, text, "\"your_project/go/sb\"")
}

func TestRenderDocUsesGenericTypesAndContainerExamples(t *testing.T) {
	text := renderDoc(&TplSchema{
		Enums:   []TplEnum{{Name: "kind", Children: []TplEnumChild{{Name: "a", ID: 0}}}},
		Structs: []TplStruct{{Name: "item", Fields: []TplStructField{{Name: "values", Type: TplType{Kind: TplKindList, Element: &TplType{Name: "u32", Kind: TplKindBase}}}}}},
		Apis: []TplApi{{Name: "echo", Args: []TplApiArg{
			{Name: "counts", Type: TplType{Kind: TplKindMap, Key: &TplType{Name: "text", Kind: TplKindBase}, Value: &TplType{Name: "u32", Kind: TplKindBase}}},
			{Name: "values", Type: TplType{Kind: TplKindList, Element: &TplType{Kind: TplKindMap, Key: &TplType{Name: "text", Kind: TplKindBase}, Value: &TplType{Name: "u32", Kind: TplKindBase}}}},
			{Name: "by_kind", Type: TplType{Kind: TplKindMap, Key: &TplType{Name: "kind", Kind: TplKindEnum}, Value: &TplType{Kind: TplKindList, Element: &TplType{Name: "text", Kind: TplKindBase}}}},
		}, Result: TplType{Name: "nil", Kind: TplKindNil}}},
	})
	assertContains(t, text, "list<map<text,u32>>")
	assertContains(t, text, "map<kind,list<text>>")
	assertContains(t, text, "map[string]uint32(nil)")
	assertContains(t, text, "new Map()")
}
