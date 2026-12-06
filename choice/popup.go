package choice

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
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
func trigger(c *ui.Context, b ui.Element, open bool, width float32, content func()) ui.Element {
	t := c.Theme()
	// Every popup of this package passes this face, and open already
	// tells whether it is up, so the family is heard opening and leaving.
	was := ui.Local(b, popupCue{}, func() bool { return false })
	if *was != open {
		*was = open
		if open {
			sound.Play(sound.Open)
		} else {
			sound.Play(sound.Close)
		}
	}
	face := t.Surface
	switch {
	case b.Pressed():
		face = t.SurfacePressed
	case b.Hovered():
		face = t.SurfaceHover
	}
	floor := t.Space(35)
	if width > 0 {
		floor = min(floor, width)
	}
	b.Justify(ui.SpaceBetween).MinWidth(floor).Gap(t.Space(2)).Padding(theme.ControlPadY(c), t.Space(3)).Radius(t.Radius).
		Background(b.AnimateColor("face", face, quick)).Border(1, t.Border)
	if width > 0 {
		b.Width(width)
	}
	return b.Children(func() {
		content()
		chevron := ui.Icon(c, icon.Must("chevron-down")).Size(theme.IconSizePx, theme.IconSizePx).TextColor(t.TextMuted)
		chevron.Rotate(chevron.AnimateTo("turn", 180*unit(open), ui.Snappy))
	})
}

// panel styles a popup panel that scales in.
func panel(c *ui.Context, p ui.Element) ui.Element {
	t := c.Theme()
	p.Margin(t.Space(1), 0, 0, 0).Padding(t.Space(1)).Radius(t.Radius+2).Background(t.Background).Border(1, t.Border).
		Shadow(0, 6, 20, 0, kit.Shade(0.18))
	return kit.Arrive(p, ui.Pose{Y: -4, Scale: 0.96, Fade: 1}, 0)
}

// optionList bounds a popup's options and scrolls the rest.
func optionList(c *ui.Context, fn func()) ui.Element {
	return ui.Scroll(c).FillWidth().MaxHeight(c.Theme().Space(72)).Children(fn)
}

// entry styles a popup row whose check pops in.
func entry(c *ui.Context, item ui.Element, label string, chosen, hot bool) ui.Element {
	t := c.Theme()
	bg, fg := ui.Color{}, t.Text
	if hot {
		bg, fg = t.Accent, t.AccentText
	}
	item.Gap(t.Space(2)).Padding(t.Space(1.5), t.Space(2.5)).Radius(t.Radius).
		Background(item.AnimateColor("bg", bg, quick)).TextColor(fg)
	return item.Children(func() {
		ui.Text(c, label).SingleLine().Grow(1)
		check := ui.Icon(c, icon.Must("check")).Size(theme.IconSizePx, theme.IconSizePx)
		k := check.AnimateTo("on", unit(chosen), ui.Bouncy)
		check.Scale(k, k).Opacity(min(max(k, 0), 1))
	})
}
