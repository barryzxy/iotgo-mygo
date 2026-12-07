// export.go 把发布中的设计语言导出成可移植快照，供 Web 端与桌面同源：
// 数值来自语言里的参考 DIP（不随设备字号缩放），颜色来自传入的 ui.Theme。
// 纯函数、只用标准库与 ui，便于离屏生成 tokens.json / tokens.css。
package theme

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TypeToken 是一个字阶角色未缩放的排版值（DIP）。
type TypeToken struct {
	Size   float32 `json:"size"`
	Line   float32 `json:"line"`
	Weight int     `json:"weight"`
	Font   string  `json:"font"`
}

// ShadowToken 是一层投影，坐标为 DIP，颜色为十六进制。
type ShadowToken struct {
	X      float32 `json:"x"`
	Y      float32 `json:"y"`
	Blur   float32 `json:"blur"`
	Spread float32 `json:"spread"`
	Color  string  `json:"color"`
	Inset  bool    `json:"inset,omitempty"`
}

// Tokens 是设计令牌的可移植快照，各 map 的键是 CSS 变量名的末段。
type Tokens struct {
	Dark    bool                 `json:"dark"`
	Radius  map[string]float32   `json:"radius"`
	Space   map[string]float32   `json:"space"`
	Height  map[string]float32   `json:"height"`
	Icon    map[string]float32   `json:"icon"`
	Type    map[string]TypeToken `json:"type"`
	Motion  map[string]float32   `json:"motion"`  // 毫秒
	Effects map[string]float32   `json:"effects"` // 无量纲比例或毫秒
	Colors  map[string]string    `json:"colors,omitempty"`
	Shadow  map[string]string    `json:"shadow,omitempty"` // 组好的 CSS box-shadow
}

// roleNames 把字阶角色映射成稳定的短名，供 JSON 键与 CSS 变量名复用。
var roleNames = []struct {
	role Role
	name string
}{
	{RoleXS, "xs"}, {RoleSM, "sm"}, {RoleBody, "body"}, {RoleLG, "lg"}, {RoleXL, "xl"},
	{RoleH1, "h1"}, {RoleH2, "h2"}, {RoleH3, "h3"}, {RoleH4, "h4"}, {RoleH5, "h5"}, {RoleH6, "h6"},
	{RoleCode, "code"}, {RoleLabel, "label"}, {RoleHelp, "help"},
}

// colorNames 把 ui.Theme 的语义色字段映射成短名。
var colorNames = []struct {
	key string
	get func(*ui.Theme) style.Color
}{
	{"background", func(t *ui.Theme) style.Color { return t.Background }},
	{"surface", func(t *ui.Theme) style.Color { return t.Surface }},
	{"surface-hover", func(t *ui.Theme) style.Color { return t.SurfaceHover }},
	{"surface-pressed", func(t *ui.Theme) style.Color { return t.SurfacePressed }},
	{"border", func(t *ui.Theme) style.Color { return t.Border }},
	{"text", func(t *ui.Theme) style.Color { return t.Text }},
	{"text-muted", func(t *ui.Theme) style.Color { return t.TextMuted }},
	{"accent", func(t *ui.Theme) style.Color { return t.Accent }},
	{"accent-hover", func(t *ui.Theme) style.Color { return t.AccentHover }},
	{"accent-pressed", func(t *ui.Theme) style.Color { return t.AccentPressed }},
	{"accent-text", func(t *ui.Theme) style.Color { return t.AccentText }},
	{"danger", func(t *ui.Theme) style.Color { return t.Danger }},
	{"warning", func(t *ui.Theme) style.Color { return t.Warning }},
	{"success", func(t *ui.Theme) style.Color { return t.Success }},
	{"selection", func(t *ui.Theme) style.Color { return t.Selection }},
	{"focus", func(t *ui.Theme) style.Color { return t.Focus }},
	{"inverse", func(t *ui.Theme) style.Color { return t.Inverse }},
	{"inverse-text", func(t *ui.Theme) style.Color { return t.InverseText }},
	{"scrollbar", func(t *ui.Theme) style.Color { return t.Scrollbar }},
}

