package button

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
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
func textBase(label string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return kit.Press(ui.ButtonBase().Label(label).Style(style.AlignSelf(style.Start), style.Gap(t.Space(1.5)), style.Padding(theme.ControlPadY(), theme.ControlPadX()), style.MinHeight(theme.ControlMinHeight()), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Transparent)))
}

// unit converts a boolean to an animation target.
func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// fill picks the pressed, hovered or idle color.
func fill(b ui.Element, idle, hover, press style.Color) style.Color {
	switch {
	case b.Pressed():
		return press
	case b.Hovered():
		return hover
	}
	return idle
}

// spin draws the rotating loader of a busy button.
func spin() {
	s := ui.Icon(icon.Must("loader-circle")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
	s.Rotate(s.Loop("spin", time.Second, ui.Linear) * 360)
}

// faceInk is the keycap ink for the badge sitting inside the button's face.
// A filled face takes the face's own foreground, because the theme's muted
// ink would sink into it; a light or transparent face keeps the muted default.
func faceInk(t *ui.Theme, v ButtonVariant) style.Color {
	switch v {
	case ButtonSolid, ButtonDestructive:
		return t.AccentText.Alpha(0.78)
	case ButtonSoft:
		return t.Accent.Alpha(0.78)
	}
	return style.Color{}
}
