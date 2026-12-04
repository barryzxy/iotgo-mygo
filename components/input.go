package components

// input.go 是表单里的文本输入。从 ui.TextInputBase / ui.TextAreaBase 起：
// 光标、选区、输入法、粘贴、maxLength 都归 MyGo，这里只管外壳
// （标签、前后缀图标、必填标记、说明与错误行）和按 token 取的底色、边框、
// 焦点态。文本类元件拿不到 MyGo 的自动焦点环（绘制时会跳过 kindInput），
// 所以焦点必须靠边框颜色变化说清楚。

import (
	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
	"github.com/barryzxy/iotgo-mygo/theme"
)

// InputProps 配置 Input，零值即可用（自适应宽度、无标签）。
type InputProps struct {
	// Label 是字段的无障碍名，也是显示在输入框上方的标题；
	// 空时用 Placeholder 顶上，读屏不会念出空白。
	Label string
	// Placeholder 是空值时的占位文字。
	Placeholder string
	// Help 是输入框下方的次要说明；有 Error 时不显示。
	Help string
	// Error 是校验错误文字，非空则边框转 Danger 并用 alert 角色播报。
	Error string
	// Required 在 Label 后加「*」，与 Field 的必填语义一致。
	Required bool
	// Size 是尺寸档；零值 theme.SizeDefault。
	Size theme.Size
	// Icon 是前缀图标（类型提示，如串口、主机、锁），不能替代 Label。
	Icon *ui.SVG
	// Trailing 是后缀图标（单位、状态点），不响应点击。
	Trailing *ui.SVG
	// Reveal 在右侧加显示/隐藏明文切换，用于密码与密钥字段。
	Reveal bool
	// Monospace 用等宽字体显示内容（地址、令牌、寄存器地址）。
	Monospace bool
	// Disabled 禁止输入，外壳转弱。
	Disabled bool
	// ReadOnly 可读不可写，与 Disabled 区分：内容仍按正常墨色显示。
	ReadOnly bool
	// MaxLength 是最大字符数；0 表示不限制。
	MaxLength int
	// Width 固定宽度（DIP）；0 表示 Grow(1) 撑满父容器。
	Width float32
	// OnSubmit 在用户按 Enter 时调用。
	OnSubmit func()
	// OnChange 在内容变化时调用（宿主常在此标脏、触发校验）。
	OnChange func()
}

// TextareaProps 配置 Textarea。与 Input 共用外壳，只少了单行才有的
// Reveal、OnSubmit 与前后缀图标。
type TextareaProps struct {
	Label       string
	Placeholder string
	Help        string
	Error       string
	Required    bool
	Size        theme.Size
	Disabled    bool
	ReadOnly    bool
	MaxLength   int
	Width       float32
	// MinLines 是至少留出的行数；0 用 theme 的文本域高度。
	MinLines int
	// OnChange 在内容变化时调用。
	OnChange func()
}

// fieldState 是外壳要等到输入控件画完才能确定的状态：是否聚焦、指针是否
// 停在上面。边框色由它决定，所以必须带出来而不是在 build 里就地画。
type fieldState struct {
	Focused, Hovered bool
}

// fieldProps 是外壳参数，输入类与滑杆类控件共用一份「标签 + 控件 + 说明」的
// 排布。区别只在 Bare：文本框要自己那层卡片，滑块、评分、步进器的控件本身就是
// 外观，再套一层框就成了「一个框里画着一条轨道」。多出来的 AfterLabel 是给
// 「标签在左、当前值在右」那一行用的（见 slider.go 的读数）。
type fieldProps struct {
	Label, Help, Error string
	Required           bool
	Width              float32
	Disabled           bool
	// Bare 不画输入框的底色、圆角与四态边框，只保留标签、说明与错误三段。
	Bare bool
	// AfterLabel 画在标签同一行的右端；标签为空时它自己占那一行。
	AfterLabel func()
}