// ExportTokens 从发布中的设计语言构建快照；theme 非 nil 时附带其颜色与明暗，
// 圆角基准在语言未设时回落到它。传 nil 得到设备无关的纯度量/字阶/动效令牌。
func ExportTokens(t *ui.Theme) Tokens {
	lang := Current()
	tk := Tokens{
		Radius:  exportRadii(lang, t),
		Space:   exportSpace(lang, t),
		Height:  exportHeights(lang.Metrics),
		Icon:    exportIcons(lang.Metrics),
		Type:    exportType(lang),
		Motion:  exportMotion(lang.Motion),
		Effects: exportEffects(lang.Effects),
	}
	if t != nil {
		tk.Dark = t.Dark
		tk.Colors = exportColors(t)
		tk.Shadow = exportShadows(lang.Elevation, t.Dark)
	}
	return tk
}

// exportRadii 复刻 RadiiOf 的偏移刻度，但用绝对参考而非某帧的 Context。
func exportRadii(lang Language, t *ui.Theme) map[string]float32 {
	base := lang.Metrics.Radius
	if base <= 0 && t != nil && t.Radius > 0 {
		base = t.Radius
	}
	if base <= 0 {
		base = 6
	}
	return map[string]float32{
		"xs": max(0, base-4), "sm": max(0, base-2), "md": base,
		"lg": base + 4, "xl": base + 8, "xxl": base + 14, "full": base + 999,
	}
}

// exportSpace 导出间距单位：base 是 ui.Theme.Spacing 的参考，其余按倍数派生。
func exportSpace(lang Language, t *ui.Theme) map[string]float32 {
	base := lang.Metrics.SpacingBase
	if base <= 0 {
		base = 4
		if t != nil && t.Spacing > 0 {
			base = t.Spacing
		}
	}
	base *= lang.Metrics.Density.Factor()
	return map[string]float32{
		"unit": base, "xs": base / 2, "sm": base, "md": base * 2,
		"lg": base * 3, "xl": base * 4,
	}
}

func exportHeights(m MetricTokens) map[string]float32 {
	return map[string]float32{
		"button-sm": m.HeightButtonSM, "button-md": m.HeightButtonMD, "button-lg": m.HeightButtonLG,
		"input": m.HeightInput, "textarea": m.HeightTextarea, "row": m.HeightRow, "kbd": m.HeightKbd,
		"chip-sm": m.HeightChipSM, "chip-md": m.HeightChipMD, "chip-lg": m.HeightChipLG,
		"badge-sm": m.HeightBadgeSM, "badge-md": m.HeightBadgeMD, "badge-lg": m.HeightBadgeLG,
		"avatar-sm": m.HeightAvatarSM, "avatar-md": m.HeightAvatarMD, "avatar-lg": m.HeightAvatarLG,
	}
}

func exportIcons(m MetricTokens) map[string]float32 {
	return map[string]float32{"xs": m.IconXS, "sm": m.IconSM, "md": m.IconMD, "lg": m.IconLG}
}

func exportType(lang Language) map[string]TypeToken {
	out := make(map[string]TypeToken, len(roleNames))
	for _, rn := range roleNames {
		st, ok := lang.Typography.Roles[rn.role]
		if !ok {
			continue
		}
		line := st.Line
		if line <= 0 {
			line = st.Size * 1.4
		}
		font := lang.Typography.Sans
		switch {
		case st.Mono:
			font = MonoFont()
		case st.Heading:
			font = HeadingFont()
		}
		out[rn.name] = TypeToken{Size: st.Size, Line: line, Weight: st.Weight, Font: font}
	}
	return out
}

func exportMotion(m MotionTokens) map[string]float32 {
	return map[string]float32{
		"state":  float32(m.State.Seconds() * 1000),
		"reveal": float32(m.Reveal.Seconds() * 1000),
		"shift":  float32(m.Shift.Seconds() * 1000),
		"roll":   float32(m.Roll.Seconds() * 1000),
		"page":   float32(m.Page.Seconds() * 1000),
		"popup":  float32(m.Popup.Seconds() * 1000),
		"dialog": float32(m.Dialog.Seconds() * 1000),
		"drawer": float32(m.Drawer.Seconds() * 1000),
		"resize": float32(m.Resize.Seconds() * 1000),
	}
}

func exportEffects(fx EffectTokens) map[string]float32 {
	return map[string]float32{
		"popup-scale": fx.PopupScale,
		"backdrop":    fx.BackdropOpacity, "backdrop-media": fx.BackdropOpacityMedia,
		"fade-edge":  fx.FadeEdge,
		"spinner-ms": float32(fx.SpinnerPeriod.Seconds() * 1000),
		"sweep-ms":   float32(fx.SweepPeriod.Seconds() * 1000), "sweep-band": fx.SweepBand,
		"loading-delay-ms": float32(fx.LoadingDelay.Seconds() * 1000),
		"refresh-opacity":  fx.RefreshOpacity,
		"shimmer-ms":       float32(fx.ShimmerPeriod.Seconds() * 1000),
		"shimmer-peak":     fx.ShimmerPeak, "shimmer-peak-dark": fx.ShimmerPeakDark,
		"thumb-press": fx.ThumbPressScale, "hover-keep": fx.HoverKeep,
		"soft": fx.SoftAlpha, "soft-dark": fx.SoftAlphaDark,
		"subtle": fx.SubtleAlpha, "subtle-hover": fx.SubtleHoverAlpha, "subtle-press": fx.SubtlePressAlpha,
		"selected": fx.SelectedAlpha,
	}
}

