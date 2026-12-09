package marketing

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Opening is one open role.
type Opening struct{ Title, Team, Place, Kind string }

// CareersOptions word the list; Team takes the filter.
type CareersOptions struct {
	Title, All, Empty, Count, One string
	Team                          *string
}

// Careers lists open roles by team; cue Tap.
func Careers(roles []Opening, opened *string, o CareersOptions) ui.Element {
	def(&o.Title, "Open roles")
	def(&o.All, "All teams")
	def(&o.Empty, "No open roles right now")
	def(&o.Count, "%d open roles")
	def(&o.One, "%d open role")
	titles, teams := make([]string, len(roles)), []string{}
	for i, r := range roles {
		if strings.TrimSpace(r.Team) == "" || strings.TrimSpace(r.Place) == "" || strings.TrimSpace(r.Kind) == "" {
			panic(fmt.Sprintf("marketing: Careers %q role %q needs a team, a place and a kind", o.Title, r.Title))
		}
		titles[i] = r.Title
		if !slices.Contains(teams, r.Team) {
			teams = append(teams, r.Team)
		}
	}
	unique("Careers", titles)
	if opened == nil || *opened != "" && !slices.Contains(titles, *opened) {
		panic(fmt.Sprintf("marketing: Careers %q needs an opened role among its roles", o.Title))
	}
	t := theme()
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	// The filter may be the host's field or the component's own, but either
	// way it is a signal: the view is assembled once, and only signals move
	// what it drew.
	own := ""
	team := o.Team
	if team == nil {
		team = &own
	}
	// A team the host names but the roles lack is dropped, so the filter
	// never agrees with nothing the list can show. The field is corrected
	// before the signal is made: a view's body does not write signals, so
	// the signal simply starts at the cleaned value.
	if v := *team; v != "" && !slices.Contains(teams, v) {
		*team = ""
		kit.Log("Careers", "filter reset")
	}
	sel := ptrString(team)
	open := ptrString(opened)
	// shown filters at read time: the list is made inside a DynamicOn, so a
	// filter change remakes it instead of leaving the first roles in place.
	shown := func() []Opening {
		var out []Opening
		v := sel.Get()
		for _, r := range roles {
			if v == "" || r.Team == v {
				out = append(out, r)
			}
		}
		return out
	}
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			glyph("briefcase", 16).Style(s.TextColor(s.Palette.TextMuted))
			ui.Text(o.Title).Style(s.FontSize(t.Rem(0.98)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			ui.Dynamic(func() {
				kit.Chip(counted(len(shown()), o.One, o.Count), s.Palette.Accent)
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).Children(func() {
			for i, tm := range append([]string{""}, teams...) {
				name := tm
				if tm == "" {
					name = o.All
				}
				on := func() bool { return sel.Get() == tm }
				b := kit.Press(ui.ButtonBase().Label(name).Checked(on).Style(s.NoShrink(true), s.Padding(t.Space(1), t.Space(3)), s.Radius(999))).Key(strconv.Quote(tm))
				bHot := kit.
					Hover(b)

				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.SurfaceHover.Alpha(unit(bHot.Get())).Mix(t.Accent, unit(on()))
				}, ui.Snappy).Get))
				b.Children(func() {
					ink := func() s.Color {
						if on() {
							return s.Palette.AccentText
						}
						return t.TextMuted.Mix(t.Text, unit(bHot.Get()))
					}
					ui.Text(name).Style(s.FontSize(t.Rem(0.76)), s.FontWeight(s.Bold), s.TextColor(ui.AnimateColorTo(ink, ui.Snappy).Get), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true))
				})
				b.OnClick(func() {
					if !on() {
						sel.Set(tm)
						sound.Play(sound.Select)
						kit.Log("Careers", "filtered", "index", i)
					}
				})
			}
		}).Key("filters")
		ui.DynamicOn(sel.Get, func(string) {
			list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Key("list")
			list.Children(func() {
				// 筛选是 DynamicOn 的入参，重建已经由它触发；这里读它走 Untrack。
				rows := ui.Untrack(shown)
				if len(rows) == 0 {
					ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(2)), s.Padding(t.Space(6), 0)).Children(func() {
						glyph("briefcase", 28).Style(s.TextColor(s.Palette.TextMuted.Alpha(0.6)))
						kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.84)), s.NoShrink(true))
					})
					return
				}
				for i, r := range rows {
					on := func() bool { return open.Get() == r.Title }
					b := kit.Press(ui.ButtonBase().Label(r.Title).Checked(on).Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3)), s.Radius(t.Radius))).Key(strconv.Quote(r.Title))
					bHot := kit.
						Hover(b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(t.Accent, 0.08*unit(on()))
					}, ui.Snappy).Get))
					b.Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
					nudge := ui.AnimateTo(func() float32 { return unit(bHot.Get()) }, ui.Snappy)
					kit.Stagger(list, b, i).Children(func() {
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
							ui.Text(r.Title).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(on())) }, ui.Snappy).Get), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
								ui.Text(r.Team).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.NoShrink(true), s.MaxWidth(t.Space(30)), s.SingleLine(true))
								dot()
								glyph("map-pin", 12).Style(s.TextColor(s.Palette.TextMuted))
								kit.Muted(r.Place).Style(s.FontSize(t.Rem(0.72)), s.MinWidth(0), s.SingleLine(true))
								dot()
								kit.Muted(r.Kind).Style(s.FontSize(t.Rem(0.72)), s.NoShrink(true), s.SingleLine(true))
							})
						})
						glyph("arrow-up-right", 16).Style(s.TextColor(s.Palette.TextMuted)).Style(ui.LivePose(func() s.Transform {
							return s.Transform{X: t.Space(0.5) * nudge.Get(), Y: -t.Space(0.5) * nudge.Get()}
						}))
					})
					b.OnClick(func() {
						sound.Play(sound.Tap)
						kit.Log("Careers", "opened", "index", i)
						if !on() {
							open.Set(r.Title)
						}
					})
				}
			})
		})
	})
	return root
}
