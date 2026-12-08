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
	t := ui.Untrack(c.Theme)
	names := [logLevelCount]string{o.Log, o.Warn, o.Error}
	glyphs := [logLevelCount]string{"info", "triangle-alert", "circle-x"}
	inks := [logLevelCount]s.Color{s.Palette.TextMuted, s.Palette.Warning, s.Palette.Danger}
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	// 过滤位归宿主：轮询搬进信号，点击时同时写回，行与按钮当场跟着变。
	f := live(func() int { return *filter })
	root.Children(func() {
		kit.CardHead("square-terminal", label, func() {
			for lv := LogLevel(0); lv < logLevelCount; lv++ {
				on := func() bool { return f.Get()&(1<<lv) != 0 }
				name := names[lv] + " " + strconv.Itoa(counts[lv])
				b := kit.Press(ui.ButtonBase().Label(name).Style(s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999)).Checked(on)).Key(lv)
				bHot := kit.Hover(b)

				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())).Mix(inks[lv].Alpha(0.14), unit(on()))
				}, ui.Snappy).Get))
				b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(inks[lv].Mix(t.Text, 0.3), unit(on())) }, ui.Snappy).Get))
				b.Children(func() {
					ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
						ui.Icon(icon.Must(glyphs[lv])).Style(s.Width(12), s.Height(12), s.NoShrink(true))
						ui.Text(names[lv]).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
						kit.Numeric(strconv.Itoa(counts[lv])).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
				})
				b.OnClick(func() {
					*filter ^= 1 << lv
					f.Set(*filter)
					sound.Play(sound.Toggle)
					kit.Log("Console", "filter", "level", int(lv), "on", !on())
				})
			}
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), 0)).Children(func() {
			for i, e := range entries {
				// 行的显隐跟着过滤位走：Show 关掉时按 rowExit 缩着退场。
				ui.Show(func() bool { return f.Get()&(1<<e.Level) != 0 }, func() {
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(3)), s.Background(inks[e.Level].Alpha(0.07*unit(e.Level != LevelLog)))).Style(rowExit).Key(i)
					kit.Stagger(root, row, i).Children(func() {
						ui.Icon(icon.Must(glyphs[e.Level])).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx), s.TextColor(inks[e.Level]), s.NoShrink(true))
						txt := ui.Text(e.Text).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0))
						if e.Level == LevelError {
							txt.Style(s.TextColor(s.Palette.Danger))
						}
						if e.Source != "" {
							kit.Muted(e.Source).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.NoShrink(true))
						}
					})
				})
			}
			ui.Show(func() bool { return visible(entries, f.Get()) == 0 }, func() {
				kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)), s.Padding(t.Space(4)), s.AlignSelf(s.Center)).Style(kit.Enter)
			})
		})
	})
	return root
}

// visible counts the entries the filter bits let through.
func visible(entries []LogEntry, filter int) int {
	n := 0
	for _, e := range entries {
		if filter&(1<<e.Level) != 0 {
			n++
		}
	}
	return n
}
