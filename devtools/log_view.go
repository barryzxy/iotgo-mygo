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
	t := ui.Untrack(c.Theme)
	if o.Height == 0 {
		o.Height = t.Space(80)
	}
	// 查询词与跟随照宿主指针镜像成信号：输入和点击都由信号改，视图跟着它重建。
	q := ptrString(query)
	fol := ptrBool(follow)
	filtered := func(qv string) []LogLine {
		var shown []LogLine
		for _, l := range lines {
			if lo, _ := kit.IndexFold(l.Message, qv); qv == "" || lo >= 0 {
				shown = append(shown, l)
			}
		}
		return shown
	}
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			glyph("scroll-text", 16).Style(s.TextColor(s.Palette.TextMuted))
			ui.Text(o.Title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
			// 计数跟着查询走：这一颗字随读数重建。
			ui.Dynamic(func() { kit.Chip(fmt.Sprint(len(filtered(q.Get()))), s.Palette.Accent) })
			ui.Box().Style(s.Grow(1))
			frame := ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2)), s.Radius(999), s.Width(t.Space(44)), s.MinWidth(0))
			frame.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(frame.FocusWithin())) }, ui.Snappy).Get))
			frame.Children(func() {
				glyph("search", 14).Style(s.TextColor(s.Palette.TextMuted))
				in := ui.TextInputBase(q).Placeholder(o.Search).Label(o.Search).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0))
				in.OnChange(func() {
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("LogView", "searched", "runes", utf8.RuneCountInString(q.Peek()))
				})
			})
			// 跟随开着与否是信号：按钮和列表都跟着它重建。
			ui.Dynamic(func() {
				b := kit.Press(ui.ButtonBase().Label(o.Follow).Style(s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999), s.NoShrink(true)).Checked(fol.Get()))
				bHot := kit.
					Hover(b)

				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(t.Accent, unit(fol.Get()))
				}, ui.Snappy).Get))
				b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.AccentText, unit(fol.Get())) }, ui.Snappy).Get))
				b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(fol.Get())) }, ui.Snappy).Get))
				b.Children(func() {
					ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
						glyph("arrow-down-to-line", 14)
						ui.Text(o.Follow).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
				})
				b.OnClick(func() {
					fol.Set(!fol.Peek())
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("LogView", "follow", fol.Peek())
				})
			})
		})
		// 行按查询与跟随重建：跟着尾巴时就钉在末尾，换了词就从头看。
		ui.Dynamic(func() {
			qv := q.Get()
			shown := filtered(qv)
			if len(shown) == 0 {
				ui.Column().Style(s.Width(s.Fill), s.Height(o.Height)).Children(func() { empty("search-x", o.Empty) }).Key("empty")
				return
			}
			list := ui.List(shown, func(l LogLine) string { return l.ID }, func(l LogLine, _ ui.ListRow) {
				ink := levelInk(t, l.Level)
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start), s.Padding(t.Space(1), t.Space(3)))
				if l.Level >= LevelWarn {
					row.Style(s.Background(ink.Alpha(0.06)))
				}
				row.Children(func() {
					kit.Muted(l.Time).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.NoShrink(true))
					ui.Text(o.Levels[l.Level]).Style(s.Font("monospace"), s.FontSize(t.Rem(0.68)), s.FontWeight(s.Bold), s.TextColor(ink), s.Width(t.Space(11)), s.NoShrink(true))
					lo, hi := kit.IndexFold(l.Message, qv)
					ui.Spans(kit.Marked(t, l.Message, lo, hi)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.Wrap(true))
					if l.Source != "" {
						kit.Muted(l.Source).Style(s.Font("monospace"), s.FontSize(t.Rem(0.68)), s.NoShrink(true), s.MaxWidth(t.Space(24)), s.SingleLine(true))
					}
				})
			})
			if fol.Get() {
				list.FollowEnd().FollowAnimation(ui.Smooth)
			}
			list.Style(s.Width(s.Fill), s.Height(o.Height), s.Padding(t.Space(1), 0)).Key("lines")
		})
	})
	return root
}
