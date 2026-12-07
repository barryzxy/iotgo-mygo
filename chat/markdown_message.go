package chat

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// MarkdownMessage is a bubble rendered with ui/markdown.
func MarkdownMessage(m Message) ui.Element {
	c := ui.Current()
	messages("MarkdownMessage", []Message{m})
	t := c.Theme()
	root := shell(false)
	if m.Mine {
		// TODO(mygo 1.0): .AlignSelf is an attribute now: put s.AlignSelf(…) in the element's Style, given a signal or a function of the state
		root.Style(s.AlignSelf(s.End))
	}
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	md := ui.Local(root, "md", func() *markdown.Options { return &markdown.Options{} })
	anchor := ui.Local(root, "anchor", func() string { return "" })
	left := ui.Local(root, "left", func() int { return 0 })
	done := ui.Local(root, "done", func() bool { return false })
	(*md).OnLink = func(url string) {
		switch {
		case strings.HasPrefix(url, "#"):
			*anchor = strings.ToLower(url[1:])
			*left = 2
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			c.After(time.Millisecond)
			sound.Play(sound.Open)
			kit.Log("MarkdownMessage", "anchor")
		case ui.SafeToOpen(url):
			c.OpenURL(url)
			sound.Play(sound.Open)
			kit.Log("MarkdownMessage", "link")
		default:
			// TODO(mygo 1.0): c.Router is gone: keep the *ui.Router you made, or use the *ui.Route a page's function gets
			r := c.Router()
			bad := strings.ContainsAny(url, "\\\x00") || strings.HasPrefix(url, "//")
			if i := strings.IndexAny(url, ":/?#"); r != nil && !bad && (i < 0 || url[i] != ':') {
				r.Push(url)
				sound.Play(sound.Open)
				kit.Log("MarkdownMessage", "route")
			}
		}
	}
	th := markdown.DefaultTheme(t)
	(*md).CodeBlock = func(b *markdown.CodeBlockView) {
		box := ui.Column().Style(s.AlignSelf(s.Stretch), s.Overflow(s.Clip), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		box.Role(ui.RoleGroup).Label(b.Language).Style(s.Direction(ui.LeftToRight)).Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Align(s.Center), s.Padding(t.Space(1), t.Space(2))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(b.Language).Style(s.FontSize(t.Rem(0.8)), s.Grow(1))
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … }) (left as it is: the if has an init, an else, or leaves the function)
				cp := b.CopyButton()
				cp.OnClick(func() {
					sound.Play(sound.Pop)
					kit.Log("MarkdownMessage", "copied", "runes", utf8.RuneCountInString(b.Code()))
				})
			})
			b.Body()
		})
	}
	(*md).Block = func(d *parser.Document, i int) bool {
		c := ui.Current()
		b := d.Block(i)
		if *anchor == "" || b.Kind != parser.Heading || b.Level < 1 || b.Level > 6 {
			return false
		}
		hs := th.Headings[b.Level-1]
		text := parser.PlainText(d.Inlines(i))
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		h := ui.Column().Style(s.Gap(t.Space(1)))
		h.Children(func() {
			// TODO(mygo 1.0): .FontSize(hs.Size * t.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .FontWeight(hs.Weight) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontWeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			e := ui.Text(text).Style(s.FontSize(hs.Size*t.FontSize), s.FontWeight(s.Weight(hs.Weight)))
			if hs.Color.A != 0 {
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				e.Style(s.TextColor(hs.Color))
			}
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if hs.Rule {
				// TODO(mygo 1.0): .Background(th.Rule) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(th.Rule))
			}
		})
		if markdown.Slug(text) == *anchor && !*done {
			*done = true
			// TODO(mygo 1.0): .ScrollIntoView takes ui.ScrollIntoViewOptions{Align: …} in 1.0 (zero: as little as shows it) and returns nothing
			h.ScrollIntoView()
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			c.After(time.Millisecond)
		}
		return true
	}
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	*done = false
	out := root.Children(func() {
		markdown.View(m.Text, *md)
	})
	if *anchor != "" {
		*left--
		if *left <= 0 {
			*anchor = ""
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			c.After(time.Millisecond)
		}
	}
	return out
}
