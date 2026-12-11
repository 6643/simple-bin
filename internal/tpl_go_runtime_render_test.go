package internal

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestGoRuntimeRendersMapBodyHelpers(t *testing.T) {
	source := renderGoRuntimeSource()
	for _, required := range []string{
		"func SizeMapBody[K comparable, V any]",
		"func SetMapBody[K comparable, V any]",
		"func GetMapBody[K comparable, V any]",
		"distinct map keys have identical encoded bytes",
		"duplicate decoded map key",
	} {
		if !strings.Contains(source, required) {
			t.Errorf("runtime source is missing %q", required)
		}
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "runtime.go", source, parser.AllErrors); err != nil {
		t.Fatalf("runtime source does not parse: %v", err)
	}
}
