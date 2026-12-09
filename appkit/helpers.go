// Package appkit 是宿主聚合面：二维码、快捷键展示与录制。
package appkit

// orDefault 在 v <= 0 时返回 fallback；用于配置项的默认值处理。
func orDefault(v, fallback float32) float32 {
	if v > 0 {
		return v
	}
	return fallback
}

// orDefaultStr 在 s 为空时返回 fallback。
func orDefaultStr(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
