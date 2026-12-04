package components

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// FormViewProps 配置 FormView 的容器与提交行为。
type FormViewProps struct {
	// Label 是表单容器的无障碍名。
	Label string
	// Columns 是每行字段数（<=1 表示单列纵向堆叠）。
	Columns int
	// SubmitLabel 提交按钮文字；空时使用 "Submit"。
	SubmitLabel string
	// ShowSubmit 是否渲染内置提交按钮。
	ShowSubmit bool
	// ErrorText 显示在表单顶部的整体错误（如服务端返回）。
	ErrorText string
	// OnSubmit 在校验通过后调用；宿主在此做异步保存并在完成时 f.EndSubmit()。
	// 返回 false 表示业务拒绝，FormView 会立即结束提交态。
	OnSubmit func(f *FormState) bool
}

// FormView 按字段类型渲染 FormState 里的控件，显示标签、说明、错误，
// 并内建「提交防重」：提交中按钮禁用且 BeginSubmit 拦截重入。
//
// 校验时机遵循「触碰后才报错」：字段失焦即标 touched；点提交则全部标 touched
// 并整体校验。调用前需 c.Key("form")。
func FormView(c *ui.Context, f *FormState, p FormViewProps) ui.Element {
	if f == nil {
		panic("components.FormView: FormState must not be nil")
	}
	pal := theme.Palette(c)
	col := ui.Column(c).Gap(theme.Space(c, 4)).Grow(1).MinWidth(0).
		Label(orDefaultStr(p.Label, "Form"))
	col.Children(func() {
		if p.ErrorText != "" {
			drawFieldHelp(c, pal, p.ErrorText, true)
		}
		grid := ui.Grid(c).Gap(theme.Space(c, 4)).Grow(1).MinWidth(0)
		cols := p.Columns
		if cols < 1 {
			cols = 1
		}
		grid.Columns(cols)
		grid.Children(func() {
			for _, fl := range f.fields {
				drawFormInput(c, f, fl, cols)
			}
		})
		if p.ShowSubmit {
			drawFormSubmit(c, f, p)
		}
	})
	return col
}

// drawFormInput 渲染单个字段：标签 + 控件 + 说明/错误。
func drawFormInput(c *ui.Context, f *FormState, fl Field, cols int) {
	pal := theme.Palette(c)
	wrapper := ui.Column(c).Gap(theme.Space(c, 1)).MinWidth(0)
	if cols > 1 {
		wrapper.Grow(1)
	} else {
		wrapper.FillWidth()
	}
	wrapper.Children(func() {
		if fl.Label != "" {
			label := fl.Label
			if fl.Required {
				label += " *"
			}
			ui.Text(c, label).FontSize(theme.FontSize(c, 0.9)).FontWeight(500).
				TextColor(pal.Foreground).SingleLine()
		}
		drawFormField(c, f, fl, wrapper)
		err := f.Error(fl.Name)
		showErr := err != "" && f.Touched(fl.Name)
		switch {
		case showErr:
			drawFieldHelp(c, pal, err, true)
		case fl.Description != "":
			drawFieldHelp(c, pal, fl.Description, false)
		}
	})
}

