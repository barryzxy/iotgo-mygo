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
//
// The AlignSelf is load-bearing, not the default: MyGo stretches children
// across a container that left AlignItems unset, so without it a button in a
// plain column comes out a bar. A host wanting it elsewhere chains AlignSelf
// onto the face, which outvotes this claim - that is the host's say,
// and Full is how a face crosses its host.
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

// faceInk is the keycap ink for the badge sitting inside the button's face.
// A filled face takes the face's own foreground, because the theme's muted
// ink would sink into it; a light or transparent face keeps the muted default.
func faceInk(t *ui.Theme, v ButtonVariant) ui.Color {
	switch v {
	case ButtonSolid, ButtonDestructive:
		return t.AccentText.Alpha(0.78)
	case ButtonSoft:
		return t.Accent.Alpha(0.78)
	}
	return ui.Color{}
}
