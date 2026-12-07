package code

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LogLevel is a console level.
type LogLevel uint8

// Console levels.
const (
	LevelLog LogLevel = iota
	LevelWarn
	LevelError
	logLevelCount
)

// LogEntry is one console row and where it came from.
type LogEntry struct {
	Level        LogLevel
	Text, Source string
}

// ConsoleOptions are the copy knobs of Console.
type ConsoleOptions struct {
	Log, Warn, Error, Empty string
}

// Console shows log rows filtered by level; cue Toggle.
func Console(label string, entries []LogEntry, filter *int, o ConsoleOptions) ui.Element {
	c := ui.Current()
	if label == "" || filter == nil || *filter < 0 || *filter > 7 {
		panic(fmt.Sprintf("code: Console %q needs a label and a filter from 0 to 7", label))
	}
	var counts [logLevelCount]int
	for _, e := range entries {
		if e.Level >= logLevelCount || e.Text == "" {
			panic(fmt.Sprintf("code: Console %q needs a known level and text in every entry", label))
		}
		counts[e.Level]++
	}
	def(&o.Log, "Log")
	def(&o.Warn, "Warn")
	def(&o.Error, "Error")
	def(&o.Empty, "No messages")
	t := c.Theme()
	names := [logLevelCount]string{o.Log, o.Warn, o.Error}
	glyphs := [logLevelCount]string{"info", "triangle-alert", "circle-x"}
	inks := [logLevelCount]s.Color{s.Palette.TextMuted, s.Palette.Warning, s.Palette.Danger}
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		kit.CardHead("square-terminal", label, func() {
			for lv := LogLevel(0); lv < logLevelCount; lv++ {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(lv)
				on := *filter&(1<<lv) != 0
				name := names[lv] + " " + strconv.Itoa(counts[lv])
				// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(name).Style(s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999)).Checked(on))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(b.Hovered())).Mix(inks[lv].Alpha(0.14), unit(on)), ui.Snappy))
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				b.TextColor(b.AnimateColor("ink", t.TextMuted.Mix(inks[lv].Mix(t.Text, 0.3), unit(on)), ui.Snappy))
				b.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
						ui.Icon(icon.Must(glyphs[lv])).Size(12, 12).Style(s.NoShrink(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(names[lv]).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(strconv.Itoa(counts[lv])).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
				})
				// TODO(mygo 1.0): this handler changes *filter, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					*filter ^= 1 << lv
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("Console", "filter", "level", int(lv), "on", !on)
				})
			}
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), 0)).Children(func() {
			shown := 0
			for i, e := range entries {
				if *filter&(1<<e.Level) == 0 {
					continue
				}
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(inks[e.Level].Alpha(0.07 * unit(e.Level != LevelLog))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(3)), s.Background(inks[e.Level].Alpha(0.07*unit(e.Level != LevelLog)))).Transition(rowExit)
				kit.Stagger(root, row, shown).Children(func() {
					// TODO(mygo 1.0): .TextColor(inks[e.Level]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Icon(icon.Must(glyphs[e.Level])).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx).Style(s.TextColor(inks[e.Level]), s.NoShrink(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					txt := ui.Text(e.Text).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0))
					if e.Level == LevelError {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						txt.TextColor(s.Palette.Danger)
					}
					if e.Source != "" {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(e.Source).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.NoShrink(true))
					}
				})
				shown++
			}
			if shown == 0 {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)), s.Padding(t.Space(4)), s.AlignSelf(s.Center)).Transition(kit.Enter)
			}
		})
	})
	return root
}
