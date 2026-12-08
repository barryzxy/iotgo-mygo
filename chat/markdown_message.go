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
		root.Style(s.AlignSelf(s.End))
	}
	md := ui.Local(root, "md", func() *markdown.Options { return &markdown.Options{} })
	anchor := ui.NewSignal[string]("")
	left := ui.Local(root, "left", func() int { return 0 })
	done := ui.NewSignal[bool](false)
	(*md).OnLink = func(url string) {
		switch {
		case strings.HasPrefix(url, "#"):
			anchor.Set(strings.ToLower(url[1:]))
			*left = 2
			c.After(time.Millisecond)
			sound.Play(sound.Open)
			kit.Log("MarkdownMessage", "anchor")
		case ui.SafeToOpen(url):
			c.OpenURL(url)
			sound.Play(sound.Open)
			kit.Log("MarkdownMessage", "link")
		default:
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
			ui.Row().Style(s.Align(s.Center), s.Padding(t.Space(1), t.Space(2))).Children(func() {
				kit.Muted(b.Language).Style(s.FontSize(t.Rem(0.8)), s.Grow(1))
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
		if anchor.Peek() == "" || b.Kind != parser.Heading || b.Level < 1 || b.Level > 6 {
			return false
		}
		hs := th.Headings[b.Level-1]
		text := parser.PlainText(d.Inlines(i))
		h := ui.Column().Style(s.Gap(t.Space(1)))
		h.Children(func() {
			e := ui.Text(text).Style(s.FontSize(hs.Size*t.FontSize), s.FontWeight(s.Weight(hs.Weight)))
			if hs.Color.A != 0 {
				e.Style(s.TextColor(hs.Color))
			}
			if hs.Rule {
				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(th.Rule))
			}
		})
		if markdown.Slug(text) == anchor.Peek() && !done.Peek() {
			done.Set(true)
			h.ScrollIntoView()
			c.After(time.Millisecond)
		}
		return true
	}
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	done.Set(false)
	out := root.Children(func() {
		markdown.View(m.Text, *md)
	})
	if anchor.Peek() != "" {
		*left--
		if *left <= 0 {
			anchor.Set("")
			c.After(time.Millisecond)
		}
	}
	return out
}
