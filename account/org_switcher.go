package account

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Org is one organization; Logo is optional.
type Org struct {
	ID, Name, Plan string
	Logo           ui.ImageSource
}

// OrgSwitcherOptions word the switcher.
type OrgSwitcherOptions struct{ Label, Title string }

// OrgSwitcher switches organizations; cue Open, Select.
func OrgSwitcher(orgs []Org, current *string, o OrgSwitcherOptions) ui.Element {
	c := ui.Current()
	if len(orgs) == 0 || current == nil {
		panic("account: OrgSwitcher needs organizations and a current one")
	}
	ids := make([]string, len(orgs))
	at := -1
	for i, org := range orgs {
		if org.Name == "" || org.Plan == "" {
			panic(fmt.Sprintf("account: OrgSwitcher %q needs a name and plan", org.ID))
		}
		ids[i] = org.ID
		if org.ID == *current {
			at = i
		}
	}
	unique("OrgSwitcher", ids)
	if at < 0 {
		panic(fmt.Sprintf("account: OrgSwitcher current %q is not an organization", *current))
	}
	def(&o.Label, "Switch organization")
	def(&o.Title, "Organizations")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	open := ui.NewSignal(false)
	kit.TrackOpen(open)
	// current 镜像成信号：选新组织后 trigger 的 logo 与名字跟着换。
	cur := ptrString(current)
	root.Children(func() {
		trigger := kit.Press(ui.ButtonBase().Label(o.Label).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius)).Expanded(open))
		triggerHot := wireHover(trigger)
		trigger.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, max(unit(triggerHot.Get()), unit(open.Get()))) }, ui.Snappy).Get))
		trigger.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(open.Get())) }, ui.Snappy).Get))
		trigger.Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
				ui.DynamicOn(cur.Get, func(id string) {
					org := orgByID(orgs, id)
					kit.Arrive(logo(org, t.Space(9)), s.Transform{Scale: 0.7}, 0).Key(id)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						ui.Text(org.Name).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						kit.Muted(org.Plan).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					})
				})
				glyph("chevrons-up-down", 16).Style(s.TextColor(s.Palette.TextMuted))
			})
		})
		trigger.OnClick(func() {
			open.Set(!open.Get())
			if open.Get() {
				sound.Play(sound.Open)
				kit.Log("OrgSwitcher", "opened")
			}
		})
		ui.PopoverBase(trigger, open, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.MinWidth(t.Space(64))).Style(s.Padding(t.Space(1))).Style(s.Gap(t.Space(0.5))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0.5, 0))
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Padding(t.Space(1), t.Space(2)))
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(72)), s.Gap(t.Space(0.5))).Role(ui.RoleMenu).Children(func() {
				for i, org := range orgs {
					// 选中标记读 cur：菜单开着时换了组织，勾与透明也跟上。
					item := kit.Press(ui.ButtonBase().Label(org.Name).Style(s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).
						Role(ui.RoleMenuItem).Checked(func() bool { return org.ID == cur.Get() })).Key(org.ID)
					itemHot := wireHover(item)
					item.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(itemHot.Get())) }, ui.Snappy).Get))
					item.Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							logo(org, t.Space(7))
							ui.Text(org.Name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							glyph("check", 14).Style(s.TextColor(s.Palette.Accent), s.Opacity(func() float32 { return unit(org.ID == cur.Get()) }))
						})
					})
					item.OnClick(func() {
						open.Set(false)
						if cur.Get() != org.ID {
							cur.Set(org.ID)
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("OrgSwitcher", "switched", "index", i)
						}
					})
				}
			})
		})
	})
	return root
}

// orgByID finds the organization with id; the caller checked it exists.
func orgByID(orgs []Org, id string) Org {
	for _, org := range orgs {
		if org.ID == id {
			return org
		}
	}
	return orgs[0]
}

// logo is an organization image or its initials.
func logo(org Org, size float32) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	box := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent))
	return box.Children(func() {
		if org.Logo != nil {
			ui.Image(func() ui.ImageSource { return org.Logo }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			return
		}
		letters := ""
		for _, w := range strings.Fields(org.Name) {
			if r := []rune(w)[0]; unicode.IsLetter(r) && len([]rune(letters)) < 2 {
				letters += strings.ToUpper(string(r))
			}
		}
		if letters == "" {
			glyph("building-2", size*0.5)
			return
		}
		ui.Text(letters).Style(s.FontSize(size*0.38), s.FontWeight(s.Bold), s.NoShrink(true))
	})
}
