package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StepDialogOptions tune a StepDialog.
type StepDialogOptions struct {
	Back, Next, Done string
	// Count formats the step and total.
	Count string
}

// StepDialog pages through steps; page builds step i.
func StepDialog(title string, steps []string, step *int, open *bool, page func(i int), o StepDialogOptions) ui.Element {
	c := ui.Current()
	if title == "" || len(steps) == 0 || step == nil || open == nil || page == nil || !valid(*step, len(steps)) {
		panic(fmt.Sprintf("overlay: StepDialog %q needs steps, a step, open and a page", title))
	}
	for _, s := range steps {
		if s == "" {
			panic(fmt.Sprintf("overlay: StepDialog %q steps need names", title))
		}
	}
	def(&o.Back, "Back")
	def(&o.Next, "Next")
	def(&o.Done, "Done")
	def(&o.Count, "Step %d of %d")
	t := ui.Untrack(c.Theme)
	root := ui.Box()
	// 当前步要跟着宿主 *step 动：视图只装配一次，装配时读一遍 *step 只会把
	// 第一页焊死，所以照 hostOpen 的办法把它镜像成信号（宿主自己的写入由轮询
	// 带回来），页签、页名与按钮都读这个信号。
	at := hostInt(root, step)
	last := len(steps) - 1
	turn := func(to int) {
		if !valid(to, len(steps)) {
			return
		}
		at.Set(to)
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("StepDialog", "step", "index", to)
	}
	var openSig *leaving
	openSig = dialog(root, hostOpen(root, open), t.Space(110), dialogOpts{Label: title}, func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.1)))
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1))).Children(func() {
			for i := range steps {
				bar := ui.Box().Style(style.Grow(1), style.Height(t.Space(1)), style.Radius(999)).Key(i)
				// 走到没走到，读在绑定里：折进装配时算好的那份颜色就不会再变。
				bar.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(t.Accent, unit(i <= at.Get())) }, ui.Snappy).Get))
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(func() string { return fmt.Sprintf(o.Count, at.Get()+1, len(steps)) }).Style(style.TextColor(style.Palette.TextMuted), style.FontSize(t.Rem(0.8)))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(func() string { return steps[at.Get()] }).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.8))).ContentTransition(ui.ContentTransition{})
		})
		kit.Slide(at, func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// 这一页按当时的步数建，建完就不该跟：Slide 在步数变了之后才换页，
			// 所以这里是有意只读一次（Peek），不是漏了绑定。
			ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() { page(at.Peek()) })
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Justify(style.End)).Children(func() {
			// 退一页：第一页上不许退，Disabled 读在绑定里，走到第一页就灰掉。
			back := quiet(o.Back)
			back.Disabled(func() bool { return at.Get() == 0 })
			back.OnClick(func() { turn(at.Get() - 1) })
			// 下一步与完成是两颗不同的钮，得随当前步重挂，所以交给 DynamicOn。
			ui.DynamicOn(at.Get, func(shown int) {
				if shown < last {
					primary(o.Next, style.Palette.Accent, style.Palette.AccentText).OnClick(func() { turn(shown + 1) })
					return
				}
				primary(o.Done, style.Palette.Accent, style.Palette.AccentText).OnClick(func() {
					openSig.Choose()
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("StepDialog", "done")
				})
			})
		})
	})
	// Done 与 dim/Escape 各报一次：前者在上面，后者由底座报。
	moved(openSig.Signal, "StepDialog", nil, nil)
	return root
}
