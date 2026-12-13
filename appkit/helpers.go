// Package appkit 是宿主聚合面：二维码、快捷键展示与录制。
//
// 本包只用 MyGo 原生件，不依赖 Onevra、Lobe 或任何业务库。绘制函数不收
// *ui.Context（1.0 用 ui.Current() 取），返回的 ui.Element 只在当前构建轮有效，
// 禁止跨帧保存；持久状态放调用方的模型字段或视图外建好的 ui.Signal，本包不维护
// 全局状态。颜色、圆角与间距一律读主题，本包不调用 SetTheme。交互控件必须携带
// 可访问名称（Label/Tooltip）。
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
