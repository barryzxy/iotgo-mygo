package desktop

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DockApp is a dock app; a positive Badge shows.
type DockApp struct {
	Name, Icon string
	Running    bool
	Badge      int
}

// Dock magnifies under the pointer; clicks report; cue Tap.
func Dock(apps []DockApp, opened *string) ui.Element {
	c := ui.Current()
	names := make([]string, len(apps))
	for i, a := range apps {
		if a.Icon == "" || a.Badge < 0 {
			panic(fmt.Sprintf("desktop: Dock app %q needs an icon and a badge of 0 or more", a.Name))
		}
		names[i] = a.Name
	}
	unique("Dock", names)
	if len(apps) == 0 || opened == nil {
		panic("desktop: Dock needs apps and an opened name")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.End), s.Padding(t.Space(1.5)), s.Radius(t.Space(4)), s.Background(s.Palette.
		SurfaceHover), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.12)})).Role(ui.RoleToolbar)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(4)}, 0)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	hover := ui.Local(root, "hover", func() int { return -1 })
	root.Children(func() {
		now := -1
		for i, a := range apps {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(strconv.Quote(a.Name))
			// TODO(mygo 1.0): a transform's origin is an attribute in 1.0 (s.Origin(x, y), fractions of the box, its center when not set)
			b := ui.ButtonBase().Label(a.Name).Style(s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Start)).Size(t.Space(11), t.Space(13)).TransformOrigin(0.5, 1)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if b.Hovered() {
				now = i
			}
			target := float32(1)
			if *hover >= 0 {
				switch d := max(i-*hover, *hover-i); d {
				case 0:
					target = 1.35
				case 1:
					target = 1.15
				}
			}
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			scale := b.AnimateTo("scale", target, ui.Snappy)
			bounced := ui.Local(b, "bounced", func() time.Time { return time.Time{} })
			up := c.Now().Sub(*bounced) < 180*time.Millisecond
			if up {
				// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
				c.After(180*time.Millisecond - c.Now().Sub(*bounced))
			}
			lift := b.AnimateTo("lift", -t.Space(3)*unit(up), ui.Bouncy)
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			b.Scale(scale, scale).Translate(0, lift)
			b.Children(func() {
				ui.Box().Size(t.Space(11), t.Space(11)).Children(func() {
					tile(a.Icon, s.Palette.Accent, t.Space(11)).Style(s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(t.Radius*2))
					if a.Badge > 0 {
						// TODO(mygo 1.0): .Right(-t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Top(-t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Style(s.Position(s.Absolute), s.Right(-t.Space(1.5)), s.Top(-t.Space(1.5)), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Danger)).Size(t.Space(5.5), t.Space(4)).
							Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(strconv.Itoa(min(a.Badge, 99))).Style(s.FontSize(t.Rem(0.6)), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText), s.NoShrink(true), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
							})
					}
				})
				// TODO(mygo 1.0): .Margin(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0.6 * unit(a.Running))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Size(t.Space(1), t.Space(1)).Style(s.Margin(t.Space(0.75), 0, 0, 0), s.Radius(999), s.Background(s.Palette.Text.Alpha(0.6*unit(a.Running))))
			})
			// TODO(mygo 1.0): this handler changes *opened, *bounced, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				*opened = a.Name
				*bounced = c.Now()
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("Dock", "opened", "index", i)
			})
		}
		if now != *hover {
			*hover = now
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			c.After(time.Millisecond)
		}
	})
	return root
}
