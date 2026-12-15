# typography

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Abbr(abbr string; full string) ui.Element`

Abbr 是自绘点线下划线的文字，tooltip 给全词。

### `AnchorHeading(text string; anchor string) ui.Element`

AnchorHeading adds a hover anchor that copies its fragment.

### `Blockquote(quote string) ui.Element`

Blockquote 是一段引文，旁边配一根随入场变长的 Accent 竖条。

### `BulletList(items []string) ui.Element`

BulletList staggers bulleted items into view.

### `Clamp(text string; lines int; open *ui.Signal[bool]; o ClampOptions) ui.Element`

Clamp limits text lines and springs when toggled.

### `DefinitionList(items []Definition) ui.Element`

DefinitionList fades term and description rows in.

### `Display(text string) ui.Element`

Display 是主视觉大字，入场时向上淡入。

### `ExternalLink(label string; url string) ui.Element`

ExternalLink 是一条链接，悬停时箭头往外让一步。

### `Eyebrow(text string) ui.Element`

Eyebrow 是一枚 Accent 标签，滑着进场。

### `Footnote(number int; note string; open *ui.Signal[bool]) ui.Element`

Footnote 是一个上标数字，带一条浮出的注。

### `Heading(text string; level int) ui.Element`

Heading 是按层级的标题字，淡入进场。

### `Highlight(text string) ui.Element`

Highlight sweeps a marker behind its text.

### `Kbd(label string; pressed *ui.Signal[bool]) ui.Element`

Kbd 是一颗键帽，调用方说按住时它就压着。

### `KeyCombo(labels []string; matched *ui.Signal[bool]) ui.Element`

KeyCombo presses its caps in sequence while its caller says they matched.

### `Lead(text string) ui.Element`

Lead 是导语，字较大，淡入进场。

### `LoadingDots(label string) ui.Element`

LoadingDots cycles three dots beside a label.

### `Mark(text string) ui.Element`

Mark fades in a search-match highlight.

### `Monogram(name string) ui.Element`

Monogram 是一个染色圆，放名字的首字母。

### `NumberedList(items []string) ui.Element`

NumberedList staggers numbered items into view.

### `Prose(paragraphs []string) ui.Element`

Prose spaces long-form paragraphs and fades in.

### `PullQuote(quote string; attribution string) ui.Element`

PullQuote 是居中的大号引文，向上淡入。

### `ReadMore(text string; lines int; open *ui.Signal[bool]; o ReadMoreOptions) ui.Element`

ReadMore fades a clamped tail and expands on click.

### `Ruby(base string; annotation string) ui.Element`

Ruby places a fading annotation over base text.

### `Text(text string; o TextOptions) ui.Element`

Text 按一个排版角色画 text，字号由主题定。

### `TextLink(label string; url string) ui.Element`

TextLink 是一条链接，下划线在悬停时伸长。

### `Truncate(text string) ui.Element`

Truncate 是一行超出加省略号的字，配一条 tooltip。

## 类型

### `type ClampOptions { More, Less string (More and Less label the toggle.) }`

### `type Definition { Term, Description string }`

### `type LabelOptions { Required bool (Required shows a danger mark.) }`

### `type ReadMoreOptions { Label string (Label names the expand action.) }`

### `type RelativeTimeOptions { Now, Minute, Hour, Day string; AgoSuffix, InPrefix string }`

### `type TextOptions { Role theme.Role (Role picks the type scale; the zero value is body text.); Size float32 (Size overrides the role's size in DIP.); Weight int (Weight overrides the role's weight.); Color s.Color (Color overrides the inherited text color; alpha zero means inherit.); Lines int (Lines caps the text: one line truncates, more lines clamp.); Align s.Alignment (Align justifies the text on its main axis.); Mono bool (Mono switches to the monospace stack.); Tooltip string (Tooltip names cut-off text; empty falls back to the text itself.); Transition bool (Transition fades the words as they turn over. Off by default, because a) }`

