package code

import (
	"fmt"
	"regexp"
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
	t := c.Theme()
	// scan reads the bound values; inputs may change them mid-build.
	scan := func() (matches [][]int, err error) {
		re, err := regexp.Compile(*pattern)
		if err != nil {
			return nil, err
		}
		return re.FindAllStringIndex(*text, -1), nil
	}
	matches, err := scan()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		kit.CardHead("regex", label, func() {
			if err != nil {
				kit.Chip(o.Invalid, s.Palette.Danger)
				return
			}
			kit.Chip(fmt.Sprintf(o.Matches, len(matches)), s.Palette.Accent)
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Children(func() {
			captioned(o.Pattern, func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
					kit.Muted("/").Style(s.Font("monospace"), s.FontSize(t.Rem(0.9)))
					pf := ui.TextInput(pattern).Label(o.Pattern).Style(s.Font("monospace"), s.Grow(1))
					kit.Muted("/g").Style(s.Font("monospace"), s.FontSize(t.Rem(0.9)))
					pf.OnChange(func() {
						edited(root, "RegexTester")
					})
				})
			})
			captioned(o.Text, func() {
				ui.TextArea(text).Lines(2, 6).Label(o.Text).Style(s.Font("monospace"), s.Width(s.Fill)).OnChange(func() {
					edited(root, "RegexTester")
				})
			})
			matches, err := scan()
			if err != nil {
				ui.Text(o.FormatError(err)).Style(s.FontSize(t.Rem(0.85)), s.TextColor(s.Palette.Danger), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
					Danger.Alpha(0.08)))
				return
			}
			regexPreview(*text, matches, o.Empty)
			if len(matches) > 0 {
				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(40))).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
						for i, m := range matches {
							row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(0.75), t.Space(1))).Key(i)
							kit.Stagger(root, row, i).Children(func() {
								kit.Numeric("#"+strconv.Itoa(i+1)).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.Width(t.Space(7)), s.NoShrink(true))
								ui.Text(strings.ReplaceAll((*text)[m[0]:m[1]], "\n", "⏎")).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.
									Accent), s.Padding(0, t.Space(1.5)), s.Radius(t.Radius), s.Background(s.Palette.
									Accent.Alpha(0.1)), s.Shrink(1), s.MinWidth(0), s.SingleLine(true))
								ui.Box().Style(s.Grow(1))
								kit.Numeric(fmt.Sprintf(o.At, m[0], m[1])).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
							})
						}
					})
				})
			}
		})
	})
	return root
}

// regexPreview shows text by line with the matches marked.
func regexPreview(text string, matches [][]int, empty string) {
	c := ui.Current()
	t := c.Theme()
	ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2)), s.Background(s.Palette.Surface), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
		if text == "" {
			kit.Muted(empty).Style(s.FontSize(t.Rem(0.85)))
		}
		for line, start := 0, 0; start <= len(text); line++ {
			end := strings.IndexByte(text[start:], '\n')
			if end < 0 {
				end = len(text)
			} else {
				end += start
			}
			c.Key(line)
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
					spans = append(spans, ui.Span{Text: text[pos:lo]})
				}
				spans = append(spans, ui.Span{Text: text[lo:hi], Style: s.Of(s.Background(s.Palette.Accent.Alpha(0.25)), s.Radius(t.Space(0.5)))})
				pos = hi
			}
			if pos < end {
				spans = append(spans, ui.Span{Text: text[pos:end]})
			}
			if len(spans) == 0 {
				spans = append(spans, ui.Span{Text: " "})
			}
			ui.Spans(spans).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.LineHeight(1.5), s.Width(s.Fill), s.Wrap(true))
			start = end + 1
		}
	})
}
