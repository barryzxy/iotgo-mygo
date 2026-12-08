package devtools

import (
	"fmt"
	"hash/fnv"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Event is one app event; Detail is optional.
type Event struct {
	ID, Time, Name, Detail string
}

// EventsOptions word the panel.
type EventsOptions struct{ Title, Filter, Empty string }

// Events is an event stream with a filter; cue Tick.
func Events(events []Event, filter *string, o EventsOptions) ui.Element {
	c := ui.Current()
	if filter == nil {
		panic("devtools: Events needs a filter")
	}
	ids := make([]string, len(events))
	for i, e := range events {
		if e.Time == "" || e.Name == "" {
			panic(fmt.Sprintf("devtools: Events %q needs a time and name", e.ID))
		}
		ids[i] = e.ID
	}
	if len(events) > 0 {
		unique("Events", ids)
	}
	def(&o.Title, "Events")
	def(&o.Filter, "Filter events")
	def(&o.Empty, "No matching events")
	t := ui.Untrack(c.Theme)
	inks := []s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	// 过滤词照宿主指针镜像成信号：输入改信号，计数与行跟着它重建。
	f := ptrString(filter)
	shown := func(fv string) []Event {
		var out []Event
		for _, e := range events {
			if lo, _ := kit.IndexFold(e.Name, fv); fv == "" || lo >= 0 {
				out = append(out, e)
			}
		}
		return out
	}
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("radio", o.Title, func() {
			ui.Dynamic(func() { kit.Chip(fmt.Sprint(len(shown(f.Get()))), s.Palette.Accent) })
		})
		frame := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0))
		frame.Children(func() {
			glyph("filter", 14).Style(s.TextColor(s.Palette.TextMuted))
			in := ui.TextInputBase(f).Placeholder(o.Filter).Label(o.Filter).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0))
			in.OnChange(func() {
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("Events", "filtered", "runes", utf8.RuneCountInString(f.Peek()))
			})
		})
		// 行跟着过滤词重建：不衬的词当场退场，容器也一起重建，别往旧的孩子上再叠。
		ui.Dynamic(func() {
			rows := shown(f.Get())
			list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
			list.Children(func() {
				if len(rows) == 0 {
					empty("radio", o.Empty)
				}
				for i, e := range rows {
					h := fnv.New32a()
					h.Write([]byte(e.Name))
					ink := inks[h.Sum32()%uint32(len(inks))]
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Key(e.ID)
					rowHot := kit.
						Hover(row)

					row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get()))
					}, ui.Snappy).Get))
					kit.Stagger(list, row, i).Children(func() {
						kit.Muted(e.Time).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.NoShrink(true))
						ui.Box().Style(s.Padding(t.Space(0.5), t.Space(1.5)), s.Radius(t.Radius*0.6), s.Background(ink.Alpha(0.12)), s.TextColor(ink), s.NoShrink(true)).Children(func() {
							ui.Text(e.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true))
						})
						if e.Detail != "" {
							kit.Muted(e.Detail).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						}
					})
				}
			})
		})
	})
	return root
}
