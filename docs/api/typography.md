# typography

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Abbr(c *ui.Context, abbr string; full string)`

Abbr is dotted text with a full-term tooltip.

### `AnchorHeading(c *ui.Context, text string; anchor string)`

AnchorHeading adds a hover anchor that copies its fragment.

### `Blockquote(c *ui.Context, quote string)`

Blockquote is a quote beside a growing accent bar.

### `BulletList(c *ui.Context, items []string)`

BulletList staggers bulleted items into view.

### `Bytes(c *ui.Context, n int64)`

Bytes is a human byte size with rolling digits.

### `Caption(c *ui.Context, text string)`

Caption is small muted text with cross-fading changes.

### `Clamp(c *ui.Context, text string; lines int; open *bool; o ClampOptions)`

Clamp limits text lines and springs when toggled.

### `DefinitionList(c *ui.Context, items []Definition)`

DefinitionList fades term and description rows in.

### `DiffText(c *ui.Context, deleted string; inserted string)`

DiffText shows deleted and inserted text with changing fades.

### `Display(c *ui.Context, text string)`

Display is hero text fading up on arrival.

### `Duration(c *ui.Context, d time.Duration)`

Duration is a human duration with rolling digits.

### `ExternalLink(c *ui.Context, label string; url string)`

ExternalLink is a link with an arrow nudging on hover.

### `Eyebrow(c *ui.Context, text string)`

Eyebrow is an accent label sliding in.

### `Footnote(c *ui.Context, number int; note string; open *bool)`

Footnote is a superscript number with a popover note.

### `Heading(c *ui.Context, text string; level int)`

Heading is a leveled heading fading in.

### `Highlight(c *ui.Context, text string)`

Highlight sweeps a marker behind its text.

### `InlineCode(c *ui.Context, text string)`

InlineCode is monospace text on a surface pill.

### `Kbd(c *ui.Context, label string; pressed bool)`

Kbd is a key cap pressing on caller matches.

### `KeyCombo(c *ui.Context, labels []string; matched bool)`

KeyCombo presses its caps in sequence on a match.

### `Label(c *ui.Context, text string; o LabelOptions)`

Label is medium text with an optional required mark.

### `Lead(c *ui.Context, text string)`

Lead is large introductory text fading in.

### `LoadingDots(c *ui.Context, label string)`

LoadingDots cycles three dots beside a label.

### `Mark(c *ui.Context, text string)`

Mark fades in a search-match highlight.

### `Money(c *ui.Context, amount float64; currency string)`

Money shows a currency code and two decimals.

### `Monogram(c *ui.Context, name string)`

Monogram is a colored circle of name initials.

### `Number(c *ui.Context, value float64)`

Number is localized text with rolling digits.

### `NumberedList(c *ui.Context, items []string)`

NumberedList staggers numbered items into view.

### `Overline(c *ui.Context, text string)`

Overline is an uppercase spaced label with cross-fading changes.

### `Paragraph(c *ui.Context, text string)`

Paragraph is wrapping body text with cross-fading changes.

### `Percent(c *ui.Context, value float64)`

Percent is localized percent text with sign coloring.

### `Prose(c *ui.Context, paragraphs []string)`

Prose spaces long-form paragraphs and fades in.

### `PullQuote(c *ui.Context, quote string; attribution string)`

PullQuote is large centered quoted text fading up.

### `ReadMore(c *ui.Context, text string; lines int; open *bool; o ReadMoreOptions)`

ReadMore fades a clamped tail and expands on click.

### `RelativeTime(c *ui.Context, when time.Time; o RelativeTimeOptions)`

RelativeTime is relative text updating with the clock.

### `Ruby(c *ui.Context, base string; annotation string)`

Ruby places a fading annotation over base text.

### `Subtitle(c *ui.Context, text string)`

Subtitle is muted text whose changes cross-fade.

### `Text(c *ui.Context, text string; o TextOptions)`

Text draws text in a type role, scaled by the theme.

### `TextLink(c *ui.Context, label string; url string)`

TextLink is a link whose underline grows on hover.

### `Timestamp(c *ui.Context, when time.Time)`

Timestamp is localized date and time with a full tooltip.

### `Title(c *ui.Context, text string)`

Title is bold text whose changes cross-fade.

### `Truncate(c *ui.Context, text string)`

Truncate is one ellipsized line with a tooltip.

## 类型

### `type ClampOptions { More, Less string (More and Less label the toggle.) }`

### `type Definition { Term, Description string }`

### `type LabelOptions { Required bool (Required shows a danger mark.) }`

### `type ReadMoreOptions { Label string (Label names the expand action.) }`

### `type RelativeTimeOptions { Now, Minute, Hour, Day string; AgoSuffix, InPrefix string }`

### `type TextOptions { Role theme.Role (Role picks the type scale; the zero value is body text.); Size float32 (Size overrides the role's size in DIP.); Weight int (Weight overrides the role's weight.); Color ui.Color (Color overrides the inherited text color; alpha zero means inherit.); Lines int (Lines caps the text: one line truncates, more lines clamp.); Align ui.Align (Align justifies the text on its main axis.); Mono bool (Mono switches to the monospace stack.); Tooltip string (Tooltip names cut-off text; empty falls back to the text itself.); Transition bool (Transition fades the words as they turn over. Off by default, because a) }`

