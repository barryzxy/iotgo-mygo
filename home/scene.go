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
	activeSig := ptr(active)
	var runsSig *ui.Signal[int]
	if o.Runs != nil {
		runsSig = ptr(o.Runs)
	}
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("sparkles", o.Title, nil)
		grid := ui.Box().Style(style.Columns(style.Repeat(2, style.Fr(1))), style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(3)))
		grid.Children(func() {
			for i, s := range scenes {
				b := kit.Press(ui.ButtonBase().Label(s.Name).Style(
					style.MinWidth(0), style.Padding(t.Space(2.5)), style.Radius(t.Radius), style.Align(style.Stretch),
				)).Key(strconv.Quote(s.Name))
				b.Checked(func() bool { return activeSig.Get() == s.Name })
				if runsSig != nil {
					b.Disabled(func() bool { return runsSig.Get() == math.MaxInt })
				} else {
					b.Disabled(false)
				}
				hover := wireHover(b)
				b.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color {
					return t.Border.Mix(t.Accent, unit(activeSig.Get() == s.Name))
				}, ui.Snappy).Get))
				b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
					return t.Background.Mix(t.SurfaceHover, unit(hover.Get())).Mix(t.Accent, 0.1*unit(activeSig.Get() == s.Name))
				}, ui.Snappy).Get))
				kit.Stagger(grid, b, i).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
						tile(s.Icon, style.Palette.Accent, t.Space(8), func() bool { return activeSig.Get() == s.Name })
						ui.Text(s.Name).Style(style.FontSize(t.Rem(0.8)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					})
				})
				b.OnClick(func() {
					full := runsSig != nil && runsSig.Peek() == math.MaxInt
					if !full {
						if runsSig != nil {
							runsSig.Set(runsSig.Get() + 1)
						}
						sound.Play(sound.Tap)
						kit.Log("Scene", "ran", "index", i)
						if activeSig.Get() != s.Name {
							activeSig.Set(s.Name)
							root.SetChanged()
						}
					}
				})
			}
		})
	})
	return root
}
