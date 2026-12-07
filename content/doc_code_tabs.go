package content

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CodeSample is one language's code under a tab name.
type CodeSample struct{ Name, Lang, Code string }

// DocCodeTabsOptions word the copy button.
type DocCodeTabsOptions struct{ Copy string }

// DocCodeTabs shows code per language tab; cue Select.
func DocCodeTabs(samples []CodeSample, picked *int, o DocCodeTabsOptions) (root, copy ui.Element) {
	c := ui.Current()
	def(&o.Copy, "Copy code")
	names := make([]string, len(samples))
	for i, s := range samples {
		if strings.TrimSpace(s.Code) == "" {
			panic(fmt.Sprintf("content: DocCodeTabs sample %q needs code", s.Name))
		}
		names[i] = s.Name
	}
	unique("DocCodeTabs", names)
	if len(samples) == 0 || picked == nil || *picked < 0 || *picked >= len(samples) {
		panic("content: DocCodeTabs needs samples and a picked one")
	}
	t := c.Theme()
	s := samples[*picked]
	root = card().Style(style.Overflow(style.Clip)).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Background(style.Palette.SurfaceHover), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Grow(1), style.MinWidth(0)).FocusGroup(ui.Horizontal).Role(ui.RoleTabList).Children(func() {
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Padding(0, t.Space(2))).Children(func() {
					for i, smp := range samples {
						// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
						c.Key(strconv.Quote(smp.Name))
						on := i == *picked
						// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						b := ui.ButtonBase().Label(smp.Name).Role(ui.RoleTab).Checked(on).Style(style.Padding(t.Space(2.5), t.Space(3), 0, t.Space(3)))
						b.Children(func() {
							// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Column().Style(style.Gap(t.Space(2)), style.Align(style.Stretch)).Children(func() {
								// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
								ink := t.TextMuted.Mix(t.Text, unit(b.Hovered())).Mix(t.Accent, unit(on))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .TextColor(b.AnimateColor("ink", ink, ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
								ui.Text(smp.Name).Style(style.FontSize(t.Rem(0.8)), style.FontWeight(style.Bold), style.TextColor(b.AnimateColor("ink", ink, ui.Snappy)), style.NoShrink(true))
								// TODO(mygo 1.0): .Height(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .Background(b.AnimateColor("line", style.Palette.Accent.Alpha(unit(on)), ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(0.5)), style.Radius(999), style.Background(b.AnimateColor("line", style.Palette.Accent.Alpha(unit(on)), ui.Snappy)))
							})
						})
						// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
						if b.Clicked() && !on {
							*picked = i
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("DocCodeTabs", "picked", "index", i)
						}
					}
				})
			})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.NoShrink(true), style.Padding(0, t.Space(2))).Children(func() {
				c.Key(strconv.Quote(s.Code))
				copy = button.CopyButton(o.Copy, s.Code)
			})
		})
		c.Key(strconv.Quote(s.Name))
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		body := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(3), 0))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(body, style.Transform{Y: t.Space(1)}, 0).Children(func() {
			h := newHighlighter(s.Lang)
			state := uint64(0)
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, line := range strings.Split(strings.TrimRight(s.Code, "\n"), "\n") {
				c.Key(i)
				var spans []ui.Span
				spans, state = h.line(state, line)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Spans(spans).Style(style.Font("monospace"), style.FontSize(t.Rem(0.8)), style.LineHeight(1.6), style.Width(style.Fill), style.Padding(0, t.Space(4)), style.Wrap(true))
			}
		})
	})
	return root, copy
}
