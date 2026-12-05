package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// ButtonVariant is how a Button tints its surface.
type ButtonVariant uint8

const (
	// ButtonSolid fills with the accent; zero means the same.
	ButtonSolid ButtonVariant = iota + 1
	// ButtonGhost fades a surface in on hover.
	ButtonGhost
	// ButtonOutline rides its states on the border.
	ButtonOutline
	// ButtonSoft fills with a translucent accent.
	ButtonSoft
	// ButtonText keeps only animated text color.
	ButtonText
	// ButtonDestructive fills with the danger tone.
	ButtonDestructive
	// ButtonQuiet fills with the plain control surface.
	ButtonQuiet
)

// ButtonOptions tune a Button.
type ButtonOptions struct {
	// Variant picks the surface treatment.
	Variant ButtonVariant
	// Icon names a leading kebab glyph.
	Icon string
	// Busy spins, swallows clicks and eases its width.
	Busy bool
	// Disabled greys the button out.
	Disabled bool
	// Full stretches the button across its row.
	Full bool
	// Dense trims the padding for toolbars.
	Dense bool
}

// Button is the text button every variant delegates to.
//
// Usage:
//
//	save := button.Button(c, "Save", button.ButtonOptions{Variant: button.ButtonSolid, Icon: "save"})
//	if save.Clicked() {
//		a.save()
//	}
//	button.Button(c, "Cancel", button.ButtonOptions{Variant: button.ButtonOutline, Dense: true})
//
// The click is polled where the button is drawn, so the handler belongs in the
// same pass. Dense is the toolbar face; a host that trims padding by hand instead
// breaks the row's equal-height contract.
func Button(c *ui.Context, label string, o ButtonOptions) ui.Element {
	t := c.Theme()
	b := textBase(c, label)
	if o.Variant == ButtonText {
		b.Padding(t.Space(1), t.Space(1))
	}
	if o.Dense {
		b.Padding(t.Space(1), t.Space(2.5))
	}
	if o.Full {
		b.AlignSelf(ui.Stretch).FillWidth()
	}
	if o.Busy {
		spring := ui.Snappy
		b.Transition(ui.ElementTransition{Size: true, Animation: &spring})
	}
	b.Disabled(o.Disabled || o.Busy)
	switch o.Variant {
	case ButtonGhost:
		b.TextColor(t.Text).Background(b.AnimateColor("bg", fill(b, t.Background.Alpha(0), t.SurfaceHover, t.SurfacePressed), ui.Snappy))
	case ButtonOutline:
		b.TextColor(t.Text).Background(t.Background).Border(1, b.AnimateColor("border", fill(b, t.Border, t.Accent, t.AccentPressed), ui.Snappy))
	case ButtonSoft:
		b.TextColor(t.Accent).Background(b.AnimateColor("bg", fill(b, t.Accent.Alpha(0.12), t.Accent.Alpha(0.18), t.Accent.Alpha(0.24)), ui.Snappy))
	case ButtonText:
		b.Background(t.Background.Alpha(0)).TextColor(b.AnimateColor("color", fill(b, t.Accent, t.AccentHover, t.AccentPressed), ui.Snappy))
	case ButtonDestructive:
		b.TextColor(t.AccentText).Background(b.AnimateColor("bg", fill(b, t.Danger, t.Danger.Mix(t.Text, 0.08), t.Danger.Mix(t.Text, 0.16)), ui.Snappy))
	case ButtonQuiet:
		b.TextColor(t.Text).Background(t.Surface).Border(1, t.Border)
	default:
		b.TextColor(t.AccentText).Background(b.AnimateColor("bg", fill(b, t.Accent, t.AccentHover, t.AccentPressed), ui.Snappy))
	}
	b.Children(func() {
		switch {
		case o.Busy:
			spin(c)
		case o.Icon != "":
			ui.Icon(c, icon.Must(o.Icon)).Size(theme.IconSizePx, theme.IconSizePx)
		}
		ui.Text(c, label).SingleLine()
	})
	cue := sound.Tap
	if o.Variant == ButtonDestructive {
		cue = sound.Delete
	}
	kit.Clicked(b, cue)
	return b
}
