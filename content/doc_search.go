package content

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DocPage is a searchable page in a section.
type DocPage struct{ Section, Title, Text string }

// DocSearchOptions word the search.
type DocSearchOptions struct{ Placeholder, Empty string }

// DocSearch filters pages by query, grouped by section; cue Select.
func DocSearch(query *string, pages []DocPage, picked *string, o DocSearchOptions) ui.Element {
	c := ui.Current()
	def(&o.Placeholder, "Search docs")
	def(&o.Empty, "No pages match")
	titles := make([]string, len(pages))
	for i, p := range pages {
		if strings.TrimSpace(p.Section) == "" {
			panic(fmt.Sprintf("content: DocSearch page %q needs a section", p.Title))
		}
		titles[i] = p.Title
	}
	unique("DocSearch", titles)
	if query == nil || picked == nil {
		panic("content: DocSearch needs a query and a picked page")
	}
	t := ui.Untrack(c.Theme)
	// 视图只装配一次：查询词与选中的页都是信号，结果列表整支交给 ui.Dynamic 重建。
	qSig, pickedSig := ptrString(query), ptrString(picked)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad())).Role(ui.RoleGroup)
	root.Children(func() {
		frame := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(999), s.Background(s.Palette.Background))
		frame.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(frame.FocusWithin())) }, ui.Snappy).Get))
		frame.Children(func() {
			glyph("search", 16).Style(s.TextColor(s.Palette.TextMuted))
			in := ui.TextInputBase(qSig).Placeholder(o.Placeholder).Label(o.Placeholder).Style(s.FontSize(t.Rem(0.86)), s.Grow(1), s.MinWidth(0))
			in.OnChange(func() {
				root.SetChanged()
				kit.Log("DocSearch", "query", "runes", utf8.RuneCountInString(qSig.Peek()))
			})
		})
		// 结果整支读查询词：一边打字一边换列表，靠 ui.Dynamic 重建这一支。
		ui.Dynamic(func() {
			q := strings.TrimSpace(qSig.Get())
			var hits []DocPage
			var sections []string
			for _, p := range pages {
				if lo, _ := kit.IndexFold(p.Title, q); q != "" && lo < 0 {
					if lo, _ := kit.IndexFold(p.Text, q); lo < 0 {
						continue
					}
				}
				hits = append(hits, p)
				if !slices.Contains(sections, p.Section) {
					sections = append(sections, p.Section)
				}
			}
			if len(hits) == 0 {
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(6), 0)).Children(func() {
					kit.Arrive(glyph("search-x", 24).Style(s.TextColor(s.Palette.TextMuted)), s.Transform{Scale: 0.7}, 0)
					kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.84)), s.Width(s.Fill), s.TextAlign(s.Center), s.Wrap(true))
				})
				return
			}
			list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Role(ui.RoleList)
			list.Children(func() {
				for _, sec := range sections {
					ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
						kit.Muted(sec).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.Padding(0, t.Space(2)))
						for _, p := range hits {
							if p.Section != sec {
								continue
							}
							on := func() bool { return pickedSig.Get() == p.Title }
							b := kit.Press(ui.ButtonBase().Key(strconv.Quote(p.Title)).Label(p.Title).Style(s.Width(s.Fill), s.Padding(t.Space(2)), s.Radius(t.Radius)).Checked(on))
							bHot := wireHover(b)
							b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
								return t.SurfaceHover.Alpha(unit(bHot.Get())).Mix(t.Accent.Alpha(0.1), unit(on()))
							}, ui.Snappy).Get))
							b.Children(func() {
								ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
									glyph("file-text", 16).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
									ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
										lo, hi := kit.IndexFold(p.Title, q)
										ui.Spans(kit.Marked(t, p.Title, lo, hi)).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
										if p.Text != "" {
											lo, hi := kit.IndexFold(p.Text, q)
											ui.Spans(kit.Marked(t, p.Text, lo, hi)).Style(s.FontSize(t.Rem(0.74)), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
										}
									})
									glyph("corner-down-left", 14).Style(s.TextColor(s.Palette.TextMuted), s.Opacity(func() float32 { return unit(bHot.Get() || on()) }))
								})
							})
							b.OnClick(func() {
								if !on() {
									pickedSig.Set(p.Title)
									root.SetChanged()
									sound.Play(sound.Select)
									kit.Log("DocSearch", "picked")
								}
							})
						}
					}).Key(strconv.Quote(sec))
				}
			})
		})
	})
	return root
}
