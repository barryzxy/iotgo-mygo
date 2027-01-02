# content

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `APIRow(method string; path string; text string; o APIRowOptions) ui.Element`

APIRow 是一行方法、路径和说明。

### `Admonition(kind AdmonitionKind; title string; text string; o AdmonitionOptions) ui.Element`

Admonition 是一块提示、技巧、警告或危险块。

### `Article(title string; body []string; o ArticleOptions) ui.Element`

Article 是一个标题、一行署名和几段正文。

### `CaptionedImage(img *ui.Bitmap; caption string; o CaptionedImageOptions) ui.Element`

CaptionedImage 是一张图，下面配一行说明。

### `DocCodeTabs(samples []CodeSample; picked *int; o DocCodeTabsOptions) ui.Element`

DocCodeTabs 按语言分页签显示代码；提示音是 Select。

### `DocCrumbs(path []string) ui.Element`

DocCrumbs 是一个文档页的路径，当前那段排在最后。

### `DocSearch(query *string; pages []DocPage; picked *string; o DocSearchOptions) ui.Element`

DocSearch filters pages by query, grouped by section; cue Select.

### `DocSidebar(sections []DocSection; current *string) ui.Element`

DocSidebar 是一棵文档树；折叠也往外报；提示音是 Select。

### `DocSteps(steps []DocStep) ui.Element`

DocSteps are numbered steps joined by a line.

### `DocTOC(items []Heading; active *int; o DocTOCOptions) ui.Element`

DocTOC 是一页的大纲；提示音是 Select。

### `EditLink(url string; updated time.Time; o EditLinkOptions) ui.Element`

EditLink opens the page source; cue Tap.

### `Embed(title string; o EmbedOptions; body func()) ui.Element`

Embed frames embedded content under a titled bar.

### `Footnotes(notes []string; back *int; o FootnotesOptions) ui.Element`

Footnotes 列出各条脚注，每点一次回跳都往外报；提示音是 Tap。

### `Glossary(terms []Term; o GlossaryOptions) ui.Element`

Glossary 按词的首字母分组列出词条。

### `LinkCard(title string; text string; link string; o LinkCardOptions) ui.Element`

LinkCard 是一条带标题的链接，附一句说明；提示音是 Tap。

### `Markdown(src string; o MarkdownOptions) ui.Element`

Markdown 是把 Markdown 文本按样式排出来的视图。

### `MarkdownStream[V ui.StringValue](src V; o MarkdownStreamOptions) ui.Element`

MarkdownStream shows Markdown still being written, revealing it block by

### `PrevNext(pages []string; current *int; o PrevNextOptions) ui.Element`

PrevNext steps to a neighboring page; cue Tap.

### `PrintBar(link string; o PrintBarOptions) ui.Element`

PrintBar offers print and copy-link actions; cue Tap.

### `PropTable(props []Prop; o PropTableOptions) ui.Element`

PropTable 列出各属性，带着类型与默认值。

### `Quote(text string; source string; o QuoteOptions) ui.Element`

Quote 是一段拎出来放的引文，带着出处。

### `ReadingTime(words int; o ReadingTimeOptions) ui.Element`

ReadingTime shows the minutes a text takes to read.

### `StickyNote(text string; o StickyNoteOptions) ui.Element`

StickyNote 是一张染了色的纸片便签，斜着摆。

### `StoryTimeline(beats []Beat; o StoryTimelineOptions) ui.Element`

StoryTimeline 把带日期的节点沿一根轨排开，最早的在前。

### `VersionSelect(versions []DocVersion; current *string; o VersionSelectOptions) ui.Element`

VersionSelect 选一个文档版本；展开也往外报；提示音是 Select。

### `WasHelpful(vote *Helpful; o WasHelpfulOptions) ui.Element`

WasHelpful asks yes or no about a page; cue Pop.

## 类型

### `type APIRowOptions { Deprecated bool; Label string }`

### `type AdmonitionKind { int }`

### `type AdmonitionOptions { Kinds [4]string }`

### `type ArticleOptions { Author, Role, Tag string; Photo, Cover *ui.Bitmap; Date time.Time; Minutes int; DateFormat, Read string (DateFormat 是日期怎么写；Read 是「多少分钟」怎么写。) }`

### `type Beat { Date time.Time; Title, Text, Icon string }`

### `type CaptionedImageOptions { Credit string; Ratio float32 }`

### `type CodeSample { Name, Lang, Code string }`

### `type DocCodeTabsOptions { Copy string }`

### `type DocPage { Section, Title, Text string }`

### `type DocSearchOptions { Placeholder, Empty string }`

### `type DocSection { Title, Icon string; Pages []string }`

### `type DocStep { Title, Text string }`

### `type DocTOCOptions { Title string }`

### `type DocVersion { Name, Note string; Latest bool }`

### `type EditLinkOptions { Label, Updated, Date string }`

### `type EmbedOptions { Icon, Host string }`

### `type FootnotesOptions { Title, Back string }`

### `type GlossaryOptions { Title string }`

### `type Heading { Title string; Depth int }`

### `type Helpful { int }`

### `type LinkCardOptions { Icon, Host string }`

### `type MarkdownOptions { Title string; Theme *markdown.Theme (Theme replaces the renderer look; nil follows the window theme.); Extensions parser.Extensions (Extensions picks the syntax read beyond CommonMark.); Frontmatter bool (Frontmatter shows a leading YAML block as a foldable box.); OnLink func(url string) (OnLink handles clicks on a link; nil opens as ui.Link does.); LinkMenu func(m *ui.Menu, url string) (LinkMenu builds the context menu of a link to url.); LinkIcon func(dest string, size float32) (markdown.InlineObject, bool) (LinkIcon 在链接文字的开头画一个小图形。); LinkColor func(dest string) (markdown.Color, bool) (LinkColor colors a link to dest in place of the theme's link color.); LoadImage func(ctx context.Context, url string) (ui.ImageSource, error) (LoadImage resolves image urls; markdown.FileImages loads files.); OnTask func(line int, checked bool) (OnTask makes task boxes live: source line and state asked for.); CodeBlock func(b *markdown.CodeBlockView) (CodeBlock builds fences in place of the default one.); Code map[string]func(b *markdown.CodeBlockView) (Code builds fences of the languages it lists, as "mermaid".); WrapCode bool (WrapCode wraps code lines rather than scrolling them sideways.); Math func(tex string) (Math builds display-math blocks from their TeX.); HTML func(html string) (HTML builds HTML blocks from their source.); Anchor string (Anchor scrolls to the heading of this slug on first show.); Reveal *markdown.Reveal (Reveal tunes the fade cadence of MarkdownStream only.) }`

### `type MarkdownStreamOptions { MarkdownOptions }`

### `type PrevNextOptions { Prev, Next string }`

### `type PrintBarOptions { Print, Share, Copied string }`

### `type Prop { Name, Type, Default, Text string; Required bool }`

### `type PropTableOptions { Title, Required, Default string }`

### `type QuoteOptions { Role, Cite string }`

### `type ReadingTimeOptions { WPM int; Progress float32 (Progress 是已经读完的份额；大于 0 才显示 Left 那句。); Read, Left string }`

### `type StickyNoteOptions { Author string; Tint int; Tilt float32 }`

### `type StoryTimelineOptions { Date string }`

### `type Term { Word, Meaning string }`

### `type VersionSelectOptions { Label, Title, Latest string }`

### `type WasHelpfulOptions { Question, Yes, No, Thanks string }`

## 常量

### `Danger `

### `Helped `

### `NotHelped `

### `Note AdmonitionKind`

### `Tip `

### `Unrated Helpful`

### `Warning `

