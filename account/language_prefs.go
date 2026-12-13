package account

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LanguagePrefsOptions word the card; Note takes the region.
type LanguagePrefsOptions struct{ Title, Language, Region, Note string }

// LanguagePrefs picks language and region; cue Open, Select.
func LanguagePrefs(languages []string, lang *string, regions []string, region *string, o LanguagePrefsOptions) ui.Element {
	c := ui.Current()
	if lang == nil || region == nil || !slices.Contains(languages, *lang) || !slices.Contains(regions, *region) {
		panic(fmt.Sprintf("account: LanguagePrefs %q needs choices holding the current language and region", o.Title))
	}
	unique("LanguagePrefs", languages)
	unique("LanguagePrefs", regions)
	def(&o.Title, "Language and region")
	def(&o.Language, "Language")
	def(&o.Region, "Region")
	def(&o.Note, "Dates, numbers and currency follow %s.")
	t := ui.Untrack(c.Theme)
	// 宿主指针镜像成信号：下拉里的勾选态与说明文字都要看得见选择。
	langSig := ptrString(lang)
	regionSig := ptrString(region)
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	root.Children(func() {
		head("languages", o.Title, "")
		ui.Column().Key("language").Children(func() {
			picker(o.Language, "languages", languages, langSig, func() { root.SetChanged() })
		})
		ui.Column().Key("region").Children(func() {
			picker(o.Region, "globe", regions, regionSig, func() { root.SetChanged() })
		})
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.DynamicOn(regionSig.Get, func(ch string) {
				kit.Arrive(kit.Muted(fmt.Sprintf(o.Note, ch)).Style(s.FontSize(t.Rem(0.78)), s.Wrap(true), s.Width(s.Fill)), s.Transform{}, 0).Key(ch)
			})
		}).Key("note")
	})
	return root
}

// picker is a captioned trigger opening a choice list; changed reports a new choice.
func picker(caption, mark string, choices []string, value *ui.Signal[string], changed func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	col := ui.Column().Style(s.Width(s.Fill))
	open := ui.NewSignal(false)
	kit.TrackOpen(open)
	col.Children(func() {
		var trigger ui.Element
		ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
			trigger = kit.Press(ui.ButtonBase().Label(caption).Style(s.RowStart(2), s.ColumnStart(1), s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)).Expanded(open))
			triggerHot := wireHover(trigger)
			trigger.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(triggerHot.Get())) }, ui.Snappy).Get))
			trigger.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(open.Get())) }, ui.Snappy).Get))
			trigger.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					glyph(mark, 16).Style(s.TextColor(s.Palette.TextMuted))
					ui.Text(value.Get).Style(s.FontSize(t.Rem(0.88)), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
					chev := glyph("chevron-down", 16).Style(s.TextColor(s.Palette.TextMuted))
					chev.Style(s.Rotate(ui.AnimateTo(func() float32 { return 180 * unit(open.Get()) }, ui.Snappy).Get))
				})
			})
			ui.Text(caption).Style(s.RowStart(1), s.ColumnStart(1), s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
		})
		trigger.OnClick(func() {
			open.Set(!open.Get())
			if open.Get() {
				sound.Play(sound.Open)
				kit.Log("LanguagePrefs", "opened")
			}
		})
		ui.PopoverBase(trigger, open, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.MinWidth(t.Space(60))).Style(s.Padding(t.Space(1))).Style(s.Gap(t.Space(0.5))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0.5, 0))
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(64)), s.Gap(t.Space(0.5))).Role(ui.RoleMenu).Children(func() {
				for i, ch := range choices {
					// 勾选态与勾号透明度读信号：选择后菜单里立刻换行。
					on := func() bool { return ch == value.Get() }
					item := kit.Press(ui.ButtonBase().Label(ch).Style(s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).
						Role(ui.RoleMenuItem).Checked(on)).Key(ch)
					itemHot := wireHover(item)
					item.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(itemHot.Get())) }, ui.Snappy).Get))
					item.Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							ui.Text(ch).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							glyph("check", 14).Style(s.TextColor(s.Palette.Accent), s.Opacity(func() float32 { return unit(on()) }))
						})
					})
					item.OnClick(func() {
						open.Set(false)
						if value.Get() != ch {
							value.Set(ch)
							changed()
							sound.Play(sound.Select)
							kit.Log("LanguagePrefs", "selected", "index", i)
						}
					})
				}
			})
		})
	})
	return col
}
