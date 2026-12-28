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

### `Bytes[V kit.CountValue](n V) ui.Element`

Bytes 是人读的字节数；数字会滚动。

### `Caption[V ui.StringValue](text V) ui.Element`

Caption 是小号弱化文字，换内容时交叉淡入。

### `Clamp(text string; lines int; open *ui.Signal[bool]; o ClampOptions) ui.Element`

Clamp limits text lines and springs when toggled.

### `DefinitionList(items []Definition) ui.Element`

DefinitionList fades term and description rows in.

### `DiffText[D I ui.StringValue](deleted D; inserted I) ui.Element`

DiffText shows deleted and inserted text with changing fades.

### `Display(text string) ui.Element`

Display 是主视觉大字，入场时向上淡入。

### `Duration[V kit.SpanValue](d V) ui.Element`

Duration 是人读的时长；数字会滚动。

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

### `InlineCode[V ui.StringValue](text V) ui.Element`

InlineCode 是等宽文字，垫着一枚 Surface 药丸底。

### `Kbd(label string; pressed *ui.Signal[bool]) ui.Element`

Kbd 是一颗键帽，调用方说按住时它就压着。

### `KeyCombo(labels []string; matched *ui.Signal[bool]) ui.Element`

KeyCombo presses its caps in sequence while its caller says they matched.

### `Label[V ui.StringValue](text V; o LabelOptions) ui.Element`

Label 是中号字，可带一个必填标记。

### `Lead(text string) ui.Element`

Lead 是导语，字较大，淡入进场。

### `LoadingDots(label string) ui.Element`

LoadingDots cycles three dots beside a label.

### `Mark(text string) ui.Element`

Mark fades in a search-match highlight.

### `Money[V ui.FloatValue](amount V; currency string) ui.Element`

Money shows a currency code and two decimals.

### `Monogram(name string) ui.Element`

Monogram 是一个染色圆，放名字的首字母。

### `Number[V ui.FloatValue](value V) ui.Element`

Number 是按区域设置排出的数；数字会滚动。

### `NumberedList(items []string) ui.Element`

NumberedList staggers numbered items into view.

### `Overline[V ui.StringValue](text V) ui.Element`

Overline 是全大写、拉开字距的标签，换内容时交叉淡入。

### `Paragraph[V ui.StringValue](text V) ui.Element`

Paragraph 是会自动换行的正文，换内容时交叉淡入。

### `Percent[V ui.FloatValue](value V) ui.Element`

Percent 是按区域设置的百分数，按正负取涨跌色。

### `Prose(paragraphs []string) ui.Element`

Prose spaces long-form paragraphs and fades in.

### `PullQuote(quote string; attribution string) ui.Element`

PullQuote 是居中的大号引文，向上淡入。

### `ReadMore(text string; lines int; open *ui.Signal[bool]; o ReadMoreOptions) ui.Element`

ReadMore fades a clamped tail and expands on click.

### `RelativeTime[V kit.TimeValue](when V; o RelativeTimeOptions) ui.Element`

RelativeTime 是相对时间的写法，跟着时钟更新。

### `Ruby(base string; annotation string) ui.Element`

Ruby places a fading annotation over base text.

### `Subtitle[V ui.StringValue](text V) ui.Element`

Subtitle 是弱化文字，换内容时交叉淡入。

### `Text(text string; o TextOptions) ui.Element`

Text 按一个排版角色画 text，字号由主题定。

### `TextLink(label string; url string) ui.Element`

TextLink 是一条链接，下划线在悬停时伸长。

### `Timestamp[V kit.TimeValue](when V) ui.Element`

Timestamp 是按区域设置的日期与时间，tooltip 里给全。

### `Title[V ui.StringValue](text V) ui.Element`

Title 是粗体文字，换内容时交叉淡入。

### `Truncate(text string) ui.Element`

Truncate 是一行超出加省略号的字，配一条 tooltip。

## 类型

### `type ClampOptions { More, Less string (More and Less label the toggle.) }`

### `type Definition { Term, Description string }`

### `type LabelOptions { Required bool (Required shows a danger mark.) }`

### `type ReadMoreOptions { Label string (Label names the expand action.) }`

### `type RelativeTimeOptions { Now, Minute, Hour, Day string; AgoSuffix, InPrefix string }`

### `type TextOptions { Role theme.Role (Role picks the type scale; the zero value is body text.); Size float32 (Size overrides the role's size in DIP.); Weight int (Weight overrides the role's weight.); Color s.Color (Color overrides the inherited text color; alpha zero means inherit.); Lines int (Lines caps the text: one line truncates, more lines clamp.); Align s.Alignment (Align justifies the text on its main axis.); Mono bool (Mono switches to the monospace stack.); Tooltip string (Tooltip names cut-off text; empty falls back to the text itself.); Transition bool (Transition fades the words as they turn over. Off by default, because a) }`

