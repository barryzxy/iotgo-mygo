package account

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThemeMode is the chosen color theme.
type ThemeMode int

const (
	ThemeLight ThemeMode = iota
	ThemeDark
	ThemeSystem
)

// Density is the chosen spacing.
type Density int

const (
	DensityCompact Density = iota
	DensityComfortable
	DensitySpacious
)

// AppearanceOptions word the card.
type AppearanceOptions struct{ Title, Theme, Light, Dark, System, Density, Compact, Comfortable, Spacious string }

// Appearance picks theme and density; cue Select.
func Appearance(mode *ThemeMode, density *Density, o AppearanceOptions) ui.Element {
	c := ui.Current()
	if mode == nil || density == nil || *mode < ThemeLight || *mode > ThemeSystem || *density < DensityCompact || *density > DensitySpacious {
		panic(fmt.Sprintf("account: Appearance %q needs a theme and density in range", o.Title))
	}
	def(&o.Title, "Appearance")
	def(&o.Theme, "Theme")
	def(&o.Light, "Light")
	def(&o.Dark, "Dark")
	def(&o.System, "System")
	def(&o.Density, "Density")
	def(&o.Compact, "Compact")
	def(&o.Comfortable, "Comfortable")
	def(&o.Spacious, "Spacious")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	root.Children(func() {
		head("palette", o.Title, "")
		// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(o.Theme).Style(s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		modes := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5))).Role(ui.RoleRadioGroup)
		modes.Children(func() {
			for i, name := range []string{o.Light, o.Dark, o.System} {
				m := ThemeMode(i)
				on := *mode == m
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(name).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Direction(s.Vertical), s.Gap(t.Space(2)), s.Padding(t.Space(2)), s.Radius(t.Radius)).Checked(on))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())), ui.Snappy))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				b.Border(1, b.AnimateColor("line", t.Border.Mix(t.Accent, unit(on)), ui.Snappy))
				kit.Stagger(modes, b, i).Children(func() {
					preview(m)
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						if on {
							// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
							c.Key("check")
							// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
							kit.Arrive(glyph("circle-check", 14).Style(s.TextColor(s.Palette.Accent)), s.Transform{Scale: 0.4}, 0)
						}
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !on {
					*mode = m
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Appearance", "theme", "mode", i)
				}
			}
		})
		// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(o.Density).Style(s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
		names := []string{o.Compact, o.Comfortable, o.Spacious}
		// TODO(mygo 1.0): .Padding(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		track := ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(0.75)), s.Radius(t.Radius), s.Background(s.Palette.SurfaceHover)).Role(ui.RoleRadioGroup)
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		at := track.AnimateTo("thumb", float32(*density), ui.Snappy)
		pad := t.Space(0.75)
		track.Draw(func(p *ui.Painter, r ui.Rect) {
			w := (r.W - 2*pad) / 3
			p.Fill(ui.Rect{X: r.X + pad + at*w, Y: r.Y + pad, W: w, H: r.H - 2*pad}, s.Palette.Background, t.Radius*0.75)
		})
		track.Children(func() {
			for i, name := range names {
				d := Density(i)
				on := *density == d
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(name).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(t.Space(1.5), t.Space(1)), s.Radius(t.Radius*0.75)).Checked(on))
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.TextColor(b.AnimateColor("ink", t.TextMuted.Mix(t.Text, max(unit(on), unit(b.Hovered()))), ui.Snappy))
				b.Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !on {
					*density = d
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Appearance", "density", "value", i)
				}
			}
		})
	})
	return root
}

// preview draws a tiny window in the mode's colors.
func preview(m ThemeMode) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Height(t.Space(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(14)), s.Radius(t.Radius*0.75), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		paint := func(x, w float32, bg, fg s.Color) {
			p.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, bg, 0)
			p.Fill(ui.Rect{X: x + t.Space(2), Y: r.Y + t.Space(2), W: w*0.5 - t.Space(2), H: t.Space(1.5)}, s.Palette.Accent, 999)
			for k := range 3 {
				y := r.Y + t.Space(5) + float32(k)*t.Space(2.5)
				p.Fill(ui.Rect{X: x + t.Space(2), Y: y, W: w*(0.75-0.15*float32(k)) - t.Space(2), H: t.Space(1)}, fg.Alpha(0.35), 999)
			}
		}
		light, dark := s.Palette.Background, s.Palette.Text
		if t.Dark {
			light, dark = dark, light
		}
		switch m {
		case ThemeLight:
			paint(r.X, r.W, light, dark)
		case ThemeDark:
			paint(r.X, r.W, dark, light)
		default:
			paint(r.X, r.W/2, light, dark)
			paint(r.X+r.W/2, r.W/2, dark, light)
		}
	})
}
