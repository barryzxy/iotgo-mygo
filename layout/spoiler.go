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
	// Expanded is the caller-owned flag; nil keeps it with the element.
	Expanded *bool
	// MaxHeight is the collapsed cut, 96 scaled DIPs when zero.
	MaxHeight float32
	// ShowLabel and HideLabel replace the toggle's words.
	ShowLabel, HideLabel string
}

// spoilerOpenKey animates the cut between clamp and full height.
type spoilerOpenKey struct{}

// spoilerSlack keeps a rounding difference from counting as overflow.
const spoilerSlack = 0.5

// Spoiler cuts body at MaxHeight, fading its last lines out, and adds a
// control that shows the rest. Content that fits shows whole, no control.
func Spoiler(o SpoilerOptions, body func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Start))
	expanded := o.Expanded
	if expanded == nil {
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		expanded = ui.Local(root, "expanded", func() bool { return false })
	}
	limit := o.MaxHeight
	if limit <= 0 {
		limit = theme.Scale(96)
	}
	// height is the body's laid-out size, which its paint records.
	height := ui.Local(root, "height", func() float32 { return 0 })
	overflows := *height > limit+spoilerSlack
	open := float32(0)
	if *expanded {
		open = 1
	}
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	open = root.AnimateTo(spoilerOpenKey{}, open, theme.Anim(theme.MotionReveal))
	return root.Children(func() {
		view := ui.Column().Style(s.AlignSelf(s.Stretch), s.MinWidth(0), s.Align(s.Stretch), s.Overflow(s.Clip))
		// The cut moves between clamp and content height, dropped once open.
		switch {
		case open <= 0:
			// TODO(mygo 1.0): .MaxHeight is an attribute now: put s.MaxHeight(…) in the element's Style, given a signal or a function of the state
			view.Style(s.MaxHeight(limit))
		case open < 1:
			// TODO(mygo 1.0): .MaxHeight is an attribute now: put s.MaxHeight(…) in the element's Style, given a signal or a function of the state
			view.Style(s.MaxHeight(limit + max(*height-limit, 0)*open))
		}
		// The cut fades the last lines out, not slicing through one; the
		// mask clears as the content opens and works on any surface.
		if overflows && open < 1 {
			black := s.RGB(0, 0, 0)
			from := max(1-theme.Scale(theme.Effects().FadeEdge)/limit, 0)
			// TODO(mygo 1.0): masks are el.Mask(ui.Mask{Image: ui.LinearGradient{…}}) in 1.0
			// TODO(mygo 1.0): .Alpha is not in 1.0: see docs/ui/migration.md
			view.MaskLinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: black, At: from * (1 - open)}, {Color: black.Alpha(open), At: 1},
			}})
		}
		view.Children(func() {
			ui.Column().Style(s.NoShrink(true), s.MinWidth(0), s.Align(s.Stretch)).
				Draw(func(_ *ui.Painter, r ui.Rect) {
					was := *height
					*height = r.H
					// Only a change of fit needs the view built again.
					if (r.H > limit+spoilerSlack) != (was > limit+spoilerSlack) {
						// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
						c.Invalidate()
					}
				}).Children(body)
		})
		if !overflows {
			return
		}
		// Focus inside opens it: a control below the cut must not hold the
		// keyboard unseen, and MyGo only reports focus is within.
		if !*expanded && view.FocusWithin() {
			*expanded = true
			// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
			c.AnimationFrame()
		}
		label := o.ShowLabel
		if label == "" {
			label = "Show more"
		}
		if *expanded {
			label = o.HideLabel
			if label == "" {
				label = "Show less"
			}
		}
		// It looks like a link but shows content in place, so it is a
		// button: Space works too, and it announces the expanded state.
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		toggle := ui.ButtonBase().Style(s.AlignSelf(s.Start), s.Radius(t.Radius), s.Padding(t.Space(1)))
		fg := s.Palette.Accent
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if toggle.Hovered() {
			fg = s.Palette.AccentHover
		}
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): .TextColor(toggle.AnimateColor("fg", fg, ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Press(toggle).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get)).
			Label(label).Role(ui.RoleButton).Expanded(*expanded).Controls(view).
			Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
		kit.Click(toggle, sound.Tap, func() {
			*expanded = !*expanded
		})
	})
}
