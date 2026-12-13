package geo

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/flag"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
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

// RegionSelect picks a country, then a region; cue Select. Both picks are signals
// because the widget writes them and the rows showing them have to follow.
func RegionSelect(countries []Country, country, region *ui.Signal[string], o RegionSelectOptions) ui.Element {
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
	if country == nil || region == nil || !slices.Contains(names, country.Peek()) {
		panic(fmt.Sprintf("geo: RegionSelect %q needs a listed country and a region", o.Country))
	}
	if r := region.Peek(); r != "" && !slices.Contains(countries[slices.Index(names, country.Peek())].Regions, r) {
		panic(fmt.Sprintf("geo: RegionSelect region %q is not in %q", r, country.Peek()))
	}
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	open := ui.NewSignal(false)
	kit.TrackOpen(open)
	return root.Children(func() {
		kit.Muted(o.Country).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			trigger := kit.Press(ui.ButtonBase().Label(country.Get).Role(ui.RoleMenuButton).Expanded(open).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border)))
			hot := hover(trigger)
			trigger.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, max(unit(hot.Get()), unit(open.Get()))) }, ui.Snappy).Get))
			trigger.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					// The flag follows the country, so it is remade when the pick changes; the
					// name is a binding, which rolls without remaking the text.
					ui.DynamicOn(country.Get, func(name string) { regionFlag(name, t) })
					ui.Text(country.Get).Style(s.FontSize(t.Rem(0.86)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
					chev := ui.AnimateTo(func() float32 { return 180 * unit(open.Get()) }, ui.Snappy)
					glyph("chevron-down", 14).Style(s.TextColor(s.Palette.TextMuted), s.Rotate(chev.Get))
				})
			})
			trigger.OnClick(func() {
				open.Set(!open.Get())
				if open.Get() {
					root.SetChanged()
					sound.Play(sound.Open)
					kit.Log("RegionSelect", "opened")
				}
			})
			ui.PopoverBase(trigger, open, func(panel ui.Element) {
				panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.MinWidth(t.Space(56))).Style(s.Padding(t.Space(1))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0, 0))
				kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(64)), s.Gap(t.Space(0.5))).Role(ui.RoleMenu).Children(func() {
					for i, k := range countries {
						on := func() bool { return k.Name == country.Get() }
						item := kit.Press(ui.ButtonBase().Label(k.Name).Role(ui.RoleMenuItemRadio).Checked(on).Style(s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius))).Key(strconv.Quote(k.Name))
						itemHot := hover(item)
						item.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(itemHot.Get())) }, ui.Snappy).Get))
						item.Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
								ui.Text(k.Name).Style(s.FontSize(t.Rem(0.84)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
								ui.Show(on, func() { glyph("check", 14).Style(s.TextColor(s.Palette.Accent)) })
							})
						})
						item.OnClick(func() {
							open.Set(false)
							if !on() {
								country.Set(k.Name)
								region.Set("")
								root.SetChanged()
								sound.Play(sound.Select)
								kit.Log("RegionSelect", "country", "index", i)
							}
						})
					}
				})
			})
		}).Key("country")
		kit.Muted(o.Region).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
		// The chips are the country's regions, so a new country remakes the row and the
		// stagger plays again, as changing the row's key did. The key reads the pick, so
		// the row's body reads nothing it is not given.
		ui.DynamicOn(func() int { return slices.Index(names, country.Get()) }, func(cn int) {
			chips := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).Role(ui.RoleRadioGroup).Label(o.Region)
			chips.Children(func() {
				for i, name := range countries[cn].Regions {
					on := func() bool { return name == region.Get() }
					edge := func() s.Color { return t.Border.Mix(t.Accent, unit(on())) }
					b := kit.Press(ui.ButtonBase().Label(name).Role(ui.RoleRadio).Checked(on).Style(s.Padding(t.Space(1), t.Space(3)), s.Radius(999), s.BorderWidth(1), s.
						BorderColor(edge))).Key(strconv.Quote(name))
					hot := hover(b)
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(hot.Get())).Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
					kit.Stagger(chips, b, i).Children(func() {
						ui.Text(name).Style(s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.TextColor(func() s.Color { return t.Text.Mix(t.AccentText, unit(on())) }), s.NoShrink(true), s.MaxWidth(t.Space(48)), s.SingleLine(true))
					})
					b.OnClick(func() {
						if !on() {
							region.Set(name)
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("RegionSelect", "region", "index", i)
						}
					})
				}
			})
		})
	})
}

// regionFlag draws a country flag, else the globe glyph.
func regionFlag(name string, t *ui.Theme) {
	if code, ok := flag.CodeByName(name); ok {
		if svg := flag.Get(code); svg != nil {
			ui.Icon(svg).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			return
		}
	}
	glyph("globe", 16).Style(s.TextColor(t.Accent))
}
