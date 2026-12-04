package components

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// TokKind 标记一段代码文本的语法类别，渲染时映射到主题色。
type TokKind int

const (
	TokPlain TokKind = iota
	TokKeyword
	TokString
	TokComment
	TokNumber
	TokFunc
)

// token 是词法分析产物：一段连续同类文本。纯数据，便于单测。
type token struct {
	Text string
	Kind TokKind
}

// keywordsByLang 维护各语言关键字表；未列语言按通用处理（无关键字高亮）。
var keywordsByLang = map[string]map[string]bool{
	"go": set("func", "package", "import", "var", "const", "type", "struct", "interface",
		"if", "else", "for", "range", "return", "switch", "case", "default", "break",
		"continue", "go", "defer", "chan", "select", "map", "nil", "true", "false"),
	"javascript": set("function", "const", "let", "var", "if", "else", "for", "while",
		"return", "class", "extends", "new", "this", "import", "export", "from", "async",
		"await", "true", "false", "null", "undefined"),
	"typescript": set("function", "const", "let", "var", "if", "else", "for", "return",
		"class", "interface", "type", "extends", "implements", "new", "this", "import",
		"export", "from", "async", "await", "true", "false", "null", "undefined"),
	"python": set("def", "class", "import", "from", "as", "if", "elif", "else", "for",
		"while", "return", "in", "is", "not", "and", "or", "None", "True", "False",
		"lambda", "try", "except", "finally", "with", "pass", "yield"),
	"json": set("true", "false", "null"),
}

// tokenize 把源码切成 token 序列，识别 //、/* */、单双引号字符串、数字与关键字。
//
// 这是一个刻意简单的词法器，只求常见语言的可读着色，不求语法正确性；
// 逻辑纯、无 UI，在 code_test.go 覆盖注释/字符串/数字边界。
func tokenize(code, lang string) []token {
	kws := keywordsByLang[lang]
	var toks []token
	var buf strings.Builder
	flush := func(kind TokKind) {
		if buf.Len() > 0 {
			toks = append(toks, token{buf.String(), kind})
			buf.Reset()
		}
	}
	r := []rune(code)
	for i := 0; i < len(r); i++ {
		ch := r[i]
		// 行注释 // 与 #。
		if (ch == '/' && i+1 < len(r) && r[i+1] == '/') || (lang == "python" && ch == '#') {
			flush(TokPlain)
			j := i
			for j < len(r) && r[j] != '\n' {
				j++
			}
			toks = append(toks, token{string(r[i:j]), TokComment})
			i = j - 1
			continue
		}
		// 块注释 /* */。
		if ch == '/' && i+1 < len(r) && r[i+1] == '*' {
			flush(TokPlain)
			j := i + 2
			for j+1 < len(r) && !(r[j] == '*' && r[j+1] == '/') {
				j++
			}
			end := min(j+2, len(r))
			toks = append(toks, token{string(r[i:end]), TokComment})
			i = end - 1
			continue
		}
		// 字符串 " ' 和 ` 。
		if ch == '"' || ch == '\'' || ch == '`' {
			flush(TokPlain)
			quote := ch
			j := i + 1
			for j < len(r) {
				if r[j] == '\\' && j+1 < len(r) {
					j += 2
					continue
				}
				if r[j] == quote {
					j++
					break
				}
				if quote != '`' && r[j] == '\n' {
					break
				}
				j++
			}
			toks = append(toks, token{string(r[i:j]), TokString})
			i = j - 1
			continue
		}
		// 数字。
		if ch >= '0' && ch <= '9' {
			flush(TokPlain)
			j := i
			for j < len(r) && (isDigitOrHex(r[j]) || r[j] == '.' || r[j] == '_') {
				j++
			}
			toks = append(toks, token{string(r[i:j]), TokNumber})
			i = j - 1
			continue
		}
		// 标识符 / 关键字。
		if isIdentStart(ch) {
			j := i
			for j < len(r) && isIdent(r[j]) {
				j++
			}
			word := string(r[i:j])
			kind := TokPlain
			if kws != nil && kws[word] {
				kind = TokKeyword
			} else if j < len(r) && r[j] == '(' {
				kind = TokFunc
			}
			flush(TokPlain)
			toks = append(toks, token{word, kind})
			i = j - 1
			continue
		}
		buf.WriteRune(ch)
	}
	flush(TokPlain)
	return toks
}

// CodeProps 配置代码块。
type CodeProps struct {
	Language     string
	ShowLineNums bool
	Copyable     bool
	MaxHeight    float32
	Title        string
}

