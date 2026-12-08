package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SpoilerOptions tune a Spoiler.
type SpoilerOptions struct {
	Expanded             *bool
	MaxHeight            float32
	ShowLabel, HideLabel string
}

const spoilerSlack = 0.5

// Spoiler cuts body at MaxHeight with a show-more control when content overflows.
func Spoiler(o SpoilerOptions, body func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Start))
	show := ui.NewSignal(o.Expanded != nil && *o.Expanded)
	open := ui.AnimateTo(func() float32 { return unit(show.Get()) }, theme.Anim(theme.MotionReveal))
	limit := o.MaxHeight
	if limit <= 0 {
		limit = theme.Scale(96)
	}
	height := ui.NewSignal(float32(0))
	hot := ui.NewSignal(false)
	kit.Settle(root, []float32{height.Peek()}, func() []float32 { return []float32{height.Peek()} })
	return root.Children(func() {
		view := ui.Column().Style(s.AlignSelf(s.Stretch), s.MinWidth(0), s.Align(s.Stretch), s.Overflow(s.Clip))
		// A spoiler whose clipped body took the keyboard opens on its own, as
		// it did back when the whole view was built again for every frame. A
		// Draw is where a question about the present is asked again, and it is
		// asked once only in the end, because `show` says what is settled.
		view.Draw(func(p *ui.Painter, r ui.Rect) {
			if !show.Peek() && view.FocusWithin() {
				show.Set(true)
				if o.Expanded != nil {
					*o.Expanded = true
				}
			}
		})
		view.Style(s.MaxHeight(func() float32 {
			h := height.Get()
			switch {
			case open.Get() >= 1:
				return h
			case open.Get() <= 0:
				return limit
			default:
				return limit + max(h-limit, 0)*open.Get()
			}
		}))
		// The fade along the cut edge is a mask: a mask is set, not
		// bound, so an effect says it again as the height or opening turns.
		ui.Effect(func() {
			h := height.Get()
			op := open.Get()
			if h <= limit+spoilerSlack || op >= 1 {
				view.Mask()
				return
			}
			black := s.RGB(0, 0, 0)
			from := max(1-theme.Scale(theme.Effects().FadeEdge)/limit, 0)
			view.Mask(ui.Mask{Image: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: black, At: from * (1 - op)}, {Color: black.Alpha(op), At: 1},
			}}})
		})
		view.Children(func() {
			ui.Column().Style(s.NoShrink(true), s.MinWidth(0), s.Align(s.Stretch)).
				Draw(func(p *ui.Painter, r ui.Rect) {
					was := height.Peek()
					height.Set(r.H)
					if (r.H > limit+spoilerSlack) != (was > limit+spoilerSlack) {
						p.RepaintNext()
					}
				}).Children(body)
		})
		ui.Show(func() bool { return height.Get() > limit+spoilerSlack }, func() {
			label := func() string {
				if show.Get() {
					if o.HideLabel != "" {
						return o.HideLabel
					}
					return "Show less"
				}
				if o.ShowLabel != "" {
					return o.ShowLabel
				}
				return "Show more"
			}
			toggle := ui.ButtonBase().Style(s.AlignSelf(s.Start), s.Radius(t.Radius), s.Padding(t.Space(1)),
				s.TextColor(func() s.Color {
					if hot.Get() {
						return s.Palette.AccentHover
					}
					return s.Palette.Accent
				}),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			)
			toggle.OnHover(func(in bool) { hot.Set(in) })
			kit.Press(toggle).Label(label).Role(ui.RoleButton).Expanded(show).Controls(view).
				Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
			kit.Click(toggle, sound.Tap, func() {
				show.Set(!show.Get())
				if o.Expanded != nil {
					*o.Expanded = show.Get()
				}
			})
		})
	})
}
