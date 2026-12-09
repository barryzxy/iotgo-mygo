# typography

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Abbr(abbr string; full string) ui.Element`

Abbr is dotted text with a full-term tooltip.

### `AnchorHeading(text string; anchor string) ui.Element`

AnchorHeading adds a hover anchor that copies its fragment.

### `Blockquote(quote string) ui.Element`

Blockquote is a quote beside a growing accent bar.

### `BulletList(items []string) ui.Element`

BulletList staggers bulleted items into view.

### `Clamp(text string; lines int; open *ui.Signal[bool]; o ClampOptions) ui.Element`

Clamp limits text lines and springs when toggled.

### `DefinitionList(items []Definition) ui.Element`

DefinitionList fades term and description rows in.

### `Display(text string) ui.Element`

Display is hero text fading up on arrival.

### `ExternalLink(label string; url string) ui.Element`

ExternalLink is a link with an arrow nudging on hover.

### `Eyebrow(text string) ui.Element`

Eyebrow is an accent label sliding in.

### `Footnote(number int; note string; open *ui.Signal[bool]) ui.Element`

Footnote is a superscript number with a popover note.

### `Heading(text string; level int) ui.Element`

Heading is a leveled heading fading in.

### `Highlight(text string) ui.Element`

Highlight sweeps a marker behind its text.

### `Kbd(label string; pressed *ui.Signal[bool]) ui.Element`

Kbd is a key cap pressing while its caller says it is down.

### `KeyCombo(labels []string; matched *ui.Signal[bool]) ui.Element`

KeyCombo presses its caps in sequence while its caller says they matched.

### `Lead(text string) ui.Element`

Lead is large introductory text fading in.

### `LoadingDots(label string) ui.Element`

LoadingDots cycles three dots beside a label.

### `Mark(text string) ui.Element`

Mark fades in a search-match highlight.

### `Monogram(name string) ui.Element`

Monogram is a colored circle of name initials.

### `NumberedList(items []string) ui.Element`

NumberedList staggers numbered items into view.

### `Prose(paragraphs []string) ui.Element`

Prose spaces long-form paragraphs and fades in.

### `PullQuote(quote string; attribution string) ui.Element`

PullQuote is large centered quoted text fading up.

### `ReadMore(text string; lines int; open *ui.Signal[bool]; o ReadMoreOptions) ui.Element`

ReadMore fades a clamped tail and expands on click.

### `Ruby(base string; annotation string) ui.Element`

Ruby places a fading annotation over base text.

### `Text(text string; o TextOptions) ui.Element`

Text draws text in a type role, scaled by the theme.

### `TextLink(label string; url string) ui.Element`

TextLink is a link whose underline grows on hover.

### `Truncate(text string) ui.Element`

Truncate is one ellipsized line with a tooltip.

## 类型

### `type ClampOptions { More, Less string (More and Less label the toggle.) }`

### `type Definition { Term, Description string }`

### `type LabelOptions { Required bool (Required shows a danger mark.) }`

### `type ReadMoreOptions { Label string (Label names the expand action.) }`

### `type RelativeTimeOptions { Now, Minute, Hour, Day string; AgoSuffix, InPrefix string }`

### `type TextOptions { Role theme.Role (Role picks the type scale; the zero value is body text.); Size float32 (Size overrides the role's size in DIP.); Weight int (Weight overrides the role's weight.); Color s.Color (Color overrides the inherited text color; alpha zero means inherit.); Lines int (Lines caps the text: one line truncates, more lines clamp.); Align s.Alignment (Align justifies the text on its main axis.); Mono bool (Mono switches to the monospace stack.); Tooltip string (Tooltip names cut-off text; empty falls back to the text itself.); Transition bool (Transition fades the words as they turn over. Off by default, because a) }`

