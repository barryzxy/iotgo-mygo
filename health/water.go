package health

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WaterOptions word the card; Size is millilitres per glass.
type WaterOptions struct {
	Title, Of, Glass, Add string
	Size                  int
}

// Water fills glasses toward a goal; cue Pop.
func Water(glasses *int, goal int, o WaterOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Water")
	if o.Size == 0 {
		o.Size = 250
	}
	if glasses == nil || goal < 1 || goal > 12 || *glasses < 0 || *glasses > 12 || o.Size < 1 || o.Size > 2000 {
		panic(fmt.Sprintf("health: Water %q needs a goal and glasses of 0 to 12, and a glass of 1 to 2000 ml", o.Title))
	}
	def(&o.Of, "%s of %s ml")
	def(&o.Glass, "Glass %d")
	def(&o.Add, "Add a glass")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	set := func(n int) {
		*glasses = n
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("Water", "glasses", "count", n)
	}
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile("droplets", s.Palette.Accent, t.Space(11))
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(1.05)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf(o.Of, number(*glasses*o.Size), number(goal*o.Size))).Style(s.FontSize(t.Rem(1.05)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true)).ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5)))
		row.Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i := range max(goal, *glasses) {
				full := i < *glasses
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Glass, i+1)).Checked(full).Size(t.Space(9), t.Space(12)).Style(s.NoShrink(true)))
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				level := b.AnimateTo("level", unit(full), ui.Bouncy)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				hover := b.AnimateTo("hover", unit(b.Hovered()), ui.Snappy)
				b.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
					var glass ui.Path
					inset := r.W * 0.12
					glass.MoveTo(r.X+inset*0.5, r.Y+r.H*0.08).LineTo(r.X+r.W-inset*0.5, r.Y+r.H*0.08).
						LineTo(r.X+r.W-inset, r.Y+r.H*0.94).LineTo(r.X+inset, r.Y+r.H*0.94)
					glass.Close()
					fill := r.H * 0.86 * max(0, min(1, level))
					p.Clip(ui.Rect{X: r.X, Y: r.Y + r.H*0.94 - fill, W: r.W, H: fill}, 0, func() { p.FillPath(&glass, s.Palette.Accent.Alpha(0.75)) })
					p.StrokePath(&glass, t.Space(0.5), t.Border.Mix(t.Accent, 0.4+0.6*hover))
				}))
				b.OnClick(func() {
					n := i + 1
					if full {
						n = i
					}
					set(n)
				})
			}
		})
		c.Key("add")
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		add := kit.Press(ui.ButtonBase().Label(o.Add).Style(s.Width(s.Fill), s.Padding(t.Space(2), 0), s.Radius(999)).Disabled(*glasses >= 12))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		add.Background(add.AnimateColor("bg", s.Palette.Accent.Alpha(0.1).Mix(s.Palette.Accent.Alpha(0.2), unit(add.Hovered())), ui.Snappy)).TextColor(s.Palette.Accent)
		add.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				glyph("plus", 16)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Add).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if add.Clicked() && *glasses < 12 {
			set(*glasses + 1)
		}
	})
	return root
}
