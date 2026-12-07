package devtools

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Header is one HTTP header.
type Header struct {
	Name, Value string
}

// RequestInfo is one request's detail; Body is optional.
type RequestInfo struct {
	Method, URL string
	Status      int
	Time        time.Duration
	Headers     []Header
	Body        string
}

// RequestDetailOptions word the tabs; Headers takes the count.
type RequestDetailOptions struct{ Headers, Body, NoBody string }

// RequestDetail shows headers and body tabs; cue Select.
func RequestDetail(req RequestInfo, tab *int, o RequestDetailOptions) ui.Element {
	c := ui.Current()
	if req.Method == "" || req.URL == "" || req.Status < 100 || req.Status > 599 || req.Time < 0 || tab == nil || *tab < 0 || *tab > 1 {
		panic(fmt.Sprintf("devtools: RequestDetail %q needs a method, URL, status 100-599 and tab 0 or 1", req.URL))
	}
	def(&o.Headers, "Headers %d")
	def(&o.Body, "Body")
	def(&o.NoBody, "No body")
	t := c.Theme()
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(4))).Children(func() {
			m := methodInk(t, req.Method)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(m) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(req.Method).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(m), s.NoShrink(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(req.URL).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			kit.Chip(strconv.Itoa(req.Status), statusInk(t, req.Status))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(took(req.Time)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.NoShrink(true))
		})
		names := []string{fmt.Sprintf(o.Headers, len(req.Headers)), o.Body}
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		bar := ui.Row().Style(s.Width(s.Fill), s.Padding(0, t.Space(3)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Role(ui.RoleTabList)
		bar.Children(func() {
			for i, name := range names {
				on := *tab == i
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(name).Style(s.Direction(s.Vertical), s.Gap(t.Space(1.5)), s.Padding(t.Space(2), t.Space(3), 0, t.Space(3))).
					Role(ui.RoleTab).Checked(on))
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.TextColor(b.AnimateColor("ink", t.TextMuted.Mix(t.Text, max(unit(on), unit(b.Hovered()))), ui.Snappy))
				b.Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
					// TODO(mygo 1.0): .Height(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					line := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(0.5)), s.Radius(999))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					line.Background(line.AnimateColor("line", s.Palette.Accent.Alpha(0).Mix(t.Accent, unit(on)), ui.Snappy))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !on {
					*tab = i
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("RequestDetail", "tab", "index", i)
				}
			}
		})
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(*tab)
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		body := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(4), t.Space(4), t.Space(4)))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(body, s.Transform{Y: t.Space(1)}, 0).Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if *tab == 0 {
				for i, h := range req.Headers {
					c.Key(i)
					// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Start), s.Padding(t.Space(1), 0)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Width(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(h.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.Width(t.Space(36)), s.NoShrink(true), s.Wrap(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(h.Value).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0))
					})
				}
				return
			}
			if req.Body == "" {
				empty("file-x", o.NoBody)
				return
			}
			// TODO(mygo 1.0): .MaxHeight(t.Space(60)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(60)), s.Padding(t.Space(2.5)), s.Radius(t.Radius), s.Background(s.Palette.Surface)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(req.Body).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.Width(s.Fill))
			})
		})
	})
	return root
}
