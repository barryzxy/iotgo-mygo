package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ClampOptions tune a Clamp.
type ClampOptions struct {
	// More and Less label the toggle.
	More, Less string
}

// Clamp limits text lines and springs when toggled.
func Clamp(text string, lines int, open *ui.Signal[bool], o ClampOptions) ui.Element {
	c := ui.Current()
	if lines <= 0 || open == nil {
		panic("typography: Clamp needs lines and open")
	}
	if o.More == "" {
		o.More = "More"
	}
	if o.Less == "" {
		o.Less = "Less"
	}
	t := ui.Untrack(c.Theme)
	spring := ui.Snappy
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), ui.Animate(&ui.Transition{Animation: spring, Size: true}))
	return root.Children(func() {
		// 截断与放开是两个元素：s.MaxLines 收 int，0 不是「不限行」而是真的截成 0 行，
		// 解不开，只能换分支；换分支时旧那份走 Exit、新那份现做，正合 ui.Show 的语义。
		ui.Show(func() bool { return !open.Get() }, func() {
			ui.Text(text).Style(s.Width(s.Fill), s.MaxLines(lines))
		}, func() {
			ui.Text(text).Style(s.Width(s.Fill))
		})
		// 按钮常在场，只是换个说法：文案交给 ui.Text 跟着信号读，切换就不必重建元素，
		// ContentTransition 还能把两个词之间的变化补成动画。
		button := ui.ButtonBase().Style(s.AlignSelf(s.Start), s.Padding(t.Space(1), 0), s.TextColor(s.Palette.Accent))
		kit.Press(button).Children(func() {
			ui.Text(func() string {
				if open.Get() {
					return o.Less
				}
				return o.More
			}).ContentTransition(ui.ContentTransition{})
		})
		kit.Click(button, sound.Toggle, func() {
			open.Set(!open.Peek())
			// SetChanged 在 1.0 不再意味着「重跑视图」，只是替自定义控件补发 OnChange：
			// 谁绑了 root.OnChange，就在那里接到用户这一次开合。
			root.SetChanged()
			kit.Log("Clamp", "toggled", "open", open.Peek())
		})
	})
}
