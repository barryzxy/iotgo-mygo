package devtools

import (
	"fmt"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LogLine is one log entry; Source is optional.
type LogLine struct {
	ID, Time, Message, Source string
	Level                     Level
}

// LogViewOptions word the panel; Levels names Debug to Error.
type LogViewOptions struct {
	Title, Search, Follow, Empty string
	Levels                       [4]string
	Height                       float32
}

// LogView shows leveled logs with search and follow; cue Toggle.
func LogView(lines []LogLine, query *string, follow *bool, o LogViewOptions) ui.Element {
	c := ui.Current()
	if query == nil || follow == nil || o.Height < 0 {
		panic(fmt.Sprintf("devtools: LogView %q needs query and follow state", o.Title))
	}
	ids := make([]string, len(lines))
	for i, l := range lines {
		if l.Time == "" || l.Message == "" {
			panic(fmt.Sprintf("devtools: LogView line %q needs a time and message", l.ID))
		}
		validLevel("LogView", l.Level)
		ids[i] = l.ID
	}
	if len(lines) > 0 {
		unique("LogView", ids)
	}
	def(&o.Title, "Logs")
	def(&o.Search, "Search logs")
	def(&o.Follow, "Follow")
	def(&o.Empty, "No matching logs")
	for i, name := range [...]string{"DEBUG", "INFO", "WARN", "ERROR"} {
		def(&o.Levels[i], name)
	}
	t := c.Theme()
	if o.Height == 0 {
		o.Height = t.Space(80)
	}
	var shown []LogLine
	for _, l := range lines {
		if lo, _ := kit.IndexFold(l.Message, *query); *query == "" || lo >= 0 {
			shown = append(shown, l)
		}
	}
	root := card().Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	state := ui.Local(root, "list", func() ui.ListState { return ui.ListState{FollowAnimation: &ui.Smooth} })
	state.FollowEnd = *follow
	state.Key = func(row int) any { return shown[row].ID }
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			glyph("scroll-text", 16).Style(s.TextColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
			kit.Chip(fmt.Sprint(len(shown)), s.Palette.Accent)
			ui.Box().Style(s.Grow(1))
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Width(t.Space(44)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			frame := ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2)), s.Radius(999), s.Width(t.Space(44)), s.MinWidth(0))
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			frame.Border(1, frame.AnimateColor("ring", t.Border.Mix(t.Accent, unit(frame.FocusWithin())), ui.Snappy))
			frame.Children(func() {
				glyph("search", 14).Style(s.TextColor(s.Palette.TextMuted))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				in := ui.TextInputBase(query).Placeholder(o.Search).Label(o.Search).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0))
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				if in.Changed() {
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("LogView", "searched", "runes", utf8.RuneCountInString(*query))
				}
			})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(o.Follow).Style(s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999), s.NoShrink(true)).Checked(*follow))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(t.Accent, unit(*follow)), ui.Snappy))
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			b.TextColor(b.AnimateColor("ink", t.TextMuted.Mix(t.AccentText, unit(*follow)), ui.Snappy))
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			b.Border(1, b.AnimateColor("line", t.Border.Mix(t.Accent, unit(*follow)), ui.Snappy))
			b.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
					glyph("arrow-down-to-line", 14)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Follow).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			// TODO(mygo 1.0): this handler changes *follow, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				*follow = !*follow
				if *follow {
					state.ScrollToEnd()
				}
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("LogView", "follow", *follow)
			})
		})
		if len(shown) == 0 {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("empty")
			// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Height(o.Height)).Children(func() { empty("search-x", o.Empty) })
			return
		}
		c.Key("lines")
		// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.List(state, len(shown), func(i int) {
			l := shown[i]
			ink := levelInk(t, l.Level)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start), s.Padding(t.Space(1), t.Space(3)))
			if l.Level >= LevelWarn {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				row.Background(ink.Alpha(0.06))
			}
			row.Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(l.Time).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.NoShrink(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(t.Space(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Levels[l.Level]).Style(s.Font("monospace"), s.FontSize(t.Rem(0.68)), s.FontWeight(s.Bold), s.TextColor(ink), s.Width(t.Space(11)), s.NoShrink(true))
				lo, hi := kit.IndexFold(l.Message, *query)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Spans(kit.Marked(t, l.Message, lo, hi)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.Wrap(true))
				if l.Source != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(l.Source).Style(s.Font("monospace"), s.FontSize(t.Rem(0.68)), s.NoShrink(true), s.MaxWidth(t.Space(24)), s.SingleLine(true))
				}
			})
		}).Style(s.Width(s.Fill), s.Height(o.Height), s.Padding(t.Space(1), 0))
	})
	return root
}
