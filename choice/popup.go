package choice

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var quick = ui.Animation{Duration: 120 * time.Millisecond}

// popupCue keys the face's own last state. It is a type rather than a
// string: SelectBase keeps an "opened" local on the very element styled
// here, so a string key would ride the kernel's own flag.
type popupCue struct{}

// trigger styles a button that opens a popup below it. width is the face's
// own width when the caller pins one: MyGo keeps the larger minimum, so a
// floor above the pinned width widens the box back to it and the row it was
// measured for clips the box away. 0 leaves the box to size itself.
func trigger(b ui.Element, open bool, width float32, content func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// Every popup of this package passes this face, and open already
	// tells whether it is up, so the family is heard opening and leaving.
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	was := ui.Local(b, popupCue{}, func() bool { return false })
	if *was != open {
		*was = open
		if open {
			sound.Play(sound.Open)
		} else {
			sound.Play(sound.Close)
		}
	}
	face := s.Palette.Surface
	switch {
	case b.Pressed():
		face = s.Palette.SurfacePressed
	case b.Hovered():
		face = s.Palette.SurfaceHover
	}
	floor := t.Space(35)
	if width > 0 {
		floor = min(floor, width)
	}
	b.Style(s.Justify(s.SpaceBetween)).Style(s.MinWidth(floor)).Style(s.Gap(t.Space(2))).Style(s.Padding(theme.ControlPadY(), t.Space(3))).Style(s.Radius(t.Radius)).Style(s.Background(ui.AnimateColorTo(func() s.Color { return face }, quick).Get)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	if width > 0 {
		b.Style(s.Width(width))
	}
	return b.Children(func() {
		content()
		chevron := ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		chevron.Style(s.Rotate(ui.AnimateTo(func() float32 { return 180 * unit(open) }, ui.Snappy).Get))
	})
}

// panel styles a popup panel that scales in.
func panel(p ui.Element) ui.Element {
	c := ui.Current()
	t := c.Theme()
	p.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.Padding(t.Space(1))).Style(s.Radius(t.Radius+2)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 20, Spread: 0, Color: kit.Shade(0.18)}))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(p, s.Transform{Y: -4, Scale: 0.96}, 0)
}

// optionList bounds a popup's options and scrolls the rest.
func optionList(fn func()) ui.Element {
	c := ui.Current()
	// TODO(mygo 1.0): .MaxHeight(c.Theme().Space(72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(c.Theme().Space(72))).Children(fn)
}

// entry styles a popup row whose check pops in.
func entry(item ui.Element, label string, chosen, hot bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	bg, fg := s.Color{}, s.Palette.Text
	if hot {
		bg, fg = s.Palette.Accent, s.Palette.AccentText
	}
	item.Style(s.Gap(t.Space(2))).Style(s.Padding(t.Space(1.5), t.Space(2.5))).Style(s.Radius(t.Radius)).Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, quick).Get)).Style(s.TextColor(fg))
	return item.Children(func() {
		ui.Text(label).Style(s.SingleLine(true), s.Grow(1))
		check := ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		k := check.AnimateTo("on", unit(chosen), ui.Bouncy)
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		check.Style(s.ScaleX(k), s.ScaleY(k)).Style(ui.LiveOpacity(min(max(k, 0), 1)))
	})
}
