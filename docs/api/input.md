# input

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AddressField(value *Address; o AddressFieldOptions) ui.Element`

AddressField edits street, city, region and postal code.

### `AdornedField(label string; value *string; prefix func(); suffix func(); o AdornedFieldOptions) ui.Element`

AdornedField has prefix and suffix slots with focus tint.

### `Autocomplete(label string; value *string; suggestions []string) ui.Element`

Autocomplete is a text input with filtering styled suggestions.

### `AutosizeInput(value *string; o AutosizeInputOptions) ui.Element`

AutosizeInput follows its text width with a transition.

### `CVCField(value *string; o CVCFieldOptions) ui.Element`

CVCField is three or four masked digits.

### `CardNumberField(value *string; o CardNumberFieldOptions) ui.Element`

CardNumberField groups card digits and swaps its brand icon.

### `ClearableField(label string; value *string; o ClearableFieldOptions) ui.Element`

ClearableField shows a clear button while text is present.

### `Combobox(label string; selected *string; options []string) ui.Element`

Combobox is a styled combobox with a scaling popup.

### `CommandInput(label string; value *string; commands []string) ui.Element`

CommandInput opens / commands and inserts a choice.

### `ConfirmPassword(password *string; confirm *string; o ConfirmPasswordOptions) ui.Element`

ConfirmPassword compares two masked fields and draws a match mark.

### `CountedField(label string; value *string; o CountedFieldOptions) ui.Element`

CountedField counts characters and warns near the limit.

### `CurrencyField(label string; value *float64; o CurrencyFieldOptions) ui.Element`

CurrencyField prefixes currency and rounds to cents on blur.

### `DebouncedSearch(label string; query *string; reported *string; o DebouncedSearchOptions) ui.Element`

DebouncedSearch reports a query after a pause.

### `EditableText(value *string; o EditableTextOptions) ui.Element`

EditableText turns text into an input and saves with Enter.

### `EditableTitle(value *string; o EditableTitleOptions) ui.Element`

EditableTitle is a heading-sized inline edit.

### `EmailField(label string; value *string; o EmailFieldOptions) ui.Element`

EmailField validates its address when focus leaves.

### `ExpiryField(value *string; o ExpiryFieldOptions) ui.Element`

ExpiryField formats MM/YY and validates its month.

### `FileNameField(label string; name *string; extension string; o FileNameFieldOptions) ui.Element`

FileNameField edits a name while its extension stays fixed.

### `FilledField(label string; value *string; o FilledFieldOptions) ui.Element`

FilledField is a filled field whose color animates.

### `FilterSearch(query *string; filters []string; selected *[]string; o FilterSearchOptions) ui.Element`

FilterSearch has a search field with toggleable filter chips.

### `FindBar(open *ui.Signal[bool]; query *ui.Signal[string]; matches func() int; current *ui.Signal[int]; o FindBarOptions) ui.Element`

FindBar is the styled sibling of ui.FindBar: while open is true it draws a query

```go
found := ui.NewMemo(func() []int { return find(doc.Get(), query.Get()) })
input.FindBar(finding, query, func() int { return len(found.Get()) }, match)
```

### `FloatingLabel(label string; value *string; o FloatingLabelOptions) ui.Element`

FloatingLabel floats its label on focus or value.

### `IBANField(value *string; o IBANFieldOptions) ui.Element`

IBANField groups by four and validates the checksum.

### `IPField(value *string; o IPFieldOptions) ui.Element`

IPField edits four octets and validates their range.

### `InputGroup(labels []string; values []*string; actionLabel string) ui.Element`

InputGroup joins inputs and one action with shared borders.

### `IntegerField(label string; value *int; o IntegerFieldOptions) ui.Element`

IntegerField types a whole number and nudges it by step.

### `JSONField(value *string; o JSONFieldOptions) ui.Element`

JSONField edits JSON and fades in validation errors.

### `KeyValueField(rows *[]KeyValueRow; o KeyValueFieldOptions) ui.Element`

KeyValueField edits rows of keys and values.

### `ListField(label string; items *[]string; o ListFieldOptions) ui.Element`

ListField edits rows of strings with add and remove.

### `MarkdownEditor(source *string; o MarkdownEditorOptions) ui.Element`

MarkdownEditor edits Markdown beside a cross-fading preview.

### `MaskedField(label string; value *string; mask string; o MaskedFieldOptions) ui.Element`

MaskedField fills a mask such as ###-##-####.

### `MentionInput(label string; value *string; people []string) ui.Element`

MentionInput opens @ suggestions and inserts a mention.

### `MultiCombo(label string; chosen *[]string; options []string) ui.Element`

MultiCombo adds chosen items as removable chips.

### `NameField(given *string; family *string; o NameFieldOptions) ui.Element`

NameField edits given and family names in one row.

### `NoteInput(value *string; placeholder string) ui.Element`

NoteInput is a borderless text area with a fading placeholder.

### `NumberField(label string; value *float64; o NumberFieldOptions) ui.Element`

NumberField has arrows, keys and rolling digits.

### `NumberInput(label string; value *ui.Signal[float64]; o NumberInputOptions) ui.Element`

NumberInput types a number, and steps it by arrow or key.

```go
box := input.NumberInput("Slave ID", app.slave, input.NumberInputOptions{
	Min: 1, Max: 247, Step: 1,
})
box.Style(style.Width(110))
box.OnChange(func() {
	s.dirty = true
})
```

### `OTPInput(value *string; length int; o OTPInputOptions) ui.Element`

OTPInput is n digit boxes with paste and completion cues.

### `PasswordField(label string; value *string; o PasswordFieldOptions) ui.Element`

PasswordField masks input, reveals it and shows strength.

### `PercentField(label string; value *float64) ui.Element`

PercentField is a percent suffix clamped from zero to 100.

### `PhoneField(label string; value *string; o PhoneFieldOptions) ui.Element`

PhoneField groups digits as they are typed.

### `PinInput(value *string; length int; o PinInputOptions) ui.Element`

PinInput is masked digit boxes with popping dots.

### `PortField(label string; value *int; o PortFieldOptions) ui.Element`

PortField edits a port from 1 through 65535.

### `QuantityInput(label string; value *int; o QuantityInputOptions) ui.Element`

QuantityInput is minus, a rolling value and plus.

### `RegexField(pattern *string; sample string; o RegexFieldOptions) ui.Element`

RegexField shows a match count for a pattern and sample.

### `RichEditor(doc *richtext.Document) ui.Element`

RichEditor is a rich text editor with a styled toolbar.

### `SearchField(value *string; o SearchFieldOptions) ui.Element`

SearchField has a search icon, clear button and Escape clearing.

### `SearchHistory(query *ui.Signal[string]; history *[]string; o SearchHistoryOptions) ui.Element`

SearchHistory keeps recent searches below its input.

```go
query, history := ui.NewSignal(""), []string{}
input.SearchHistory(query, &history, input.SearchHistoryOptions{})
```

### `SignaturePad(o SignaturePadOptions) ui.Element`

SignaturePad draws pointer strokes and clears them.

### `SlugField(title func() string; slug *string; locked *bool; o SlugFieldOptions) ui.Element`

SlugField derives a slug from a title until locked.

```go
title := ui.NewSignal("My First Post")
input.SlugField(title.Get, &slug, &locked, input.SlugFieldOptions{})
```

### `TemplateField(label string; value *string; variables []string; o TemplateFieldOptions) ui.Element`

TemplateField inserts variable tokens from a menu.

### `TextArea(value *string; o TextAreaOptions) ui.Element`

TextArea grows with its lines and transitions height.

### `TextField(label string; value *string; o TextFieldOptions) ui.Element`

TextField is a labeled input with a shaking error.

### `TextInput(value *string; o TextInputOptions) *ui.TextInputElement`

TextInput is a bordered input with nothing wrapped around it. It hands back

```go
field := input.TextInput(&a.host, input.TextInputOptions{LeadingIcon: "globe"})
field.Label("Host")
field.OnSubmit(a.connect)
```

### `TokenField(tags *[]string; draft *string; o TokenFieldOptions) ui.Element`

TokenField adds chips with Enter or comma.

### `URLField(label string; value *string; o URLFieldOptions) ui.Element`

URLField keeps a scheme and validates hosts on blur.

### `UnderlineField(label string; value *string; o UnderlineFieldOptions) ui.Element`

UnderlineField grows an underline from its center on focus.

### `UnitField(label string; value *float64; unit *string; units []string; o UnitFieldOptions) ui.Element`

UnitField pairs a number with a unit select.

### `VerifyField(label string; code *string; o VerifyFieldOptions) ui.Element`

VerifyField has a send button with a countdown.

## 类型

### `type Address { Street, City, Region, Postal string }`

### `type AddressFieldOptions { Street, City, Region, Postal string (Street, City, Region and Postal are row labels.) }`

### `type AdornedFieldOptions { Placeholder string (Placeholder is caller copy.) }`

### `type AutosizeInputOptions { Placeholder string (Placeholder is caller copy; MinWidth and MaxWidth bound the field.); MinWidth, MaxWidth float32 }`

### `type CVCFieldOptions { Label, Error string (Label and Error are caller copy.) }`

### `type CardNumberFieldOptions { Label string (Label is caller copy.) }`

### `type ClearableFieldOptions { Placeholder, Clear string (Placeholder and Clear label the field and action.) }`

### `type ConfirmPasswordOptions { Password, Confirm, Error string (Password, Confirm and Error are caller copy.) }`

### `type CountedFieldOptions { Placeholder string (Placeholder is caller copy; Max is the character limit.); Max int }`

### `type CurrencyFieldOptions { Currency string (Currency is the visible symbol or code.) }`

### `type DebouncedSearchOptions { Placeholder, Searching string (Placeholder and Searching are copy; Delay defaults to 300 ms.); Delay time.Duration }`

### `type EditableTextOptions { Placeholder string (Placeholder shows while the value is empty.) }`

### `type EditableTitleOptions { Placeholder string (Placeholder shows while the title is empty.) }`

### `type EmailFieldOptions { Placeholder, Error string (Placeholder and Error are caller copy.) }`

### `type ExpiryFieldOptions { Label, Error string (Label and Error are caller copy.) }`

### `type FileNameFieldOptions { Placeholder string (Placeholder is caller copy.) }`

### `type FilledFieldOptions { Placeholder string (Placeholder is caller copy.) }`

### `type FilterSearchOptions { Placeholder string (Placeholder is caller copy.) }`

### `type FindBarOptions { Placeholder string (Placeholder is the query field's empty text (caller copy).); Prev, Next, Done string (Prev, Next and Done label the steppers and the close button.); Of string (Of joins position and total in the counter, as "3 of 12".); NoMatches string (NoMatches shows when a non-empty query finds nothing (caller copy).) }`

### `type FloatingLabelOptions { Placeholder string (Placeholder is used while the value is empty.) }`

### `type IBANFieldOptions { Label, Error string (Label and Error are caller copy.) }`

### `type IPFieldOptions { Label, Placeholder, Error string (Label, Placeholder and Error are caller copy.) }`

### `type IntegerFieldOptions { Min, Max int (Min and Max bound the value.); Step int (Step is what an arrow moves by; 1 when empty.); Help, Error string (Help and Error are caller copy.) }`

### `type JSONFieldOptions { Label, Placeholder, Error string (Label, Placeholder and Error are caller copy.) }`

### `type KeyValueFieldOptions { Add, Key, Value string (Add, Key and Value are caller copy.) }`

### `type KeyValueRow { Key, Value string }`

### `type ListFieldOptions { Add, Item string (Add and Item are caller copy.) }`

### `type MarkdownEditorOptions { Placeholder string (Placeholder is caller copy.) }`

### `type MaskedFieldOptions { Label, Placeholder string (Label and Placeholder are caller copy.) }`

### `type NameFieldOptions { Given, Family string (Given and Family are placeholder copy.) }`

### `type NumberFieldOptions { Min, Max, Step float64 (Min, Max and Step bound keyboard changes.) }`

### `type NumberInputOptions { Min, Max, Step float64 (Min, Max and Step bound what is typed and what an arrow moves by.); NoStepper bool (NoStepper drops the arrows, for a cell with no room for them.); Placeholder string (Placeholder is what an empty field shows; caller copy.); Suffix string (Suffix is a unit painted inside the box, after the number.) }`

### `type OTPInputOptions { Label string (Label names the hidden input.) }`

### `type PasswordFieldOptions { Placeholder string (Placeholder is caller copy.) }`

### `type PhoneFieldOptions { CountryCode, Placeholder string (CountryCode and Placeholder are caller copy.) }`

### `type PinInputOptions { Label string (Label names the hidden input.) }`

### `type PortFieldOptions { Label, Error string (Label and Error are caller copy.) }`

### `type QuantityInputOptions { Min, Max int (Min and Max bound the quantity.) }`

### `type RegexFieldOptions { Label, Error, Matches string (Label, Error and Matches are caller copy.) }`

### `type SearchFieldOptions { Placeholder string (Placeholder is caller copy.) }`

### `type SearchHistoryOptions { Placeholder, Empty string (Placeholder and Empty are caller copy.) }`

### `type SignaturePadOptions { Width, Height float32 (Width and Height size the pad; Clear labels its action.); Clear string }`

### `type SlugFieldOptions { Label string (Label is caller copy.) }`

### `type TemplateFieldOptions { Placeholder, Insert string (Placeholder and Insert are caller copy.) }`

### `type TextAreaOptions { MinLines, MaxLines int (MinLines and MaxLines bound height; zero is 3-8.); Placeholder string; Buffer *ui.TextBuffer (Buffer edits lines in place of value.); ReadOnly bool (ReadOnly keeps the lines selectable and copyable but out of reach, the same) }`

### `type TextFieldOptions { Placeholder, Help string (Placeholder and Help are caller copy.); Error func() string (Error is the validation message, empty while the value is good. A 1.0 view); LeadingIcon string (LeadingIcon is a kebab icon name inside the field.); Buffer *ui.TextBuffer (Buffer edits indexed text in place of value.); ReadOnly bool (ReadOnly keeps the text selectable and copyable but out of reach.) }`

### `type TextInputOptions { Placeholder string (Placeholder is what an empty field shows; caller copy.); LeadingIcon string (LeadingIcon is a kebab icon name painted inside the field. It is); ReadOnly bool (ReadOnly keeps the text selectable and copyable but out of reach.); Password bool (Password masks the text, as a credential field does.) }`

### `type TokenFieldOptions { Placeholder string (Placeholder is caller copy.) }`

### `type URLFieldOptions { Scheme, Placeholder, Error string (Scheme, Placeholder and Error are caller copy.) }`

### `type UnderlineFieldOptions { Placeholder string (Placeholder is caller copy.) }`

### `type UnitFieldOptions { Min, Max, Step float64 (Min, Max and Step bound the number.) }`

### `type VerifyFieldOptions { Placeholder, Send, Resend string (Placeholder, Send and Resend are copy; Countdown defaults to 3s.); Countdown time.Duration }`

