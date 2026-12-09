# content

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `APIRow(method string; path string; text string; o APIRowOptions) ui.Element`

APIRow is a method, a path and a description.

### `Admonition(kind AdmonitionKind; title string; text string; o AdmonitionOptions) ui.Element`

Admonition is a note, tip, warning or danger block.

### `Article(title string; body []string; o ArticleOptions) ui.Element`

Article is a title, a byline and paragraphs.

### `CaptionedImage(img *ui.Bitmap; caption string; o CaptionedImageOptions) ui.Element`

CaptionedImage is an image with a caption below.

### `DocCodeTabs(samples []CodeSample; picked *int; o DocCodeTabsOptions) ui.Element`

DocCodeTabs shows code per language tab; cue Select.

### `DocCrumbs(path []string) ui.Element`

DocCrumbs is a doc page's path, current part last.

### `DocSearch(query *string; pages []DocPage; picked *string; o DocSearchOptions) ui.Element`

DocSearch filters pages by query, grouped by section; cue Select.

### `DocSidebar(sections []DocSection; current *string) ui.Element`

DocSidebar is a doc tree; folds report too; cue Select.

### `DocSteps(steps []DocStep) ui.Element`

DocSteps are numbered steps joined by a line.

### `DocTOC(items []Heading; active *int; o DocTOCOptions) ui.Element`

DocTOC is a page outline; cue Select.

### `EditLink(url string; updated time.Time; o EditLinkOptions) ui.Element`

EditLink opens the page source; cue Tap.

### `Embed(title string; o EmbedOptions; body func()) ui.Element`

Embed frames embedded content under a titled bar.

### `Footnotes(notes []string; back *int; o FootnotesOptions) ui.Element`

Footnotes lists notes; every back click reports; cue Tap.

### `Glossary(terms []Term; o GlossaryOptions) ui.Element`

Glossary lists terms under their first letter.

### `LinkCard(title string; text string; link string; o LinkCardOptions) ui.Element`

LinkCard is a titled link with a description; cue Tap.

### `Markdown(src string; o MarkdownOptions) ui.Element`

Markdown is a styled view of Markdown text.

### `PrevNext(pages []string; current *int; o PrevNextOptions) ui.Element`

PrevNext steps to a neighboring page; cue Tap.

### `PrintBar(link string; o PrintBarOptions) ui.Element`

PrintBar offers print and copy-link actions; cue Tap.

### `PropTable(props []Prop; o PropTableOptions) ui.Element`

PropTable lists props with types and defaults.

### `Quote(text string; source string; o QuoteOptions) ui.Element`

Quote is a pull quote with its source.

### `ReadingTime(words int; o ReadingTimeOptions) ui.Element`

ReadingTime shows the minutes a text takes to read.

### `StickyNote(text string; o StickyNoteOptions) ui.Element`

StickyNote is a tinted paper note set at a tilt.

### `StoryTimeline(beats []Beat; o StoryTimelineOptions) ui.Element`

StoryTimeline is dated beats along a rail, oldest first.

### `VersionSelect(versions []DocVersion; current *string; o VersionSelectOptions) ui.Element`

VersionSelect picks a docs version; opening reports; cue Select.

### `WasHelpful(vote *Helpful; o WasHelpfulOptions) ui.Element`

WasHelpful asks yes or no about a page; cue Pop.

## 类型

### `type APIRowOptions { Deprecated bool; Label string }`

### `type AdmonitionKind { int }`

### `type AdmonitionOptions { Kinds [4]string }`

### `type ArticleOptions { Author, Role, Tag string; Photo, Cover *ui.Bitmap; Date time.Time; Minutes int; DateFormat, Read string (DateFormat is a layout; Read formats minutes.) }`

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

### `type MarkdownOptions { Title string; Theme *markdown.Theme (Theme replaces the renderer look; nil follows the window theme.); Extensions parser.Extensions (Extensions picks the syntax read beyond CommonMark.); Frontmatter bool (Frontmatter shows a leading YAML block as a foldable box.); OnLink func(url string) (OnLink handles clicks on a link; nil opens as ui.Link does.); LinkMenu func(m *ui.Menu, url string) (LinkMenu builds the context menu of a link to url.); LinkIcon func(dest string, size float32) (markdown.InlineObject, bool) (LinkIcon draws an object at the start of a link's text.); LinkColor func(dest string) (markdown.Color, bool) (LinkColor colors a link to dest in place of the theme's link color.); LoadImage func(url string) (ui.ImageSource, error) (LoadImage resolves image urls; markdown.FileImages loads files.); OnTask func(line int, checked bool) (OnTask makes task boxes live: source line and state asked for.); CodeBlock func(b *markdown.CodeBlockView) (CodeBlock builds fences in place of the default one.); Code map[string]func(b *markdown.CodeBlockView) (Code builds fences of the languages it lists, as "mermaid".); WrapCode bool (WrapCode wraps code lines rather than scrolling them sideways.); Math func(tex string) (Math builds display-math blocks from their TeX.); HTML func(html string) (HTML builds HTML blocks from their source.); Anchor string (Anchor scrolls to the heading of this slug on first show.); Reveal *markdown.Reveal (Reveal tunes the fade cadence of MarkdownStream only.) }`

### `type MarkdownStreamOptions { MarkdownOptions }`

### `type PrevNextOptions { Prev, Next string }`

### `type PrintBarOptions { Print, Share, Copied string }`

### `type Prop { Name, Type, Default, Text string; Required bool }`

### `type PropTableOptions { Title, Required, Default string }`

### `type QuoteOptions { Role, Cite string }`

### `type ReadingTimeOptions { WPM int; Progress float32 (Progress is the share read; above 0 shows Left.); Read, Left string }`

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

