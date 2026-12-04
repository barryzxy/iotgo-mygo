// Package components 收留 CrychicUI 没有对应物的自研件：二维码与快捷键。
//
// 搬入的 CrychicUI 包按能力分包（button / input / display / overlay …），本包只
// 保留差集里剩下的三件——二维码生成渲染、快捷键展示与快捷键录制控件。其余自研
// 组件已由上游同名实现替代，见 NOTICE.md。
package components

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
