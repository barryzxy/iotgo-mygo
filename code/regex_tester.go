package code

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RegexTesterOptions are the copy knobs of RegexTester.
type RegexTesterOptions struct {
	Pattern, Text, Empty, Invalid string
	// Matches words the count; At a match's bounds, "%d" each.
	Matches, At string
	FormatError func(err error) string
}

// RegexTester marks and lists a pattern's matches in a text.
func RegexTester(label string, pattern, text *string, o RegexTesterOptions) ui.Element {
	c := ui.Current()
	if label == "" || pattern == nil || text == nil {
		panic(fmt.Sprintf("code: RegexTester %q needs a label and bound fields", label))
	}
	def(&o.Pattern, "Pattern")
	def(&o.Text, "Text")
	def(&o.Empty, "Type some text")
	def(&o.Invalid, "Invalid")
	def(&o.Matches, "%d matches")
	def(&o.At, "%d–%d")
	if o.FormatError == nil {
		o.FormatError = func(err error) string { return "bad pattern: " + err.Error() }
	}
	t := ui.Untrack(c.Theme)
	// 模式与文本归宿主：两个输入框各绑一条信号，Watch 把编辑搬回宿主指针。
	patternSig := ui.NewSignal(*pattern)
	ui.Watch(patternSig.Get, func(v, _ string) { *pattern = v })
	textSig := ui.NewSignal(*text)
	ui.Watch(textSig.Get, func(v, _ string) { *text = v })
	// found 是扫描结果；Err 存文字，才能用相等判定跳过无用的重绘。
	type found struct {
		At  [][]int
		Err string
	}
	hit := ui.NewMemoFunc(func() found {
		re, err := regexp.Compile(patternSig.Get())
		if err != nil {
			return found{Err: o.FormatError(err)}
		}
		return found{At: re.FindAllStringIndex(textSig.Get(), -1)}
	}, func(a, b found) bool {
		return a.Err == b.Err && slices.EqualFunc(a.At, b.At, func(x, y []int) bool { return slices.Equal(x, y) })
	})
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		kit.CardHead("regex", label, func() {
			ui.Show(func() bool { return hit.Get().Err != "" }, func() {
				kit.Chip(o.Invalid, s.Palette.Danger)
			}, func() {
				kit.Chip(func() string { return fmt.Sprintf(o.Matches, len(hit.Get().At)) }, s.Palette.Accent)
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Children(func() {
			captioned(o.Pattern, func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
					kit.Muted("/").Style(s.Font("monospace"), s.FontSize(t.Rem(0.9)))
					pf := ui.TextInput(patternSig)
					pf.Label(o.Pattern).Style(s.Font("monospace"), s.Grow(1))
					pf.OnChange(func() { edited("RegexTester") })
					kit.Muted("/g").Style(s.Font("monospace"), s.FontSize(t.Rem(0.9)))
				})
			})
			captioned(o.Text, func() {
				ed := ui.TextArea(textSig).Lines(2, 6)
				ed.Label(o.Text).Style(s.Font("monospace"), s.Width(s.Fill))
				ed.OnChange(func() { edited("RegexTester") })
			})
			// 错误行、标记预览与清单都随「模式 + 文本」重画：DynamicOn 的键一变就重建。
			ui.DynamicOn(func() string { return patternSig.Get() + "\x00" + textSig.Get() }, func(_ string) {
				// 重建体里的读只取此刻的值：键已经保证这次重建是这两条信号变的。
				if err := hit.Peek().Err; err != "" {
					ui.Text(err).Style(s.FontSize(t.Rem(0.85)), s.TextColor(s.Palette.Danger), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
						Danger.Alpha(0.08)))
					return
				}
				at := hit.Peek().At
				regexPreview(textSig.Peek(), at, o.Empty)
				if len(at) == 0 {
					return
				}
				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(40))).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
						for i, m := range at {
							row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(0.75), t.Space(1))).Key(i)
							kit.Stagger(root, row, i).Children(func() {
								kit.Numeric("#"+strconv.Itoa(i+1)).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.Width(t.Space(7)), s.NoShrink(true))
								body := textSig.Peek()
								ui.Text(strings.ReplaceAll(body[m[0]:m[1]], "\n", "⏎")).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.
									Accent), s.Padding(0, t.Space(1.5)), s.Radius(t.Radius), s.Background(s.Palette.
									Accent.Alpha(0.1)), s.Shrink(1), s.MinWidth(0), s.SingleLine(true))
								ui.Box().Style(s.Grow(1))
								kit.Numeric(fmt.Sprintf(o.At, m[0], m[1])).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
							})
						}
					})
				})
			})
		})
	})
	return root
}

// regexPreview shows text by line with the matches marked. The caller rebuilds
// it when the fields change, so plain values are enough.
func regexPreview(body string, matches [][]int, empty string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2)), s.Background(s.Palette.Surface), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
		if body == "" {
			kit.Muted(empty).Style(s.FontSize(t.Rem(0.85)))
		}
		for line, start := 0, 0; start <= len(body); line++ {
			end := strings.IndexByte(body[start:], '\n')
			if end < 0 {
				end = len(body)
			} else {
				end += start
			}
			spans := make([]ui.Span, 0, len(matches)*2+1)
			pos := start
			for _, m := range matches {
				if m[1] <= start {
					continue
				}
				if m[0] >= end {
					break
				}
				lo, hi := max(m[0], start), min(m[1], end)
				if lo > pos {
					spans = append(spans, ui.Span{Text: body[pos:lo]})
				}
				spans = append(spans, ui.Span{Text: body[lo:hi], Style: s.Of(s.Background(s.Palette.Accent.Alpha(0.25)), s.Radius(t.Space(0.5)))})
				pos = hi
			}
			if pos < end {
				spans = append(spans, ui.Span{Text: body[pos:end]})
			}
			if len(spans) == 0 {
				spans = append(spans, ui.Span{Text: " "})
			}
			ui.Spans(spans).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.LineHeight(1.5), s.Width(s.Fill), s.Wrap(true)).Key(line)
			start = end + 1
		}
	})
}