func exportColors(t *ui.Theme) map[string]string {
	out := make(map[string]string, len(colorNames))
	for _, cn := range colorNames {
		out[cn.key] = hexColor(cn.get(t))
	}
	return out
}

// exportShadows 按明暗挑一层，组成可直接用的 CSS box-shadow 串。
func exportShadows(elev Elevation, dark bool) map[string]string {
	pick := func(s Shadows) []Shadow {
		if dark {
			return s.Dark
		}
		return s.Light
	}
	return map[string]string{
		"resting": boxShadow(pick(elev.Resting)),
		"field":   boxShadow(pick(elev.Field)),
		"overlay": boxShadow(pick(elev.Overlay)),
		"tooltip": boxShadow(pick(elev.Tooltip)),
		"panel":   boxShadow(pick(elev.Panel)),
	}
}

// boxShadow 把投影层拼成 CSS box-shadow 值；inset 层带 inset 关键字。
func boxShadow(sh []Shadow) string {
	parts := make([]string, 0, len(sh))
	for _, s := range sh {
		b := fmt.Sprintf("%.4gpx %.4gpx %.4gpx", s.X, s.Y, s.Blur)
		if s.Spread != 0 {
			b += fmt.Sprintf(" %.4gpx", s.Spread)
		}
		b += " " + cssColor(s.Color)
		if s.Inset {
			b = "inset " + b
		}
		parts = append(parts, b)
	}
	return strings.Join(parts, ", ")
}

// hexColor 是不透明时 #rrggbb、否则 #rrggbbaa 的十六进制串。
func hexColor(c style.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A)
}

// cssColor 是带透明度时才用 rgba 的颜色，方便浏览器直接读。
func cssColor(c style.Color) string {
	if c.A == 255 {
		return hexColor(c)
	}
	return fmt.Sprintf("rgba(%d, %d, %d, %.3g)", c.R, c.G, c.B, float64(c.A)/255)
}

// JSON 返回缩进两格、键有序的令牌 JSON。
func (tk Tokens) JSON() ([]byte, error) {
	return json.MarshalIndent(tk, "", "  ")
}

// CSS 返回 :root 块内的 CSS 自定义属性文本；prefix 是变量名前缀（如 "iotgo"）。
// 键排序保证输出稳定，map 的随机遍历不会影响结果。
func (tk Tokens) CSS(prefix string) string {
	if prefix == "" {
		prefix = "iotgo"
	}
	var b strings.Builder
	writeVars := func(group string, vals map[string]float32, unit string) {
		for _, k := range slices.Sorted(maps.Keys(vals)) {
			fmt.Fprintf(&b, "  --%s-%s-%s: %.4g%s;\n", prefix, group, k, vals[k], unit)
		}
	}
	writeColorVars := func(group string, vals map[string]string) {
		for _, k := range slices.Sorted(maps.Keys(vals)) {
			fmt.Fprintf(&b, "  --%s-%s-%s: %s;\n", prefix, group, k, vals[k])
		}
	}
	writeVars("radius", tk.Radius, "px")
	writeVars("space", tk.Space, "px")
	writeVars("height", tk.Height, "px")
	writeVars("icon", tk.Icon, "px")
	writeVars("motion", tk.Motion, "ms")
	writeVars("effect", tk.Effects, "")
	for _, name := range slices.Sorted(maps.Keys(tk.Type)) {
		t := tk.Type[name]
		fmt.Fprintf(&b, "  --%s-font-%s-size: %.4gpx;\n", prefix, name, t.Size)
		fmt.Fprintf(&b, "  --%s-font-%s-line: %.4gpx;\n", prefix, name, t.Line)
		fmt.Fprintf(&b, "  --%s-font-%s-weight: %d;\n", prefix, name, t.Weight)
	}
	writeColorVars("color", tk.Colors)
	writeColorVars("shadow", tk.Shadow)
	return b.String()
}
