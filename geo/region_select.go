package geo

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/flag"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Country is a country and its regions.
type Country struct {
	Name    string
	Regions []string
}

// RegionSelectOptions word the two pickers.
type RegionSelectOptions struct{ Country, Region string }

// RegionSelect picks a country, then a region; cue Select.
func RegionSelect(countries []Country, country, region *string, o RegionSelectOptions) ui.Element {
	c := ui.Current()
	def(&o.Country, "Country")
	def(&o.Region, "Region")
	names := make([]string, len(countries))
	for i, k := range countries {
		if len(k.Regions) == 0 {
			panic(fmt.Sprintf("geo: RegionSelect country %q needs regions", k.Name))
		}
		unique("RegionSelect", k.Regions)
		names[i] = k.Name
	}
	unique("RegionSelect", names)
	if country == nil || region == nil || !slices.Contains(names, *country) {
		panic(fmt.Sprintf("geo: RegionSelect %q needs a listed country and a region", o.Country))
	}
	regions := countries[slices.Index(names, *country)].Regions
	if *region != "" && !slices.Contains(regions, *region) {
		panic(fmt.Sprintf("geo: RegionSelect region %q is not in %q", *region, *country))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(root, "open", func() bool { return false })
	return root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(o.Country).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("country")
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			trigger := kit.Press(ui.ButtonBase().Label(*country).Role(ui.RoleMenuButton).Expanded(*open).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border)))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			trigger.Background(trigger.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, max(unit(trigger.Hovered()), unit(*open))), ui.Snappy))
			trigger.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					regionFlag(*country, t)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(*country).Style(s.FontSize(t.Rem(0.86)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					glyph("chevron-down", 14).Style(s.TextColor(s.Palette.TextMuted)).Rotate(trigger.AnimateTo("turn", 180*unit(*open), ui.Snappy))
				})
			})
			// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			trigger.OnClick(func() {
				*open = !*open
				if *open {
					root.SetChanged()
					sound.Play(sound.Open)
					kit.Log("RegionSelect", "opened")
				}
			})
			ui.PopoverBase(trigger, open, func(panel ui.Element) {
				panel.Margin(t.Space(1), 0, 0, 0).MinWidth(t.Space(56)).Padding(t.Space(1)).Radius(t.Radius).
					Background(s.Palette.Background).Border(1, s.Palette.Border).Shadow(0, 8, 24, 0, kit.Shade(0.16)).TransformOrigin(0, 0)
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
				// TODO(mygo 1.0): .MaxHeight(t.Space(64)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(64)), s.Gap(t.Space(0.5))).Role(ui.RoleMenu).Children(func() {
					for i, k := range countries {
						c.Key(strconv.Quote(k.Name))
						on := k.Name == *country
						// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						item := kit.Press(ui.ButtonBase().Label(k.Name).Role(ui.RoleMenuItemRadio).Checked(on).Style(s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)))
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						item.Background(item.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(item.Hovered())), ui.Snappy))
						item.Children(func() {
							// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(k.Name).Style(s.FontSize(t.Rem(0.84)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
								if on {
									glyph("check", 14).Style(s.TextColor(s.Palette.Accent))
								}
							})
						})
						// TODO(mygo 1.0): this handler changes *country, *region, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
						item.OnClick(func() {
							*open = false
							if !on {
								*country, *region = k.Name, ""
								root.SetChanged()
								sound.Play(sound.Select)
								kit.Log("RegionSelect", "country", "index", i)
							}
						})
					}
				})
			})
		})
		// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(o.Region).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
		c.Key(strconv.Quote(*country))
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		chips := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).Role(ui.RoleRadioGroup).Label(o.Region)
		chips.Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, name := range regions {
				c.Key(strconv.Quote(name))
				on := name == *region
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Border(t.Border.Mix(t.Accent, unit(on))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(name).Role(ui.RoleRadio).Checked(on).Style(s.Padding(t.Space(1), t.Space(3)), s.Radius(999), s.BorderWidth(1), s.BorderColor(t.Border.Mix(t.Accent, unit(on)))))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(t.Accent, unit(on)), ui.Snappy))
				kit.Stagger(chips, b, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.AccentText, unit(on))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(48)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(name).Style(s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.TextColor(t.Text.Mix(t.AccentText, unit(on))), s.NoShrink(true), s.MaxWidth(t.Space(48)), s.SingleLine(true))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !on {
					*region = name
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("RegionSelect", "region", "index", i)
				}
			}
		})
	})
}

// regionFlag draws a country flag, else the globe glyph.
func regionFlag(name string, t *ui.Theme) {
	if code, ok := flag.CodeByName(name); ok {
		if svg := flag.Get(code); svg != nil {
			ui.Icon(svg).Size(theme.IconSizePx, theme.IconSizePx)
			return
		}
	}
	// TODO(mygo 1.0): .TextColor(t.Accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	glyph("globe", 16).Style(s.TextColor(t.Accent))
}
