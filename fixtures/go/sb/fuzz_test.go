package sb

import (
	"bytes"
	"testing"
)

// FuzzReadHeader 覆盖 header 位的读取与 padding 校验.
// 这里的目标不是"解码成功", 而是"任何输入都不 panic, 且失败时必须返回 error".
func FuzzReadHeader(f *testing.F) {
	f.Add([]byte{0x20}, []byte("xxx")) // 空 seed 也要能跑
	f.Fuzz(func(t *testing.T, data []byte, widths []byte) {
		if len(widths) > 64 {
			widths = widths[:64]
		}
		// 只保留协议允许的 tag 宽度, 否则测的就是"非法宽度"而不是 header 解码.
		normalized := make([]uint8, len(widths))
		for i, w := range widths {
			switch w % 3 {
			case 0:
				normalized[i] = 1
			case 1:
				normalized[i] = 2
			default:
				normalized[i] = 1
			}
		}
		out := make([]uint8, len(normalized))
		bitCount := 0
		for _, w := range normalized {
			bitCount += int(w)
		}
		required := HeaderSize(bitCount)
		input := data
		if len(input) < required {
			input = append(append([]byte{}, input...), make([]byte, required-len(input))...)
		}
		// 不 panic 即为通过; 返回 error 是合法结果.
		_ = ReadHeader(input[:required], normalized, out, "fuzz header")
	})
}

// FuzzGetText 覆盖 text 解码的 state/length 边界.
func FuzzGetText(f *testing.F) {
	f.Add([]byte{0x03, 'l', 'o', 'l'}, uint8(1))
	f.Add([]byte{}, uint8(0))
	f.Add([]byte{0x00}, uint8(2))
	f.Fuzz(func(t *testing.T, data []byte, state uint8) {
		state %= 4
		buf := bytes.NewBuffer(data)
		// 先按 state 声明的长度补齐, 让解码有机会走到格式校验而不是直接 EOF.
		if state == StateU8 && len(data) >= 1 {
			need := 1 + int(data[0])
			if len(data) < need {
				padded := append(append([]byte{}, data...), make([]byte, need-len(data))...)
				buf = bytes.NewBuffer(padded)
			}
		}
		_, _ = GetText(buf, state)
	})
}

// FuzzGetSim 覆盖完整 struct 解码: 一旦解码器对某个 header/body 组合 panic, 这里会暴露.
func FuzzGetSim(f *testing.F) {
	f.Add([]byte{0x00, 0x00, 0x00, 0x00, 0x00})
	f.Add([]byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF})
	f.Fuzz(func(t *testing.T, data []byte) {
		buf := bytes.NewBuffer(data)
		_, _ = ReadSim(buf)
	})
}
