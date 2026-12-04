# content

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `APIRow(c *ui.Context, method string; path string; text string; o APIRowOptions)`

APIRow is a method, a path and a description.

### `Admonition(c *ui.Context, kind AdmonitionKind; title string; text string; o AdmonitionOptions)`

Admonition is a note, tip, warning or danger block.

### `Article(c *ui.Context, title string; body []string; o ArticleOptions)`

Article is a title, a byline and paragraphs.

### `CaptionedImage(c *ui.Context, img *ui.Bitmap; caption string; o CaptionedImageOptions)`

CaptionedImage is an image with a caption below.

### `DocCodeTabs(c *ui.Context, samples []CodeSample; picked *int; o DocCodeTabsOptions)`

DocCodeTabs shows code per language tab; cue Select.

### `DocCrumbs(c *ui.Context, path []string)`

DocCrumbs is a doc page's path, current part last.

### `DocSearch(c *ui.Context, query *string; pages []DocPage; picked *string; o DocSearchOptions)`

DocSearch filters pages by query, grouped by section; cue Select.

### `DocSidebar(c *ui.Context, sections []DocSection; current *string)`

DocSidebar is a doc tree; folds report too; cue Select.

### `DocSteps(c *ui.Context, steps []DocStep)`

DocSteps are numbered steps joined by a line.

### `DocTOC(c *ui.Context, items []Heading; active *int; o DocTOCOptions)`

DocTOC is a page outline; cue Select.

### `EditLink(c *ui.Context, url string; updated time.Time; o EditLinkOptions)`

EditLink opens the page source; cue Tap.

### `Embed(c *ui.Context, title string; o EmbedOptions; body func())`

Embed frames embedded content under a titled bar.

### `Footnotes(c *ui.Context, notes []string; back *int; o FootnotesOptions)`

Footnotes lists notes; every back click reports; cue Tap.

### `Glossary(c *ui.Context, terms []Term; o GlossaryOptions)`

Glossary lists terms under their first letter.

### `LinkCard(c *ui.Context, title string; text string; link string; o LinkCardOptions)`

LinkCard is a titled link with a description; cue Tap.

### `Markdown(c *ui.Context, src string; o MarkdownOptions)`

Markdown is a styled view of Markdown text.

### `PrevNext(c *ui.Context, pages []string; current *int; o PrevNextOptions)`

PrevNext steps to a neighboring page; cue Tap.

### `PrintBar(c *ui.Context, link string; o PrintBarOptions)`

PrintBar offers print and copy-link actions; cue Tap.

### `PropTable(c *ui.Context, props []Prop; o PropTableOptions)`

PropTable lists props with types and defaults.

### `Quote(c *ui.Context, text string; source string; o QuoteOptions)`

Quote is a pull quote with its source.

### `ReadingTime(c *ui.Context, words int; o ReadingTimeOptions)`

ReadingTime shows the minutes a text takes to read.

### `StickyNote(c *ui.Context, text string; o StickyNoteOptions)`

StickyNote is a tinted paper note set at a tilt.

### `StoryTimeline(c *ui.Context, beats []Beat; o StoryTimelineOptions)`

StoryTimeline is dated beats along a rail, oldest first.

### `VersionSelect(c *ui.Context, versions []DocVersion; current *string; o VersionSelectOptions)`

VersionSelect picks a docs version; opening reports; cue Select.

### `WasHelpful(c *ui.Context, vote *Helpful; o WasHelpfulOptions)`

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

### `type MarkdownOptions { Title string }`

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