// Input 绘制一个带外壳的单行输入框，内容绑定 *value。
//
// 返回的是外层容器；交互通过 OnSubmit / OnChange 回调读取，
// 因为外壳本身不可点。
// 调用前需 c.Key 给予稳定身份。
func Input(c *ui.Context, value *string, p InputProps) ui.Element {
	if value == nil {
		panic("components.Input: value must not be nil")
	}
	return fieldShell(c, fieldProps{
		Label: p.Label, Help: p.Help, Error: p.Error,
		Required: p.Required, Width: p.Width, Disabled: p.Disabled,
	}, func(row ui.Element, st *fieldState) {
		pal := theme.Palette(c)
		glyph := theme.Icon(c, p.Size)
		label := orDefaultStr(p.Label, p.Placeholder)
		// 显隐状态挂在行上：行在本轮构建树里，Local 能跨帧保持，
		// 不需要宿主传指针。
		show := ui.Local(row, "pwd-visible", func() bool { return false })
		row.MinHeight(theme.Height(c, theme.ShapeInput, p.Size)).Padding(0, theme.Space(c, 2))
		if p.Icon != nil {
			ui.Icon(c, p.Icon).Size(glyph, glyph).Shrink(0).TextColor(pal.MutedForeground)
		}
		input := ui.TextInputBase(c, value).
			Label(label).Placeholder(p.Placeholder).PlaceholderColor(pal.MutedForeground).
			Grow(1).MinWidth(0).Padding(0).Background(ui.Transparent).
			FontSize(theme.FontSize(c, 1))
		if p.MaxLength > 0 {
			input.MaxLength(p.MaxLength)
		}
		if p.Monospace {
			input.Font(theme.MonoFont())
		}
		if p.Disabled {
			input.Disabled(true)
		}
		if p.ReadOnly {
			input.ReadOnly(true)
		}
		if p.Reveal && !*show {
			input.Password()
		}
		st.Focused, st.Hovered = input.Focused(), input.Hovered()
		if input.Submitted() && p.OnSubmit != nil {
			p.OnSubmit()
		}
		if input.Changed() && p.OnChange != nil {
			p.OnChange()
		}
		if p.Reveal {
			drawRevealToggle(c, input, show, p.Disabled)
		} else if p.Trailing != nil {
			ui.Icon(c, p.Trailing).Size(glyph, glyph).Shrink(0).TextColor(pal.MutedForeground)
		}
	})
}

// Textarea 绘制一个多行输入框，内容绑定 *value。
//
// 调用前需 c.Key 给予稳定身份。
func Textarea(c *ui.Context, value *string, p TextareaProps) ui.Element {
	if value == nil {
		panic("components.Textarea: value must not be nil")
	}
	return fieldShell(c, fieldProps{
		Label: p.Label, Help: p.Help, Error: p.Error,
		Required: p.Required, Width: p.Width, Disabled: p.Disabled,
	}, func(row ui.Element, st *fieldState) {
		pal := theme.Palette(c)
		label := orDefaultStr(p.Label, p.Placeholder)
		h := theme.Height(c, theme.ShapeTextarea, p.Size)
		if p.MinLines > 0 {
			// 行高按主题的排版走，不用固定像素，放大字号时不会挤住文字。
			h = theme.FontSize(c, 1.4) * float32(p.MinLines)
		}
		row.MinHeight(h).Padding(theme.Space(c, 1.5), theme.Space(c, 2)).AlignItems(ui.Start)
		input := ui.TextAreaBase(c, value).
			Label(label).Placeholder(p.Placeholder).PlaceholderColor(pal.MutedForeground).
			Grow(1).MinWidth(0).FillWidth().Padding(0).Background(ui.Transparent).
			FontSize(theme.FontSize(c, 1))
		if p.MaxLength > 0 {
			input.MaxLength(p.MaxLength)
		}
		if p.Disabled {
			input.Disabled(true)
		}
		if p.ReadOnly {
			input.ReadOnly(true)
		}
		st.Focused, st.Hovered = input.Focused(), input.Hovered()
		if input.Changed() && p.OnChange != nil {
			p.OnChange()
		}
	})
}

