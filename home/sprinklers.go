package home

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Zone is one sprinkler zone and its run length.
type Zone struct {
	Name    string
	Minutes int
}

// SprinklersOptions word the zones; Run and Stop take the name.
type SprinklersOptions struct{ Title, Run, Stop, Length, Left string }

// Sprinklers runs one zone with a countdown; cue Toggle.
func Sprinklers(zones []Zone, running *string, o SprinklersOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Sprinklers")
	def(&o.Run, "Run %s")
	def(&o.Stop, "Stop %s")
	def(&o.Length, "%d min")
	def(&o.Left, "%s left")
	names := make([]string, len(zones))
	for i, z := range zones {
		if z.Minutes < 1 || z.Minutes > 120 {
			panic(fmt.Sprintf("home: Sprinklers zone %q needs 1 to 120 minutes", z.Name))
		}
		names[i] = z.Name
	}
	if len(zones) == 0 || running == nil || *running != "" && !slices.Contains(names, *running) {
		panic(fmt.Sprintf("home: Sprinklers %q needs zones and a running name among them", o.Title))
	}
	unique("Sprinklers", names)
	t := c.Theme()
	root := card().Role(ui.RoleList)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	ends := ui.Local(root, "ends", func() map[string]time.Time { return map[string]time.Time{} })
	now := c.Now()
	var left int64
	if *running == "" && len(*ends) > 0 {
		*ends = map[string]time.Time{}
	}
	if *running != "" {
		z := zones[slices.Index(names, *running)]
		end, ok := (*ends)[z.Name]
		if !ok {
			end = now.Add(time.Duration(z.Minutes) * time.Minute)
			*ends = map[string]time.Time{z.Name: end}
		}
		if left = countdown(end); left == 0 {
			*running, *ends = "", map[string]time.Time{}
			root.SetChanged()
			kit.Log("Sprinklers", "finished", "zone", slices.Index(names, z.Name))
		}
	}
	root.Children(func() {
		kit.CardHead("sprout", o.Title, nil)
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1.5), 0))
		list.Children(func() {
			for i, z := range zones {
				on := z.Name == *running
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(z.Name))
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2.5), t.Space(3))).Role(ui.RoleListItem)
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				row.Background(row.AnimateColor("bg", t.Background.Mix(t.Accent, 0.06*unit(on)), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
						tile("droplets", s.Palette.Accent, t.Space(9), on)
						// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(z.Name).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							meta := fmt.Sprintf(o.Length, z.Minutes)
							if on {
								meta = fmt.Sprintf(o.Left, fmt.Sprintf("%d:%02d", left/60, left%60))
							}
							// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .TextColor(t.TextMuted.Mix(t.Accent, unit(on))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Numeric(meta).Style(s.FontSize(t.Rem(0.72)), s.TextColor(t.TextMuted.Mix(t.Accent, unit(on))), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true)).ContentTransition(ui.ContentTransition{Numeric: true})
						})
						label, mark := o.Run, "play"
						if on {
							label, mark = o.Stop, "square"
						}
						c.Key("act")
						// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(label, z.Name)).Style(s.NoShrink(true), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.
							Border)))
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(t.Accent, unit(on)), ui.Snappy))
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						b.TextColor(b.AnimateColor("ink", t.Text.Mix(t.AccentText, unit(on)), ui.Snappy))
						b.Children(func() {
							c.Key(mark)
							// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
							kit.Arrive(glyph(mark, 14), s.Transform{Scale: 0.6}, 0)
						})
						// TODO(mygo 1.0): this handler changes *running, *ends, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
						b.OnClick(func() {
							if on {
								*running, *ends = "", map[string]time.Time{}
							} else {
								*running = z.Name
								*ends = map[string]time.Time{z.Name: now.Add(time.Duration(z.Minutes) * time.Minute)}
							}
							root.SetChanged()
							sound.Play(sound.Toggle)
							kit.Log("Sprinklers", "run", "zone", i, "on", !on)
						})
					})
					if on {
						c.Key("bar")
						share := float32(left) / float32(z.Minutes*60)
						meter(share, s.Palette.Accent)
					}
				})
			}
		})
	})
	return root
}
