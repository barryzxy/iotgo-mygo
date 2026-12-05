package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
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
func Spoiler(c *ui.Context, o SpoilerOptions, body func()) ui.Element {
	t := c.Theme()
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(t.Space(2)).AlignItems(ui.Start)
	expanded := o.Expanded
	if expanded == nil {
		expanded = ui.Local(root, "expanded", func() bool { return false })
	}
	limit := o.MaxHeight
	if limit <= 0 {
		limit = theme.Scale(c, 96)
	}
	// height is the body's laid-out size, which its paint records.
	height := ui.Local(root, "height", func() float32 { return 0 })
	overflows := *height > limit+spoilerSlack
	open := float32(0)
	if *expanded {
		open = 1
	}
	open = root.AnimateTo(spoilerOpenKey{}, open, theme.Anim(theme.MotionReveal))
	return root.Children(func() {
		view := ui.Column(c).AlignSelf(ui.Stretch).MinWidth(0).AlignItems(ui.Stretch).Clip()
		// The cut moves between clamp and content height, dropped once open.
		switch {
		case open <= 0:
			view.MaxHeight(limit)
		case open < 1:
			view.MaxHeight(limit + max(*height-limit, 0)*open)
		}
		// The cut fades the last lines out, not slicing through one; the
		// mask clears as the content opens and works on any surface.
		if overflows && open < 1 {
			black := ui.RGB(0, 0, 0)
			from := max(1-theme.Scale(c, theme.Effects().FadeEdge)/limit, 0)
			view.MaskLinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: black, At: from * (1 - open)}, {Color: black.Alpha(open), At: 1},
			}})
		}
		view.Children(func() {
			ui.Column(c).Shrink(0).MinWidth(0).AlignItems(ui.Stretch).
				Draw(func(_ *ui.Painter, r ui.Rect) {
					was := *height
					*height = r.H
					// Only a change of fit needs the view built again.
					if (r.H > limit+spoilerSlack) != (was > limit+spoilerSlack) {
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
		toggle := ui.ButtonBase(c).AlignSelf(ui.Start).Radius(t.Radius).Padding(t.Space(1))
		fg := t.Accent
		if toggle.Hovered() {
			fg = t.AccentHover
		}
		kit.Press(toggle).TextColor(toggle.AnimateColor("fg", fg, ui.Snappy)).
			Label(label).Role(ui.RoleButton).Expanded(*expanded).Controls(view).
			Children(func() { ui.Text(c, label).SingleLine() })
		if kit.Clicked(toggle, sound.Tap) {
			*expanded = !*expanded
		}
	})
}
