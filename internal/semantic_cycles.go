package internal

import (
	"fmt"
	"strings"
)

// 结构体之间的引用环没有安全上界:
//   - Go 侧生成的 `DefineStruct` 元数据在包级初始化, 环会导致 `initialization cycle`;
//   - TS 侧的 `struct_x.ts` 互相 import, 环会触发运行期 TDZ (`Cannot access 'x' before initialization`);
//   - 即使两端都能编过, 协议本身没有嵌套深度上限, 解码端会被深递归打爆栈.
//
// 因此这里把"结构体字段直接或间接引用自身"判定为非法, 并在语义阶段报出完整的环路径.
// 注意: 嵌入 (`...Type`) 造成的环由 expandStructFields 先行拦截, 这里只覆盖字段级引用.

// checkStructRefCycles 检测结构体字段引用环.
func checkStructRefCycles(structs []IRStruct) error {
	edges := make(map[string][]string, len(structs))
	for _, st := range structs {
		targets := make([]string, 0, len(st.Fields))
		for _, field := range st.Fields {
			collectStructRefs(field.Type, &targets)
		}
		edges[st.Name] = targets
	}

	const (
		unvisited = iota
		visiting
		done
	)
	state := make(map[string]int, len(structs))
	stack := make([]string, 0, len(structs))

	var walk func(name string) error
	walk = func(name string) error {
		switch state[name] {
		case visiting:
			return cycleError(stack, name)
		case done:
			return nil
		}
		state[name] = visiting
		stack = append(stack, name)
		for _, next := range edges[name] {
			if err := walk(next); err != nil {
				return err
			}
		}
		stack = stack[:len(stack)-1]
		state[name] = done
		return nil
	}

	for _, st := range structs {
		if err := walk(st.Name); err != nil {
			return err
		}
	}
	return nil
}

func collectStructRefs(t IRType, targets *[]string) {
	switch t.Kind {
	case IRKindStruct:
		*targets = append(*targets, t.Name)
	case IRKindList:
		if t.Element != nil {
			collectStructRefs(*t.Element, targets)
		}
	case IRKindMap:
		if t.Key != nil {
			collectStructRefs(*t.Key, targets)
		}
		if t.Value != nil {
			collectStructRefs(*t.Value, targets)
		}
	}
}

// cycleError 用 `a -> b -> a` 的形式报出环, 便于定位.
func cycleError(stack []string, repeated string) error {
	start := 0
	for i, name := range stack {
		if name == repeated {
			start = i
			break
		}
	}
	path := append(append([]string{}, stack[start:]...), repeated)
	return fmt.Errorf("结构体引用环 (协议无嵌套深度上限): %s", strings.Join(path, " -> "))
}
