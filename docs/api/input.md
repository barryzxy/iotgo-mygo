# input

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AddressField(c *ui.Context, value *Address; o AddressFieldOptions)`

AddressField edits street, city, region and postal code.

### `AdornedField(c *ui.Context, label string; value *string; prefix func(); suffix func(); o AdornedFieldOptions)`

AdornedField has prefix and suffix slots with focus tint.

### `Autocomplete(c *ui.Context, label string; value *string; suggestions []string)`

Autocomplete is a text input with filtering styled suggestions.

### `AutosizeInput(c *ui.Context, value *string; o AutosizeInputOptions)`

AutosizeInput follows its text width with a transition.

### `CVCField(c *ui.Context, value *string; o CVCFieldOptions)`

CVCField is three or four masked digits.

### `CardNumberField(c *ui.Context, value *string; o CardNumberFieldOptions)`

CardNumberField groups card digits and swaps its brand icon.

### `ClearableField(c *ui.Context, label string; value *string; o ClearableFieldOptions)`

ClearableField shows a clear button while text is present.

### `Combobox(c *ui.Context, label string; selected *string; options []string)`

Combobox is a styled combobox with a scaling popup.

### `CommandInput(c *ui.Context, label string; value *string; commands []string)`

CommandInput opens / commands and inserts a choice.

### `ConfirmPassword(c *ui.Context, password *string; confirm *string; o ConfirmPasswordOptions)`

ConfirmPassword compares two masked fields and draws a match mark.

### `CountedField(c *ui.Context, label string; value *string; o CountedFieldOptions)`

CountedField counts characters and warns near the limit.

### `CurrencyField(c *ui.Context, label string; value *float64; o CurrencyFieldOptions)`

CurrencyField prefixes currency and rounds to cents on blur.

### `DebouncedSearch(c *ui.Context, label string; query *string; reported *string; o DebouncedSearchOptions)`

DebouncedSearch reports a query after a pause.

### `EditableText(c *ui.Context, value *string; o EditableTextOptions)`

EditableText turns text into an input and saves with Enter.

### `EditableTitle(c *ui.Context, value *string; o EditableTitleOptions)`

EditableTitle is a heading-sized inline edit.

### `EmailField(c *ui.Context, label string; value *string; o EmailFieldOptions)`

EmailField validates its address when focus leaves.

### `ExpiryField(c *ui.Context, value *string; o ExpiryFieldOptions)`

ExpiryField formats MM/YY and validates its month.

### `FileNameField(c *ui.Context, label string; name *string; extension string; o FileNameFieldOptions)`

FileNameField edits a name while its extension stays fixed.

### `FilledField(c *ui.Context, label string; value *string; o FilledFieldOptions)`

FilledField is a filled field whose color animates.

### `FilterSearch(c *ui.Context, query *string; filters []string; selected *[]string; o FilterSearchOptions)`

FilterSearch has a search field with toggleable filter chips.

### `FindBar(c *ui.Context, open *bool; query *string; matches int; current *int; o FindBarOptions)`

FindBar is the styled sibling of ui.FindBar: while open is true it draws a query

### `FloatingLabel(c *ui.Context, label string; value *string; o FloatingLabelOptions)`

FloatingLabel floats its label on focus or value.

### `IBANField(c *ui.Context, value *string; o IBANFieldOptions)`

IBANField groups by four and validates the checksum.

### `IPField(c *ui.Context, value *string; o IPFieldOptions)`

IPField edits four octets and validates their range.

### `InputGroup(c *ui.Context, labels []string; values []*string; actionLabel string)`

InputGroup joins inputs and one action with shared borders.

### `IntegerField(c *ui.Context, label string; value *int; o IntegerFieldOptions)`

IntegerField types a whole number and nudges it by step.

### `JSONField(c *ui.Context, value *string; o JSONFieldOptions)`

JSONField edits JSON and fades in validation errors.

### `KeyValueField(c *ui.Context, rows *[]KeyValueRow; o KeyValueFieldOptions)`

KeyValueField edits rows of keys and values.

### `ListField(c *ui.Context, label string; items *[]string; o ListFieldOptions)`

ListField edits rows of strings with add and remove.

### `MarkdownEditor(c *ui.Context, source *string; o MarkdownEditorOptions)`

MarkdownEditor edits Markdown beside a cross-fading preview.

### `MaskedField(c *ui.Context, label string; value *string; mask string; o MaskedFieldOptions)`

MaskedField fills a mask such as ###-##-####.

### `MentionInput(c *ui.Context, label string; value *string; people []string)`

MentionInput opens @ suggestions and inserts a mention.

### `MultiCombo(c *ui.Context, label string; chosen *[]string; options []string)`

MultiCombo adds chosen items as removable chips.

### `NameField(c *ui.Context, given *string; family *string; o NameFieldOptions)`

NameField edits given and family names in one row.

### `NoteInput(c *ui.Context, value *string; placeholder string)`

NoteInput is a borderless text area with a fading placeholder.

### `NumberField(c *ui.Context, label string; value *float64; o NumberFieldOptions)`

NumberField has arrows, keys and rolling digits.

### `NumberInput(c *ui.Context, label string; value *float64; o NumberInputOptions)`

NumberInput types a number, and steps it by arrow or key.

```go
box := input.NumberInput(c, "Slave ID", &s.slave, input.NumberInputOptions{
	Min: 1, Max: 247, Step: 1,
}).Width(110)
if box.Changed() {
	s.dirty = true
}
```

### `OTPInput(c *ui.Context, value *string; length int; o OTPInputOptions)`

OTPInput is n digit boxes with paste and completion cues.

### `PasswordField(c *ui.Context, label string; value *string; o PasswordFieldOptions)`

PasswordField masks input, reveals it and shows strength.

### `PercentField(c *ui.Context, label string; value *float64)`

PercentField is a percent suffix clamped from zero to 100.

### `PhoneField(c *ui.Context, label string; value *string; o PhoneFieldOptions)`

PhoneField groups digits as they are typed.

### `PinInput(c *ui.Context, value *string; length int; o PinInputOptions)`

PinInput is masked digit boxes with popping dots.

### `PortField(c *ui.Context, label string; value *int; o PortFieldOptions)`

PortField edits a port from 1 through 65535.

### `QuantityInput(c *ui.Context, label string; value *int; o QuantityInputOptions)`

QuantityInput is minus, a rolling value and plus.

### `RegexField(c *ui.Context, pattern *string; sample string; o RegexFieldOptions)`

RegexField shows a match count for a pattern and sample.

### `RichEditor(c *ui.Context, doc *richtext.Document)`

RichEditor is a rich text editor with a styled toolbar.

### `SearchField(c *ui.Context, value *string; o SearchFieldOptions)`

SearchField has a search icon, clear button and Escape clearing.

### `SearchHistory(c *ui.Context, query *string; history *[]string; o SearchHistoryOptions)`

SearchHistory keeps recent searches below its input.

### `SignaturePad(c *ui.Context, o SignaturePadOptions)`

SignaturePad draws pointer strokes and clears them.

### `SlugField(c *ui.Context, title string; slug *string; locked *bool; o SlugFieldOptions)`

SlugField derives a slug from a title until locked.

### `TemplateField(c *ui.Context, label string; value *string; variables []string; o TemplateFieldOptions)`

TemplateField inserts variable tokens from a menu.

### `TextArea(c *ui.Context, value *string; o TextAreaOptions)`

TextArea grows with its lines and transitions height.

### `TextField(c *ui.Context, label string; value *string; o TextFieldOptions)`

TextField is a labeled input with a shaking error.

### `TextInput(c *ui.Context, value *string; o TextInputOptions)`

TextInput is a bordered input with nothing wrapped around it. The element it

```go
field := input.TextInput(c, &a.host, input.TextInputOptions{LeadingIcon: "globe"}).Label("Host")
if field.Submitted() {
	a.connect()
}
```

### `TokenField(c *ui.Context, tags *[]string; draft *string; o TokenFieldOptions)`

TokenField adds chips with Enter or comma.

### `URLField(c *ui.Context, label string; value *string; o URLFieldOptions)`

URLField keeps a scheme and validates hosts on blur.

### `UnderlineField(c *ui.Context, label string; value *string; o UnderlineFieldOptions)`

UnderlineField grows an underline from its center on focus.

### `UnitField(c *ui.Context, label string; value *float64; unit *string; units []string; o UnitFieldOptions)`

UnitField pairs a number with a unit select.

### `VerifyField(c *ui.Context, label string; code *string; o VerifyFieldOptions)`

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

### `type TextAreaOptions { MinLines, MaxLines int (MinLines and MaxLines bound height; zero is 3-8.); Placeholder string; Buffer *ui.TextBuffer (Buffer edits lines in place of value.) }`

### `type TextFieldOptions { Placeholder, Help, Error string (Placeholder, Help and Error are caller copy.); LeadingIcon string (LeadingIcon is a kebab icon name inside the field.); Buffer *ui.TextBuffer (Buffer edits indexed text in place of value.); ReadOnly bool (ReadOnly keeps the text selectable and copyable but out of reach.) }`

### `type TextInputOptions { Placeholder string (Placeholder is what an empty field shows; caller copy.); LeadingIcon string (LeadingIcon is a kebab icon name painted inside the field. It is); ReadOnly bool (ReadOnly keeps the text selectable and copyable but out of reach.) }`

### `type TokenFieldOptions { Placeholder string (Placeholder is caller copy.) }`

### `type URLFieldOptions { Scheme, Placeholder, Error string (Scheme, Placeholder and Error are caller copy.) }`

### `type UnderlineFieldOptions { Placeholder string (Placeholder is caller copy.) }`

### `type UnitFieldOptions { Min, Max, Step float64 (Min, Max and Step bound the number.) }`

### `type VerifyFieldOptions { Placeholder, Send, Resend string (Placeholder, Send and Resend are copy; Countdown defaults to 3s.); Countdown time.Duration }`