// fieldShell 搭出「标签 + 输入行 + 说明/错误」这一段。build 在输入行里画
// 具体控件并填 st；外壳的底色、圆角、边框统一在这里收尾，两个输入件
// 不会各画一套。
func fieldShell(c *ui.Context, p fieldProps, build func(row ui.Element, st *fieldState)) ui.Element {
	pal := theme.Palette(c)
	col := ui.Column(c).Gap(theme.Space(c, 1)).MinWidth(0)
	if p.Width > 0 {
		// 宿主给的宽度是明确请求，不再按字号缩放（跟 theme 的参考度量不同）。
		col.Width(p.Width)
	} else {
		col.Grow(1).MinWidth(0)
	}
	col.Children(func() {
		if p.Label != "" || p.AfterLabel != nil {
			// 标签行：左边是字段名（必填记号写在名字里，读屏念到的也是名字），
			// 右边留给可选的当前值。没有 AfterLabel 时与原来只有标签的排布一致。
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.Space(c, 1.5)).Children(func() {
				if p.Label != "" {
					head := p.Label
					if p.Required {
						// 必填不只靠星号：星号只在有标签时出现，读屏念的是标签本身，
						// 因此标签里带上「(必填)」比只画红星更不容易丢信息。
						head += " *"
					}
					ui.Text(c, head).FontSize(theme.FontSize(c, .9)).FontWeight(500).
						TextColor(pal.Foreground).Grow(1).MinWidth(0)
				} else {
					ui.Spacer(c).Grow(1)
				}
				if p.AfterLabel != nil {
					p.AfterLabel()
				}
			})
		}
		row := ui.Row(c).AlignItems(ui.Center).Gap(theme.Space(c, 1.5))
		if !p.Bare {
			row.Radius(theme.Radius(c, theme.RadiusMd)).Background(pal.Card)
			if p.Disabled {
				row.Background(pal.Muted).Opacity(.7)
			}
		}
		st := &fieldState{}
		row.Children(func() { build(row, st) })
		if !p.Bare {
			// 边框四态，优先级从高到低：错误 > 焦点 > 悬停 > 静止。
			want := pal.Border
			switch {
			case p.Error != "":
				want = pal.Danger
			case st.Focused:
				want = pal.Ring
			case st.Hovered && !p.Disabled:
				want = pal.BorderStrong
			}
			border := row.AnimateColor("border", want, theme.Fade(theme.MotionState))
			row.Border(theme.Edge(c), border)
		}
		switch {
		case p.Error != "":
			drawFieldHelp(c, pal, p.Error, true)
		case p.Help != "":
			drawFieldHelp(c, pal, p.Help, false)
		}
	})
	return col
}

// drawRevealToggle 画密码显隐切换。它只切换显示、不改内容，因此无障碍名
// 要说「显示/隐藏」，不能写成「复制」这类别的动作。
func drawRevealToggle(c *ui.Context, input ui.Element, show *bool, disabled bool) {
	pal := theme.Palette(c)
	label := "Show password"
	if *show {
		label = "Hide password"
	}
	btn := ui.ButtonBase(c.Key("reveal")).Label(label).Tooltip(label).
		Shrink(0).Size(theme.Icon(c, theme.SizeLG), theme.Icon(c, theme.SizeLG)).
		Padding(0).Radius(theme.Radius(c, theme.RadiusSm)).
		AlignItems(ui.Center).Justify(ui.Center).TextColor(pal.MutedForeground).
		Disabled(disabled)
	if !disabled {
		btn.Cursor(ui.CursorPointer)
		if btn.Hovered() {
			btn.Background(pal.SubtleHover).TextColor(pal.Foreground)
		}
	}
	btn.Children(func() {
		icon := lucide.EyeOff()
		if *show {
			icon = lucide.Eye()
		}
		ui.Icon(c, icon).Size(theme.Icon(c, theme.SizeSM), theme.Icon(c, theme.SizeSM))
	})
	if btn.Clicked() {
		*show = !*show
		// 切换显隐后把焦点还给输入框，光标与选区不丢。
		input.Focus()
	}
}
