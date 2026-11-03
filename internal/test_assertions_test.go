package internal

import (
	"regexp"
	"strings"
	"testing"
)

// 生成物统一经过 gofmt, 模板里手写的单行 `if ... { return err }` 会被展开成多行,
// 连续声明之间也会出现对齐空格. 断言只关心 token 序列, 不关心换行, 缩进和语句分号,
// 因此比较前把空白折叠为单个空格并删除分号.
var anySpaceRun = regexp.MustCompile(`\s+`)

func squashSpace(text string) string {
	return strings.TrimSpace(anySpaceRun.ReplaceAllString(strings.ReplaceAll(text, ";", " "), " "))
}

func assertContains(t *testing.T, text, want string) {
	t.Helper()
	if strings.Contains(squashSpace(text), squashSpace(want)) {
		return
	}
	t.Fatalf("missing text %q", want)
}

func assertNotContains(t *testing.T, text, want string) {
	t.Helper()
	if !strings.Contains(squashSpace(text), squashSpace(want)) {
		return
	}
	t.Fatalf("unexpected text %q", want)
}
