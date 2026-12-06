package button

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// textBase returns the shared text-button geometry.
//
// The face keeps a border's one DIP even where the variant paints none: a
// field and a drop-down draw that DIP, and without it the three land on
// different lines in the same toolbar row.
func textBase(c *ui.Context, label string) ui.Element {
	t := c.Theme()
	return kit.Press(ui.ButtonBase(c).Label(label).AlignSelf(ui.Start).Gap(t.Space(1.5)).
		Padding(theme.ControlPadY(c), theme.ControlPadX(c)).MinHeight(theme.ControlMinHeight(c)).
		Radius(t.Radius).Border(1, ui.Transparent))
}

// unit converts a boolean to an animation target.
func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// fill picks the pressed, hovered or idle color.
func fill(b ui.Element, idle, hover, press ui.Color) ui.Color {
	switch {
	case b.Pressed():
		return press
	case b.Hovered():
		return hover
	}
	return idle
}

// spin draws the rotating loader of a busy button.
func spin(c *ui.Context) {
	s := ui.Icon(c, icon.Must("loader-circle")).Size(theme.IconSizePx, theme.IconSizePx)
	s.Rotate(s.Loop("spin", time.Second, ui.Linear) * 360)
}