// drawFormField 按类型绘制具体编辑控件，值双向绑定到 FormState。
// anchor 是字段外层容器，用于存放 checkbox/number 的跨帧局部状态。
func drawFormField(c *ui.Context, f *FormState, fl Field, anchor ui.Element) {
	pal := theme.Palette(c)
	name := fl.Name
	// 失焦即标触碰，使校验错误只在用户离开字段后出现。
	touchOnBlur := func(focused bool) {
		if !focused {
			f.SetTouched(name)
			f.validateField(name)
		}
	}
	switch fl.Type {
	case FieldCheckbox:
		local := ui.Local(anchor, "chk-"+name, func() bool { return f.Bool(name) })
		cb := ui.Checkbox(c.Key(name), local, fl.Label).Grow(1).MinWidth(0)
		if fl.Disabled {
			cb.Disabled(true)
		}
		if cb.Changed() {
			f.SetBool(name, *local)
			f.SetTouched(name)
			f.validateField(name)
		}
	case FieldNumber:
		num := ui.Local(anchor, "num-"+name, func() float64 {
			v, _ := strconv.ParseFloat(f.Value(name), 64)
			return v
		})
		step := fl.Step
		if step == 0 {
			step = 1
		}
		ni := ui.NumberInput(c.Key(name), num, fl.Min, fl.Max, step).
			Label(fl.Label).Tooltip(fl.Label).Grow(1).MinWidth(0)
		if fl.Disabled {
			ni.Disabled(true)
		}
		if ni.Changed() {
			f.SetValue(name, strconv.FormatFloat(*num, 'g', -1, 64))
			f.SetTouched(name)
			f.validateField(name)
		}
		touchOnBlur(ni.Focused())
	case FieldTextarea:
		val := f.valuePtr(name)
		ta := ui.TextArea(c.Key(name), val).
			Label(fl.Label).Tooltip(fl.Label).Placeholder(fl.Placeholder).
			MinHeight(64).Grow(1).MinWidth(0).
			Radius(theme.Radius(c, theme.RadiusMd)).Border(1, pal.Border).Background(pal.Card)
		if fl.Disabled {
			ta.Disabled(true)
		}
		if ta.Focused() {
			ta.Border(1, pal.Accent)
		}
		if ta.Changed() {
			f.SetTouched(name)
			f.validateField(name)
		}
		touchOnBlur(ta.Focused())
	case FieldSelect:
		val := f.valuePtr(name)
		ComboBox(c.Key(name), ComboBoxProps{
			Options:     fl.Options,
			Value:       val,
			Label:       fl.Label,
			Placeholder: fl.Placeholder,
			Disabled:    fl.Disabled,
			OnSelect: func(_ []string) {
				f.SetTouched(name)
				f.validateField(name)
			},
		})
	case FieldMask:
		val := f.valuePtr(name)
		MaskInput(c.Key(name), val, MaskInputOptions{
			Mask:        fl.Mask,
			Label:       fl.Label,
			Placeholder: fl.Placeholder,
			Disabled:    fl.Disabled,
			OnSubmit:    func() { f.SetTouched(name); f.validateField(name) },
		})
		// MaskInput 内部已含 TextInput；触碰标记在其提交/变更处不易挂钩，
		// 这里在下一次本字段失焦时补标：借助外层无法直接查焦点，退化为提交时校验。
	default: // FieldText / FieldPassword
		val := f.valuePtr(name)
		if fl.Type == FieldPassword {
			InputPassword(c.Key(name), val, InputPasswordProps{
				Label:       fl.Label,
				Placeholder: fl.Placeholder,
				Disabled:    fl.Disabled,
				OnSubmit:    func() { f.SetTouched(name); f.validateField(name) },
			})
			return
		}
		ti := ui.TextInput(c.Key(name), val).
			Label(fl.Label).Tooltip(fl.Label).Placeholder(fl.Placeholder).
			MinHeight(32).Grow(1).MinWidth(0).Padding(6, 8).
			Radius(theme.Radius(c, theme.RadiusMd)).Border(1, pal.Border).Background(pal.Card)
		if fl.Disabled {
			ti.Disabled(true)
		}
		if ti.Focused() {
			ti.Border(1, pal.Accent)
		}
		if ti.Changed() {
			f.SetTouched(name)
			f.validateField(name)
		}
		touchOnBlur(ti.Focused())
	}
}

// drawFormSubmit 渲染提交按钮，内建防重：提交中禁用并显示进行中文案。
func drawFormSubmit(c *ui.Context, f *FormState, p FormViewProps) {
	pal := theme.Palette(c)
	label := orDefaultStr(p.SubmitLabel, "Submit")
	btn := ui.ButtonBase(c.Key("form-submit")).
		Label(label).Tooltip(label).Shrink(0).AlignSelf(ui.Start).
		Padding(theme.Space(c, 2), theme.Space(c, 4)).
		Radius(theme.Radius(c, theme.RadiusMd)).
		Background(pal.Primary).TextColor(pal.PrimaryFg).
		Cursor(ui.CursorPointer).Disabled(f.Submitting())
	btn.Children(func() {
		ui.Text(c, label).FontWeight(600).SingleLine()
	})
	if btn.Clicked() && !f.Submitting() {
		if !f.Validate() {
			return
		}
		if !f.BeginSubmit() {
			return
		}
		if p.OnSubmit == nil || !p.OnSubmit(f) {
			// 同步完成或被业务拒绝，立即退出提交态。
			f.EndSubmit()
		}
	}
}

// drawFieldHelp 渲染一行说明（muted）或错误（danger）。错误带 Role 让读屏播报。
func drawFieldHelp(c *ui.Context, pal theme.Colors, text string, isError bool) {
	if text == "" {
		return
	}
	e := ui.Text(c, text).FontSize(theme.FontSize(c, 0.8)).Grow(1).MinWidth(0)
	if isError {
		e.TextColor(pal.Danger).Role(ui.RoleAlert)
	} else {
		e.TextColor(pal.MutedForeground)
	}
}
