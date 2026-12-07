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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	root.Children(func() {
		head("languages", o.Title, "")
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("language")
		if picker(o.Language, "languages", languages, lang) {
			root.SetChanged()
		}
		c.Key("region")
		if picker(o.Region, "globe", regions, region) {
			root.SetChanged()
		}
		c.Key("note")
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			c.Key(*region)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Arrive(kit.Muted(fmt.Sprintf(o.Note, *region)).Style(s.FontSize(t.Rem(0.78)), s.Wrap(true), s.Width(s.Fill)), s.Transform{}, 0)
		})
	})
	return root
}

// picker is a captioned trigger opening a choice list.
func picker(caption, mark string, choices []string, value *string) bool {
	c := ui.Current()
	t := c.Theme()
	changed := false
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(col, "open", func() bool { return false })
	col.Children(func() {
		var trigger ui.Element
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			trigger = kit.Press(ui.ButtonBase().Label(caption).Style(s.RowStart(2), s.ColumnStart(1), s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)).Expanded(*open))
			trigger.Background(trigger.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(trigger.Hovered())), ui.Snappy))
			trigger.Border(1, trigger.AnimateColor("line", t.Border.Mix(t.Accent, unit(*open)), ui.Snappy))
			trigger.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					glyph(mark, 16).Style(s.TextColor(s.Palette.TextMuted))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(*value).Style(s.FontSize(t.Rem(0.88)), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
					chev := glyph("chevron-down", 16).Style(s.TextColor(s.Palette.TextMuted))
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					chev.Rotate(180 * chev.AnimateTo("turn", unit(*open), ui.Snappy))
				})
			})
			// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(caption).Style(s.RowStart(1), s.ColumnStart(1), s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
		})
		if trigger.Clicked() {
			*open = !*open
			if *open {
				sound.Play(sound.Open)
				kit.Log("LanguagePrefs", "opened")
			}
		}
		ui.PopoverBase(trigger, open, func(panel ui.Element) {
			panel.Margin(t.Space(1), 0, 0, 0).MinWidth(t.Space(60)).Padding(t.Space(1)).Gap(t.Space(0.5)).Radius(t.Radius).
				Background(s.Palette.Background).Border(1, s.Palette.Border).Shadow(0, 8, 24, 0, kit.Shade(0.16)).TransformOrigin(0.5, 0)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			// TODO(mygo 1.0): .MaxHeight(t.Space(64)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(64)), s.Gap(t.Space(0.5))).Role(ui.RoleMenu).Children(func() {
				for i, ch := range choices {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(ch)
					on := ch == *value
					// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					item := kit.Press(ui.ButtonBase().Label(ch).Style(s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).
						Role(ui.RoleMenuItem).Checked(on))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					item.Background(item.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(item.Hovered())), ui.Snappy))
					item.Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(ch).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							// TODO(mygo 1.0): .Opacity(unit(on)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							glyph("check", 14).Style(s.TextColor(s.Palette.Accent), s.Opacity(unit(on)))
						})
					})
					// TODO(mygo 1.0): this handler changes *open, *value, changed, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					item.OnClick(func() {
						*open = false
						if !on {
							*value = ch
							changed = true
							sound.Play(sound.Select)
							kit.Log("LanguagePrefs", "selected", "index", i)
						}
					})
				}
			})
		})
	})
	return changed
}
