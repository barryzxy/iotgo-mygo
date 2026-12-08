package overlay

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConfirmPopoverOptions tune a ConfirmPopover.
type ConfirmPopoverOptions struct {
	Question, Yes, No string
	// OnYes runs as the user confirms, before the panel closes. 1.0 的 OnClick
	// 是一个槽位，宿主再往返回的按钮上挂一个就把它顶掉，所以动作从选项进来，
	// 和 ConfirmDialog.Confirmed 一致。
	OnYes func()
}

// ConfirmPopover asks to confirm; yes reports Yes.
func ConfirmPopover(anchor ui.Element, open *bool, o ConfirmPopoverOptions) (root, yes ui.Element) {
	c := ui.Current()
	if open == nil {
		panic("overlay: ConfirmPopover needs open")
	}
	def(&o.Question, "Are you sure?")
	def(&o.Yes, "Yes")
	def(&o.No, "No")
	t := ui.Untrack(c.Theme)
	root = ui.Box()
	openSig := hostOpen(root, open)
	answer := func(said string) {
		openSig.Set(false)
		sound.Play(sound.Tap)
		kit.Log("ConfirmPopover", said)
	}
	ui.PopoverBase(anchor, openSig, func(panel ui.Element) {
		panel.Style(s.Margin(t.Space(1.5), 0, 0, 0)).Style(s.Padding(t.Space(3))).Style(s.Gap(t.Space(2))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0.5, 0))
		kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
		ui.Text(o.Question).Style(s.FontWeight(s.Bold))
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Justify(s.End)).Children(func() {
			quiet(o.No).OnClick(func() {
				answer("no")
			})
			yes = primary(o.Yes, s.Palette.Danger, s.Palette.AccentText)
			// 两颗钮的点击归组件：答完关面板，宿主的动作从 Options 进来。
			yes.OnClick(func() {
				answer("yes")
				if o.OnYes != nil {
					o.OnYes()
				}
			})
		})
	})
	onClosed(openSig, func() { root.SetChanged() })
	moved(openSig, "ConfirmPopover", nil, nil)
	return root, yes
}
