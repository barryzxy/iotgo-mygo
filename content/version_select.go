package content

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DocVersion 是a docs release; one may be Latest。
type DocVersion struct {
	Name, Note string
	Latest     bool
}

// VersionSelectOptions 文案化picker。
type VersionSelectOptions struct{ Label, Title, Latest string }

// VersionSelect 选择a docs version; opening reports；cue Select。
func VersionSelect(versions []DocVersion, current *string, o VersionSelectOptions) ui.Element {
	c := ui.Current()
	def(&o.Label, "Docs version")
	def(&o.Title, "Versions")
	def(&o.Latest, "Latest")
	names, latest := make([]string, len(versions)), 0
	for i, v := range versions {
		names[i] = v.Name
		if v.Latest {
			latest++
		}
	}
	unique("VersionSelect", names)
	if current == nil || !slices.Contains(names, *current) || latest > 1 {
		panic(fmt.Sprintf("content: VersionSelect %q needs a current version and at most one latest", o.Label))
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Align(s.Start)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	// 视图只装配一次：版本、开合都是信号，触发器上的名字与最新标读信号换装。
	open := ui.NewSignal(false)
	kit.TrackOpen(open)
	cur := ptrString(current)
	tag := func(v DocVersion) {
		if v.Latest {
			ui.Text(o.Latest).Style(s.FontSize(t.Rem(0.62)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success), s.Padding(t.Space(0.25), t.Space(1.5)), s.Radius(999), s.Background(s.Palette.
				Success.Alpha(0.12)), s.NoShrink(true), s.MaxWidth(t.Space(20)), s.SingleLine(true))
		}
	}
	root.Children(func() {
		trigger := kit.Press(ui.ButtonBase().Label(o.Label).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999)).Expanded(open))
		triggerHot := kit.
			Hover(trigger)

		trigger.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, max(unit(triggerHot.Get()), unit(open.Get()))) }, ui.Snappy).Get))
		trigger.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(open.Get())) }, ui.Snappy).Get))
		trigger.Children(func() {
			ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				glyph("git-branch", 14).Style(s.TextColor(s.Palette.Accent))
				// 切版本时名字与最新标要一起换，所以这一颗字整支重建，按版本做 key 让入场重播。
				ui.Dynamic(func() {
					name := cur.Get()
					kit.Arrive(ui.Text(name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.MinWidth(0), s.MaxWidth(t.Space(36)), s.SingleLine(true)),
						s.Transform{Y: t.Space(1)}, 0).Key(strconv.Quote(name))
					tag(versions[slices.Index(names, name)])
				})
				glyph("chevrons-up-down", 14).Style(s.TextColor(s.Palette.TextMuted))
			})
		})
		trigger.OnClick(func() {
			open.Set(!open.Peek())
			if open.Peek() {
				root.SetChanged()
				sound.Play(sound.Open)
				kit.Log("VersionSelect", "opened")
			}
		})
		ui.PopoverBase(trigger, open, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.MinWidth(t.Space(56))).Style(s.Padding(t.Space(1))).Style(s.Gap(t.Space(0.5))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0.5, 0))
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Padding(t.Space(1), t.Space(2)))
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(72)), s.Gap(t.Space(0.5))).Role(ui.RoleMenu).Children(func() {
				for i, v := range versions {
					on := func() bool { return v.Name == cur.Get() }
					item := kit.Press(ui.ButtonBase().Label(v.Name).Style(s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).
						Role(ui.RoleMenuItem).Checked(on)).Key(strconv.Quote(v.Name))
					itemHot := kit.Hover(

						item)

					item.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(itemHot.Get())) }, ui.Snappy).Get))
					item.Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
								ui.Text(v.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
								if v.Note != "" {
									kit.Muted(v.Note).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
								}
							})
							tag(v)
							glyph("check", 14).Style(s.TextColor(s.Palette.Accent), s.Opacity(func() float32 { return unit(on()) }))
						})
					})
					item.OnClick(func() {
						open.Set(false)
						if !on() {
							cur.Set(v.Name)
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("VersionSelect", "switched", "index", i)
						}
					})
				}
			})
		})
	})
	return root
}
