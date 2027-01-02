package content

import (
	"context"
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
	// LinkIcon 在链接文字的开头画一个小图形。
	LinkIcon func(dest string, size float32) (markdown.InlineObject, bool)
	// LinkColor colors a link to dest in place of the theme's link color.
	LinkColor func(dest string) (markdown.Color, bool)
	// LoadImage resolves image urls; markdown.FileImages loads files.
	// 1.0.0-beta.20 起原生那一位收 ctx（#4983）：没有视图还在等这个 URL、文档换了、
	// 或 SetImage 把 URL 顶掉时它会被取消，所以下面直接透出去而不是像 OnLink 那样包掉——
	// 包掉就等于替宿主丢掉取消与那份 128 MiB 的 LRU 缓存，而把 `markdown.FileImages(dir)`
	// 赋进来的宿主两边同变，一个字都不用改。
	LoadImage func(ctx context.Context, url string) (ui.ImageSource, error)
	// OnTask makes task boxes live: source line and state asked for.
	OnTask func(line int, checked bool)
	// CodeBlock builds fences in place of the default one.
	CodeBlock func(b *markdown.CodeBlockView)
	// Code builds fences of the languages it lists, as "mermaid".
	Code map[string]func(b *markdown.CodeBlockView)
	// WrapCode wraps code lines rather than scrolling them sideways.
	WrapCode bool
	// Math builds display-math blocks from their TeX.
	Math func(tex string)
	// HTML builds HTML blocks from their source.
	HTML func(html string)
	// Anchor scrolls to the heading of this slug on first show.
	Anchor string
	// Reveal tunes the fade cadence of MarkdownStream only.
	Reveal *markdown.Reveal
}

// Markdown 是把 Markdown 文本按样式排出来的视图。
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
	// OnLink 从 1.0.0-beta.15 起要回布尔：true 表示这条链接我接下了，false 才让
	// 视图去做内建那三条回退（滚 #锚点、开 http/https/mailto、其余忽略）。而 beta.14
	// 的 follow 是「OnLink 非空即由它处理，回退一条都不走」——所以这里把库自己的
	// func(url string) 包成恒返回 true，宿主看到的行为与升级前逐字相同；库不把原生
	// 的新签名透出去，是要宿主为一次链接点击改一遍回调，不值。
	// 必须显式写 else 分支清成 nil：styleMarkdown 写的是那一份跨帧缓存的结构，
	// 上一帧设过的闭包不抹掉就会留在这一帧上，替宿主多接一条它没打算接的链接。
	if o.OnLink != nil {
		onLink := o.OnLink
		opts.OnLink = func(url string) bool {
			onLink(url)
			return true
		}
	} else {
		opts.OnLink = nil
	}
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
	opts.Anchor = nil
	if o.Anchor != "" {
		// 1.0 的锚点是读数而非一次的值：落地时就那一处，所以闭包记下来。
		anchor := o.Anchor
		opts.Anchor = func() string { return anchor }
	}
	if o.Reveal != nil {
		opts.Reveal = o.Reveal
	}
}

// markdownCard is the shared chrome: an optional title bar over the native
// view; stream picks the revealing renderer instead of the finished one. src
// is a ui.StringValue, so a stream may hand in a reader and follow its text.
func markdownCard[V ui.StringValue](src V, o MarkdownOptions, stream bool) ui.Element {
	c := ui.Current()
	if text, ok := any(src).(string); ok && !stream && strings.TrimSpace(text) == "" {
		panic(fmt.Sprintf("content: Markdown %q needs text", o.Title))
	}
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Overflow(s.Clip)).Role(ui.RoleGroup)
	opts := &markdown.Options{}
	styleMarkdown(opts, o)
	return root.Children(func() {
		if o.Title != "" {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetCard.Pad()), s.Background(s.Palette.
				SurfaceHover), s.BorderColor(s.Palette.
				Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				glyph("file-text", 16).Style(s.TextColor(s.Palette.TextMuted))
				ui.Text(o.Title).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			})
		}
		ui.Column().Style(s.Width(s.Fill), s.Padding(theme.InsetSection.Pad())).Children(func() {
			if stream {
				markdown.Stream(src, false, opts).Style(s.Width(s.Fill))
			} else {
				markdown.View(src, opts).Style(s.Width(s.Fill))
			}
		}).Key("body")
	})
}
