package internal

import "fmt"

// Config 控制代码输出行为。
type Config struct {
	GoDir string
	TsDir string
	GoTag string
	// Warn 接收"生成成功但需要人注意"的信息, 例如某个带指纹的 stub 被用户手改过,
	// 因此本轮没有覆盖它. 为 nil 时静默丢弃, 便于测试.
	Warn func(msg string)
}

// warnf 是 Config.Warn 的安全包装.
func (c Config) warnf(format string, args ...any) {
	if c.Warn == nil {
		return
	}
	c.Warn(fmt.Sprintf(format, args...))
}
