package choice

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThumbsOptions tune a Thumbs.
type ThumbsOptions struct {
	// Up and Down name the buttons; "Helpful", "Not helpful".
	Up, Down string
}

// Thumbs is votes of -1, 0 or 1; thumbs bounce.
func Thumbs(label string, value *int, o ThumbsOptions) ui.Element {
	c := ui.Current()
	if label == "" || value == nil || *value < -1 || *value > 1 {
		panic("choice: Thumbs needs a label and a value from -1 to 1")
	}
	if o.Up == "" {
		o.Up = "Helpful"
	}
	if o.Down == "" {
		o.Down = "Not helpful"
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Gap(t.Space(1)), s.AlignSelf(s.Start)).Label(label).FocusGroup(ui.Horizontal)
	runs := ui.NewSignal(uint64(0))
	bounceAnim := ui.Keyframes(bounce)
	// *value 是普通指针，不跟动：投票同时写进内部信号，颜色才有的可跟。
	choice := ui.NewSignal(*value)
	return root.Children(func() {
		for _, vote := range []int{1, -1} {
			v := vote
			name, glyph, tint := o.Up, "thumbs-up", s.Palette.Success
			if v < 0 {
				name, glyph, tint = o.Down, "thumbs-down", s.Palette.Danger
			}
			on := func() bool { return choice.Get() == v }
			b := ui.ButtonBase().Label(name).Checked(on).Style(s.Width(t.Space(8)), s.Height(t.Space(8)), s.Radius(t.Radius)).Key(v)
			bHot := wireHover(b)
			// 颜色建在体外一次，compute 里读信号，而不是每次重建现造一个跟不动的动画。
			bg := ui.AnimateColorTo(func() s.Color {
				switch {
				case on():
					return tint.Alpha(0.14)
				case bHot.Get():
					return s.Palette.SurfaceHover
				}
				return s.Color{}
			}, quick)
			fg := ui.AnimateColorTo(func() s.Color {
				switch {
				case on():
					return tint
				case bHot.Get():
					return s.Palette.Text
				}
				return s.Palette.TextMuted
			}, quick)
			b.Style(s.Background(bg.Get), s.TextColor(fg.Get), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
			b.Children(func() {
				i := ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				// 弹一下只在点过之后：条件交给 Show，它跟着 runs 变，建件时读一次不算数。
				ui.Show(func() bool { return on() && runs.Get() > 0 }, func() {
					i.Style(s.ScaleX(func() float32 { return bounceAnim.Get() }), s.ScaleY(func() float32 { return bounceAnim.Get() }))
				})
			})
			kit.Click(b, sound.Select, func() {
				wasOn := *value == v
				if wasOn {
					*value = 0
				} else {
					*value = v
					runs.Set(runs.Get() + 1)
					bounceAnim.Play(bounce)
				}
				choice.Set(*value)
				root.SetChanged()
				kit.Log("Thumbs", "voted", "value", *value)
			})
		}
	})
}
