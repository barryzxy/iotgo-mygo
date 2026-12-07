package home

import (
	"fmt"
	"math"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SceneItem is one scene button.
type SceneItem struct{ Name, Icon string }

// SceneOptions word the grid; Runs counts every press.
type SceneOptions struct {
	Title string
	Runs  *int
}

// Scene runs one of the home's scenes; cue Tap.
func Scene(scenes []SceneItem, active *string, o SceneOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Scenes")
	names := make([]string, len(scenes))
	for i, s := range scenes {
		if s.Icon == "" {
			panic(fmt.Sprintf("home: Scene %q needs an icon", s.Name))
		}
		names[i] = s.Name
	}
	if len(scenes) == 0 || active == nil || *active != "" && !slices.Contains(names, *active) {
		panic(fmt.Sprintf("home: Scene %q needs scenes and an active name among them", o.Title))
	}
	unique("Scene", names)
	if o.Runs != nil && *o.Runs < 0 {
		panic(fmt.Sprintf("home: Scene %q needs a run count of 0 or more", o.Title))
	}
	// A full run count shuts the buttons; it never wraps.
	full := o.Runs != nil && *o.Runs == math.MaxInt
	t := c.Theme()
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("sparkles", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		grid := ui.Box().Style(style.Columns(style.Repeat(2, style.Fr(1))), style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(3)))
		grid.Children(func() {
			for i, s := range scenes {
				on := s.Name == *active
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(s.Name))
				// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(s.Name).Checked(on).Style(style.MinWidth(0), style.Padding(t.Space(2.5)), style.Radius(t.Radius), style.Align(style.Stretch)).Disabled(full))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				b.Border(1, b.AnimateColor("edge", t.Border.Mix(t.Accent, unit(on)), ui.Snappy))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(t.Accent, 0.1*unit(on)), ui.Snappy))
				kit.Stagger(grid, b, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
						tile(s.Icon, style.Palette.Accent, t.Space(8), on)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(s.Name).Style(style.FontSize(t.Rem(0.8)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !full {
					if o.Runs != nil {
						*o.Runs++
					}
					sound.Play(sound.Tap)
					kit.Log("Scene", "ran", "index", i)
					if !on {
						*active = s.Name
						root.SetChanged()
					}
				}
			}
		})
	})
	return root
}
