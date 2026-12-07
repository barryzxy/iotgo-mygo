package content

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// MarkdownOptions title the view and wire it to the app. Each field maps
// onto the native renderer option of the same name; zero values keep the
// all-default look, so old calls behave exactly as before.
type MarkdownOptions struct {
	Title string
	// Theme replaces the renderer look; nil follows the window theme.
	Theme *markdown.Theme
	// Extensions picks the syntax read beyond CommonMark.
	Extensions parser.Extensions
	// Frontmatter shows a leading YAML block as a foldable box.
	Frontmatter bool
	// OnLink handles clicks on a link; nil opens as ui.Link does.
	OnLink func(url string)
	// LinkMenu builds the context menu of a link to url.
	LinkMenu func(m *ui.Menu, url string)
	// LinkIcon draws an object at the start of a link's text.
	LinkIcon func(dest string, size float32) (markdown.InlineObject, bool)
	// LinkColor colors a link to dest in place of the theme's link color.
	LinkColor func(dest string) (markdown.Color, bool)
	// LoadImage resolves image urls; markdown.FileImages loads files.
	LoadImage func(url string) (ui.ImageSource, error)
	// OnTask makes task boxes live: source line and state asked for.
	OnTask func(line int, checked bool)
	// CodeBlock builds fences in place of the default one.
	CodeBlock func(c *ui.Context, b *markdown.CodeBlockView)
	// Code builds fences of the languages it lists, as "mermaid".
	Code map[string]func(c *ui.Context, b *markdown.CodeBlockView)
	// WrapCode wraps code lines rather than scrolling them sideways.
	WrapCode bool
	// Math builds display-math blocks from their TeX.
	Math func(c *ui.Context, tex string)
	// HTML builds HTML blocks from their source.
	HTML func(c *ui.Context, html string)
	// Anchor scrolls to the heading of this slug on first show.
	Anchor string
	// Reveal tunes the fade cadence of MarkdownStream only.
	Reveal *markdown.Reveal
}

// Markdown is a styled view of Markdown text.
func Markdown(src string, o MarkdownOptions) ui.Element {
	return markdownCard(src, o, false)
}

// styleMarkdown copies o onto the cached native options; the cached struct
// keeps its image cache across frames.
func styleMarkdown(opts *markdown.Options, o MarkdownOptions) {
	opts.Theme = o.Theme
	opts.Extensions = o.Extensions
	if o.Frontmatter {
		opts.EnableFrontmatter()
	}
	opts.OnLink = o.OnLink
	opts.LinkMenu = o.LinkMenu
	opts.LinkIcon = o.LinkIcon
	opts.LinkColor = o.LinkColor
	opts.LoadImage = o.LoadImage
	opts.OnTask = o.OnTask
	opts.CodeBlock = o.CodeBlock
	opts.Code = o.Code
	opts.WrapCode = o.WrapCode
	opts.Math = o.Math
	opts.HTML = o.HTML
	opts.Anchor = o.Anchor
	if o.Reveal != nil {
		opts.Reveal = o.Reveal
	}
}

// markdownCard is the shared chrome: an optional title bar over the native
// view; stream picks the revealing renderer instead of the finished one.
func markdownCard(src string, o MarkdownOptions, stream bool) ui.Element {
	c := ui.Current()
	if !stream && strings.TrimSpace(src) == "" {
		panic(fmt.Sprintf("content: Markdown %q needs text", o.Title))
	}
	t := c.Theme()
	root := card().Style(s.Overflow(s.Clip)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	opts := ui.Local(root, "md", func() *markdown.Options { return &markdown.Options{} })
	styleMarkdown(*opts, o)
	return root.Children(func() {
		if o.Title != "" {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetCard.Pad()), s.Background(s.Palette.
				SurfaceHover), s.BorderColor(s.Palette.
				Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				glyph("file-text", 16).Style(s.TextColor(s.Palette.TextMuted))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Title).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			})
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("body")
		// TODO(mygo 1.0): .Padding(theme.InsetSection.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Padding(theme.InsetSection.Pad())).Children(func() {
			if stream {
				markdown.Stream(src, *opts).Style(s.Width(s.Fill))
			} else {
				markdown.View(src, *opts).FillWidth()
			}
		})
	})
}
