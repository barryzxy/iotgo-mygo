package content

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/theme"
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
func Markdown(c *ui.Context, src string, o MarkdownOptions) ui.Element {
	return markdownCard(c, src, o, false)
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
func markdownCard(c *ui.Context, src string, o MarkdownOptions, stream bool) ui.Element {
	if !stream && strings.TrimSpace(src) == "" {
		panic(fmt.Sprintf("content: Markdown %q needs text", o.Title))
	}
	t := c.Theme()
	root := card(c).Clip().Role(ui.RoleGroup)
	opts := ui.Local(root, "md", func() *markdown.Options { return &markdown.Options{} })
	styleMarkdown(*opts, o)
	return root.Children(func() {
		if o.Title != "" {
			ui.Row(c).FillWidth().Gap(t.Space(2)).AlignItems(ui.Center).Padding(theme.InsetCard.Pad(c)).
				Background(t.SurfaceHover).BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
				glyph(c, "file-text", 16).TextColor(t.TextMuted)
				ui.Text(c, o.Title).Font("monospace").FontSize(t.Rem(0.78)).Bold().Grow(1).MinWidth(0).SingleLine()
			})
		}
		c.Key("body")
		ui.Column(c).FillWidth().Padding(theme.InsetSection.Pad(c)).Children(func() {
			if stream {
				markdown.Stream(c, src, *opts).FillWidth()
			} else {
				markdown.View(c, src, *opts).FillWidth()
			}
		})
	})
}