// Code 渲染一个语法高亮代码块，可选行号、复制按钮与滚动上限。
// 调用前应 c.Key("code") 给予稳定身份。
func Code(c *ui.Context, code string, p CodeProps) ui.Element {
	t := c.Theme()
	col := ui.Column(c).Shrink(0).AlignSelf(ui.Stretch).Radius(t.Radius).
		Border(1, t.Border).Background(t.Surface)
	col.Children(func() {
		// 顶部条：标题 + 复制。
		if p.Title != "" || p.Copyable {
			ui.Row(c).Shrink(0).Padding(6, 12).AlignItems(ui.Center).Justify(ui.SpaceBetween).
				BorderWidth(0, 0, 1, 0).BorderColor(t.Border).
				Children(func() {
					ui.Text(c, p.Title).Font(t.Font).FontSize(t.FontSize - 1).TextColor(t.TextMuted)
					if p.Copyable {
						CopyButton(c, code, CopyProps{Compact: true})
					}
				})
		}
		toks := tokenize(code, p.Language)
		lines := splitTokensByLine(toks)
		inner := ui.Row(c).Shrink(0).AlignSelf(ui.Stretch).Gap(0)
		inner.Children(func() {
			if p.ShowLineNums {
				ui.Column(c).Gap(0).Padding(10, 10, 10, 14).Justify(ui.Start).
					Children(func() {
						for i := range lines {
							ui.Text(c, itoaIdx(i+1)).Font(monoFont).
								FontSize(t.FontSize - 1).TextColor(t.TextMuted).SingleLine()
						}
					})
			}
			body := ui.Column(c).Grow(1).Shrink(1).Padding(10, 14).Clip()
			if p.MaxHeight > 0 {
				body = ui.Scroll(c).Grow(1).Shrink(1).MaxHeight(p.MaxHeight)
				body.Children(func() {
					ui.Column(c).Gap(0).Padding(10, 14).Children(func() {
						for _, ln := range lines {
							renderLine(c, t, ln)
						}
					})
				})
			} else {
				body.Children(func() {
					for _, ln := range lines {
						renderLine(c, t, ln)
					}
				})
			}
		})
	})
	return col
}

// Snippet 渲染一行可复制的行内代码，适合文档里的小段引用。
func Snippet(c *ui.Context, code string) ui.Element {
	t := c.Theme()
	btn := ui.ButtonBase(c).Label("Copy snippet").Tooltip(code).
		Radius(t.Radius).Padding(1, 6).Background(t.Text.Alpha(0.08))
	btn.Children(func() {
		ui.Text(c, code).Font(monoFont).FontSize(t.FontSize - 1).TextColor(t.Accent).SingleLine()
	})
	if btn.Clicked() {
		c.WriteClipboard(code)
	}
	return btn
}

// renderLine 用 RichText 绘制一行 token，套等宽字体。
func renderLine(c *ui.Context, t *ui.Theme, ln []token) {
	spans := make([]ui.Span, 0, len(ln)+1)
	for _, tk := range ln {
		spans = append(spans, ui.Span{
			Text:  tk.Text,
			Font:  monoFont,
			Size:  t.FontSize,
			Color: tokColor(t, tk.Kind),
		})
	}
	if len(spans) == 0 {
		spans = append(spans, ui.Span{Text: " ", Font: monoFont, Size: t.FontSize, Color: t.Text})
	}
	ui.RichText(c, spans...).SingleLine()
}

// splitTokensByLine 按换行把 token 切成每行的子序列，换行符本身丢弃。
func splitTokensByLine(toks []token) [][]token {
	lines := [][]token{{}}
	for _, tk := range toks {
		if !strings.Contains(tk.Text, "\n") {
			lines[len(lines)-1] = append(lines[len(lines)-1], tk)
			continue
		}
		parts := strings.Split(tk.Text, "\n")
		for k, part := range parts {
			if k > 0 {
				lines = append(lines, []token{})
			}
			if part != "" {
				lines[len(lines)-1] = append(lines[len(lines)-1], token{part, tk.Kind})
			}
		}
	}
	return lines
}

// tokColor 把语法类别映射到当前主题色，保持深浅色自适应。
func tokColor(t *ui.Theme, kind TokKind) ui.Color {
	switch kind {
	case TokKeyword:
		return t.Accent
	case TokString:
		return t.Success
	case TokComment:
		return t.TextMuted
	case TokNumber:
		return t.Warning
	case TokFunc:
		return t.Accent
	default:
		return t.Text
	}
}

// monoFont 是代码块首选等宽字体族名，交由 MyGo 字体回退处理缺失平台。
const monoFont = "monospace"

func isDigitOrHex(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F') || r == 'x' || r == 'X'
}
func isIdentStart(r rune) bool {
	return r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}
func isIdent(r rune) bool {
	return isIdentStart(r) || (r >= '0' && r <= '9')
}

// set 便捷构造关键字集合。
func set(words ...string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}
