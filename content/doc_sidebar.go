package content

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DocSection is a titled group of pages.
type DocSection struct {
	Title, Icon string
	Pages       []string
}

// DocSidebar is a doc tree; folds report too; cue Select.
func DocSidebar(sections []DocSection, current *string) ui.Element {
	c := ui.Current()
	titles, pages := make([]string, len(sections)), []string{}
	for i, s := range sections {
		if s.Icon == "" || len(s.Pages) == 0 {
			panic(fmt.Sprintf("content: DocSidebar section %q needs an icon and pages", s.Title))
		}
		titles[i] = s.Title
		pages = append(pages, s.Pages...)
	}
	unique("DocSidebar", titles)
	unique("DocSidebar", pages)
	if len(sections) == 0 || current == nil || !slices.Contains(pages, *current) {
		panic("content: DocSidebar needs sections and a current page among them")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1))).Role(ui.RoleTree)
	kit.Arrive(root, style.Transform{X: -t.Space(2)}, 0)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(root, "open", func() map[string]bool {
		m := map[string]bool{}
		for _, s := range sections {
			m[s.Title] = slices.Contains(s.Pages, *current)
		}
		return m
	})
	root.Children(func() {
		for _, s := range sections {
			ui.Column().Style(style.Width(style.Fill)).Children(func() {
				shown := (*open)[s.Title]
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				h := kit.Press(ui.ButtonBase().Label(s.Title).Style(style.Width(style.Fill), style.Padding(t.Space(1.5), t.Space(2)), style.Radius(t.Radius)).Expanded(shown))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				h.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(h.Hovered())) }, ui.Snappy).Get))
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				turn := ui.AnimateTo(func() float32 { return unit(shown) }, ui.Snappy).Get()
				h.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
						glyph(s.Icon, 16).Style(style.TextColor(style.Palette.TextMuted))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(s.Title).Style(style.FontSize(t.Rem(0.84)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
						// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
						glyph("chevron-right", 14).Style(style.TextColor(style.Palette.TextMuted)).Rotate(90 * turn)
					})
				})
				// TODO(mygo 1.0): this handler changes (*open)[s.Title], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				h.OnClick(func() {
					(*open)[s.Title] = !shown
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("DocSidebar", "section", "open", !shown)
				})
				layout.Collapse(shown, func() {
					// TODO(mygo 1.0): .Margin(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					list := ui.Column().Style(style.Width(style.Fill), style.Margin(0, 0, 0, t.Space(4)), style.Padding(t.Space(0.5), 0, t.Space(0.5), t.Space(2)), style.BorderColor(style.Palette.
						Border), style.BorderWidth(0, 0, 0, 1))
					list.Children(func() {
						for i, page := range s.Pages {
							c.Key(strconv.Quote(page))
							on := page == *current
							// TODO(mygo 1.0): .Padding(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							b := ui.ButtonBase().Label(page).Style(style.Width(style.Fill), style.Padding(t.Space(1.25), t.Space(2)), style.Radius(t.Radius), style.Align(style.Center), style.Justify(style.Start)).Checked(on)
							// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
							// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
							b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
								// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
								return style.Palette.SurfaceHover.Alpha(unit(b.Hovered())).Mix(style.Palette.Accent.Alpha(0.1), unit(on))
							}, ui.Snappy).Get))
							b.Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .TextColor(ui.AnimateColorTo(func() style.Color { return t.TextMuted.Mix(t.Accent }, unit(on).Get()), ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								txt := ui.Text(page).Style(style.FontSize(t.Rem(0.8)), style.TextColor(ui.AnimateColorTo(func() style.Color { return t.TextMuted.Mix(t.Accent, unit(on)) }, ui.Snappy).Get), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
								if on {
									// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
									txt.Style(style.FontWeight(style.Bold))
								}
							})
							// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
							b.OnClick(func() {
								if !on {
									*current = page
									root.SetChanged()
									sound.Play(sound.Select)
									kit.Log("DocSidebar", "page", "index", i)
								}
							})
						}
					})
				})
			}).Key(strconv.Quote(s.Title))
		}
	})
	return root
}
