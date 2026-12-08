package feedback

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SuccessState is a drawing check, title and action.
func SuccessState(title, text, action string) (root, act ui.Element) {
	c := ui.Current()
	if title == "" {
		panic("feedback: SuccessState needs a title")
	}
	t := ui.Untrack(c.Theme)
	root = ui.Column().Style(s.AlignSelf(s.Center), s.MaxWidth(t.Space(100)), s.Align(s.Center), s.Gap(t.Space(2)), s.Padding(t.Space(6))).Role(ui.RoleStatus).Label(title)
	sound.Play(sound.Success)
	kit.Log("SuccessState", "shown")
	kit.Arrive(root, s.Transform{Y: t.Space(3)}, 0)
	root.Children(func() {
		d := t.Space(12)
		mark := ui.Box().Style(s.Width(d), s.Height(d)).Style(s.Radius(999), s.Background(s.Palette.Success.Alpha(0.12)), s.Margin(0, 0, t.Space(1), 0))
		drawn := ui.Keyframes(grow, ui.KeyframeOptions{Delay: 120 * time.Millisecond})
		mark.Draw(func(p *ui.Painter, r ui.Rect) {
			var path ui.Path
			path.MoveTo(r.X+r.W*0.3, r.Y+r.H*0.52).LineTo(r.X+r.W*0.45, r.Y+r.H*0.66).LineTo(r.X+r.W*0.71, r.Y+r.H*0.36)
			p.StrokePath(path.Trim(0, drawn.Peek()), t.Space(0.75), s.Palette.Success)
		})
		// Draw 不跟着信号走，所以由 effect 盯着笔画进度、每次推进都要一格重画。
		ui.Effect(func() {
			_ = drawn.Get()
			mark.Repaint()
		})
		ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.15)), s.TextAlign(s.Center))
		if text != "" {
			kit.Muted(text).Style(s.TextAlign(s.Center))
		}
		if action != "" {
			act = button(action, true).Style(s.Margin(t.Space(2), 0, 0, 0))
			kit.Click(act, sound.Tap, func() {
				kit.Log("SuccessState", "action")
			})
		}
	})
	return root, act
}
