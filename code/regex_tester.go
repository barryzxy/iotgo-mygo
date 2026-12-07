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
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Children(func() {
			captioned(o.Pattern, func() {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted("/").Style(s.Font("monospace"), s.FontSize(t.Rem(0.9)))
					pf := ui.TextInput(pattern).Label(o.Pattern).Style(s.Font("monospace"), s.Grow(1))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted("/g").Style(s.Font("monospace"), s.FontSize(t.Rem(0.9)))
					// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
					if pf.Changed() {
						edited(root, "RegexTester")
					}
				})
			})
			captioned(o.Text, func() {
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if ui.TextArea(text).Lines(2, 6).Label(o.Text).Style(s.Font("monospace"), s.Width(s.Fill)).Changed() {
					edited(root, "RegexTester")
				}
			})
			matches, err := scan()
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if err != nil {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(s.Palette.Danger.Alpha(0.08)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.FormatError(err)).Style(s.FontSize(t.Rem(0.85)), s.TextColor(s.Palette.Danger), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
					Danger.Alpha(0.08)))
				return
			}
			regexPreview(*text, matches, o.Empty)
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(matches) > 0 {
				// TODO(mygo 1.0): .MaxHeight(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(40))).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
						for i, m := range matches {
							// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
							c.Key(i)
							// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Padding(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(0.75), t.Space(1)))
							kit.Stagger(root, row, i).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .Width(t.Space(7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Numeric("#"+strconv.Itoa(i+1)).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.Width(t.Space(7)), s.NoShrink(true))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(strings.ReplaceAll((*text)[m[0]:m[1]], "\n", "⏎")).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.
									Accent), s.Padding(0, t.Space(1.5)), s.Radius(t.Radius), s.Background(s.Palette.
									Accent.Alpha(0.1)), s.Shrink(1), s.MinWidth(0), s.SingleLine(true))
								ui.Box().Style(s.Grow(1))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2)), s.Background(s.Palette.Surface), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
		if text == "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(empty).Style(s.FontSize(t.Rem(0.85)))
		}
		for line, start := 0, 0; start <= len(text); line++ {
			end := strings.IndexByte(text[start:], '\n')
			if end < 0 {
				end = len(text)
			} else {
				end += start
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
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
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Spans(spans).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.LineHeight(1.5), s.Width(s.Fill), s.Wrap(true))
			start = end + 1
		}
	})
}
