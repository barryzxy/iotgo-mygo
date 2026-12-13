# input

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AddressField(value *Address; o AddressFieldOptions) ui.Element`

AddressField 编辑street, city, region and postal code。

### `AdornedField(label string; value *string; prefix func(); suffix func(); o AdornedFieldOptions) ui.Element`

AdornedField has prefix and suffix slots with 焦点着色。

### `Autocomplete(label string; value *string; suggestions []string) ui.Element`

Autocomplete 是text input with filtering styled suggestions。

### `AutosizeInput(value *string; o AutosizeInputOptions) ui.Element`

AutosizeInput 跟随its text width with a transition。

### `CVCField(value *string; o CVCFieldOptions) ui.Element`

CVCField 是three or four masked digits。

### `CardNumberField(value *string; o CardNumberFieldOptions) ui.Element`

CardNumberField 分组card digits and swaps its brand icon。

### `ClearableField(label string; value *string; o ClearableFieldOptions) ui.Element`

ClearableField 显示a clear button while text is present。

### `Combobox(label string; selected *string; options []string) ui.Element`

Combobox 是styled combobox with a scaling popup。

### `CommandInput(label string; value *string; commands []string) ui.Element`

CommandInput 打开/ commands and inserts a choice。

### `ConfirmPassword(password *string; confirm *string; o ConfirmPasswordOptions) ui.Element`

ConfirmPassword 比较two masked fields and draws a match mark。

### `CountedField(label string; value *string; o CountedFieldOptions) ui.Element`

CountedField 计数characters and warns near the limit。

### `CurrencyField(label string; value *float64; o CurrencyFieldOptions) ui.Element`

CurrencyField 前缀currency and rounds to cents on blur。

### `DebouncedSearch(label string; query *string; reported *string; o DebouncedSearchOptions) ui.Element`

DebouncedSearch 上报a query after a pause。

### `EditableText(value *string; o EditableTextOptions) ui.Element`

EditableText 将text into an input and saves with Enter。

### `EditableTitle(value *string; o EditableTitleOptions) ui.Element`

EditableTitle 是heading-sized inline edit。

### `EmailField(label string; value *string; o EmailFieldOptions) ui.Element`

EmailField 校验its address when focus leaves。

### `ExpiryField(value *string; o ExpiryFieldOptions) ui.Element`

ExpiryField 格式化MM/YY and validates its month。

### `FileNameField(label string; name *string; extension string; o FileNameFieldOptions) ui.Element`

FileNameField 编辑a name while its extension stays fixed。

### `FilledField(label string; value *string; o FilledFieldOptions) ui.Element`

FilledField 是filled field whose color animates。

### `FilterSearch(query *string; filters []string; selected *[]string; o FilterSearchOptions) ui.Element`

FilterSearch has a 搜索 字段 with toggleable 筛选 chip。

### `FindBar(open *ui.Signal[bool]; query *ui.Signal[string]; matches func() int; current *ui.Signal[int]; o FindBarOptions) ui.Element`

FindBar 是the styled sibling of ui.FindBar：while open is true it draws a query。

```go
found := ui.NewMemo(func() []int { return find(doc.Get(), 查询.Get()) })。
input.FindBar(finding, 查询, func() int { return len(found.Get()) }, 匹配)。
```

### `FloatingLabel(label string; value *string; o FloatingLabelOptions) ui.Element`

FloatingLabel 浮动its label on focus or value。

### `IBANField(value *string; o IBANFieldOptions) ui.Element`

IBANField 分组by four and validates the checksum。

### `IPField(value *string; o IPFieldOptions) ui.Element`

IPField 编辑four octets and validates their range。

### `InputGroup(labels []string; values []*string; actionLabel string) ui.Element`

InputGroup 连接inputs and one action with shared borders。

### `IntegerField(label string; value *int; o IntegerFieldOptions) ui.Element`

IntegerField 输入a whole number and nudges it by step。

### `JSONField(value *string; o JSONFieldOptions) ui.Element`

JSONField 编辑JSON and fades in validation errors。

### `KeyValueField(rows *[]KeyValueRow; o KeyValueFieldOptions) ui.Element`

KeyValueField 编辑rows of keys and values。

### `ListField(label string; items *[]string; o ListFieldOptions) ui.Element`

ListField 编辑rows of strings with add and remove。

### `MarkdownEditor(source *string; o MarkdownEditorOptions) ui.Element`

MarkdownEditor 编辑Markdown beside a cross-fading preview。

### `MaskedField(label string; value *string; mask string; o MaskedFieldOptions) ui.Element`

MaskedField 填充a mask such as ###-##-####。

### `MentionInput(label string; value *string; people []string) ui.Element`

MentionInput 打开@ suggestions and inserts a mention。

### `MultiCombo(label string; chosen *[]string; options []string) ui.Element`

MultiCombo adds 所选 项 as removable chip。

### `NameField(given *string; family *string; o NameFieldOptions) ui.Element`

NameField 编辑given and family names in one row。

### `NoteInput(value *string; placeholder string) ui.Element`

NoteInput 是borderless text area with a fading placeholder。

### `NumberField(label string; value *float64; o NumberFieldOptions) ui.Element`

NumberField has arrows, keys and rolling 数字。

### `NumberInput(label string; value *ui.Signal[float64]; o NumberInputOptions) ui.Element`

NumberInput 输入a number, and steps it by arrow or key。

```go
说明：box := input.NumberInput("Slave ID", app.Slave, input.NumberInputOptions{。
说明：Min: 1, Max: 247, Step: 1,。
})
box.Style(style.宽度(110))。
说明：box.OnChange(func() {。
说明：s.dirty = true。
})
```

### `OTPInput(value *string; length int; o OTPInputOptions) ui.Element`

OTPInput 是n digit boxes with paste and completion cues。

### `PasswordField(label string; value *string; o PasswordFieldOptions) ui.Element`

PasswordField 掩码input, reveals it and shows strength。

### `PercentField(label string; value *float64) ui.Element`

PercentField 是percent suffix clamped from zero to 100。

### `PhoneField(label string; value *string; o PhoneFieldOptions) ui.Element`

PhoneField 分组digits as they are typed。

### `PinInput(value *string; length int; o PinInputOptions) ui.Element`

PinInput 是masked digit boxes with popping dots。

### `PortField(label string; value *int; o PortFieldOptions) ui.Element`

PortField 编辑a port from 1 through 65535。

### `QuantityInput(label string; value *int; o QuantityInputOptions) ui.Element`

QuantityInput 是minus, a rolling value and plus。

### `RegexField(pattern *string; sample string; o RegexFieldOptions) ui.Element`

RegexField 显示a match count for a pattern and sample。

### `RichEditor(doc *richtext.Document) ui.Element`

RichEditor 是rich text editor with a styled toolbar。

### `SearchField(value *string; o SearchFieldOptions) ui.Element`

SearchField has a 搜索 icon, clear 按钮 and Escape 清除。

### `SearchHistory(query *ui.Signal[string]; history *[]string; o SearchHistoryOptions) ui.Element`

SearchHistory 保持recent searches below its input。

```go
查询, 历史 := ui.NewSignal(""), []string{}。
input.SearchHistory(查询, &历史, input.SearchHistoryOptions{})。
```

### `SignaturePad(o SignaturePadOptions) ui.Element`

SignaturePad 绘制pointer strokes and clears them。

### `SlugField(title func() string; slug *string; locked *bool; o SlugFieldOptions) ui.Element`

SlugField 派生a slug from a title until locked。

```go
title := ui.NewSignal("My First 后")。
input.SlugField(title.Get, &slug, &锁定, input.SlugFieldOptions{})。
```

### `TemplateField(label string; value *string; variables []string; o TemplateFieldOptions) ui.Element`

TemplateField 插入variable tokens from a menu。

### `TextArea(value *string; o TextAreaOptions) *ui.TextAreaElement`

说明：TextArea grows with its lines and transitions height。

### `TextField(label string; value *string; o TextFieldOptions) ui.Element`

TextField 是labeled input with a shaking error。

### `TextInput(value *string; o TextInputOptions) *ui.TextInputElement`

TextInput 是bordered input with nothing wrapped around it. It hands back。

```go
字段 := input.TextInput(&a.宿主, input.TextInputOptions{LeadingIcon: "globe"})。
字段.Label("宿主")。
字段.OnSubmit(a.connect)。
```

### `TokenField(tags *[]string; draft *string; o TokenFieldOptions) ui.Element`

说明：TokenField adds chips with Enter or comma。

### `URLField(label string; value *string; o URLFieldOptions) ui.Element`

URLField 保持a scheme and validates hosts on blur。

### `UnderlineField(label string; value *string; o UnderlineFieldOptions) ui.Element`

UnderlineField grows an 下划线 from its center on 焦点。

### `UnitField(label string; value *float64; unit *string; units []string; o UnitFieldOptions) ui.Element`

UnitField pairs a 数字 with a unit select。

### `VerifyField(label string; code *string; o VerifyFieldOptions) ui.Element`

VerifyField has a send 按钮 with a 倒计时。

## 类型

### `type Address { Street, City, Region, Postal string }`

### `type AddressFieldOptions { Street, City, Region, Postal string (街道, City, Region and Postal are 行 文案。) }`

### `type AdornedFieldOptions { Placeholder string (Placeholder 是caller copy。) }`

### `type AutosizeInputOptions { Placeholder string (Placeholder 是caller copy；MinWidth and MaxWidth bound the field。); MinWidth, MaxWidth float32 }`

### `type CVCFieldOptions { Label, Error string (Label and Error 是调用方文案。) }`

### `type CardNumberFieldOptions { Label string (Label 是caller copy。) }`

### `type ClearableFieldOptions { Placeholder, Clear string (Placeholder and Clear label 字段 and action。) }`

### `type ConfirmPasswordOptions { Password, Confirm, Error string (Password, Confirm and Error 是调用方文案。) }`

### `type CountedFieldOptions { Placeholder string (Placeholder 是caller copy；Max is the character limit。); Max int }`

### `type CurrencyFieldOptions { Currency string (Currency 是the visible symbol or code。) }`

### `type DebouncedSearchOptions { Placeholder, Searching string (Placeholder and Searching are copy; Delay 默认 to 300 ms。); Delay time.Duration }`

### `type EditableTextOptions { Placeholder string (Placeholder 显示while the value is empty。) }`

### `type EditableTitleOptions { Placeholder string (Placeholder 显示while the title is empty。) }`

### `type EmailFieldOptions { Placeholder, Error string (Placeholder and Error 是调用方文案。) }`

### `type ExpiryFieldOptions { Label, Error string (Label and Error 是调用方文案。) }`

### `type FileNameFieldOptions { Placeholder string (Placeholder 是caller copy。) }`

### `type FilledFieldOptions { Placeholder string (Placeholder 是caller copy。) }`

### `type FilterSearchOptions { Placeholder string (Placeholder 是caller copy。) }`

### `type FindBarOptions { Placeholder string (Placeholder 是the query field's empty text (caller copy)。); Prev, Next, Done string (Prev, Next and Done label the 步进 and the Close 按钮。); Of string (Of 连接position and total in the counter, as "3 of 12"。); NoMatches string (NoMatches 显示when a non-empty query finds nothing (caller copy)。) }`

### `type FloatingLabelOptions { Placeholder string (Placeholder 是used while the value is empty。) }`

### `type IBANFieldOptions { Label, Error string (Label and Error 是调用方文案。) }`

### `type IPFieldOptions { Label, Placeholder, Error string (Label, Placeholder and Error 是调用方文案。) }`

### `type IntegerFieldOptions { Min, Max int (Min and Max 限制 the 值。); Step int (Step 是what an arrow moves by；1 when empty。); NoLabel bool (NoLabel 不画框上方那一行字段名：label 仍然是件与两颗箭头的无障碍名，只是不再); Help, Error string (Help and Error 是调用方文案。); OutOfRange string (OutOfRange 是「框里的数不在 Min..Max 之内」那一行的说法，调用方文案；留空则由件按 Min 与 Max 拼一句，形状与 PortField 那句相同。); NoRangeWarn bool (NoRangeWarn 连越界那句默认话也不拼：格子只染框边，底下不多长一行。) }`

### `type JSONFieldOptions { Label, Placeholder, Error string (Label, Placeholder and Error 是调用方文案。) }`

### `type KeyValueFieldOptions { Add, Key, Value string (Add, Key and Value 是调用方文案。) }`

### `type KeyValueRow { Key, Value string }`

### `type ListFieldOptions { Add, Item string (Add and Item 是调用方文案。) }`

### `type MarkdownEditorOptions { Placeholder string (Placeholder 是caller copy。) }`

### `type MaskedFieldOptions { Label, Placeholder string (Label and Placeholder 是调用方文案。) }`

### `type NameFieldOptions { Given, Family string (说明：Given and Family are Placeholder copy。) }`

### `type NumberFieldOptions { Min, Max, Step float64 (Min, Max and Step 限制 键盘 变化。) }`

### `type NumberInputOptions { Min, Max, Step float64 (Min, Max and Step 限制 what is typed and what an 箭头 移动 by。); NoStepper bool (说明：NoStepper drops the arrows, for a cell with no room for them。); Placeholder string (Placeholder 是what an empty field shows；caller copy。); Suffix string (Suffix 是unit painted inside the box, after the number。) }`

### `type OTPInputOptions { Label string (Label 是 hidden input 的文案。) }`

### `type PasswordFieldOptions { Placeholder string (Placeholder 是caller copy。) }`

### `type PhoneFieldOptions { CountryCode, Placeholder string (CountryCode and Placeholder 是调用方文案。) }`

### `type PinInputOptions { Label string (Label 是 hidden input 的文案。) }`

### `type PortFieldOptions { Label, Error string (Label and Error 是调用方文案。) }`

### `type QuantityInputOptions { Min, Max int (Min and Max 限制 the 数量。) }`

### `type RegexFieldOptions { Label, Error, Matches string (Label, Error and Matches 是调用方文案。) }`

### `type SearchFieldOptions { Placeholder string (Placeholder 是caller copy。) }`

### `type SearchHistoryOptions { Placeholder, Empty string (Placeholder and Empty 是调用方文案。) }`

### `type SignaturePadOptions { Width, Height float32 (宽度 and 高度 size the pad; Clear 文案 its action。); Clear string }`

### `type SlugFieldOptions { Label string (Label 是caller copy。) }`

### `type TemplateFieldOptions { Placeholder, Insert string (Placeholder and Insert 是调用方文案。) }`

### `type TextAreaOptions { MinLines, MaxLines int (MinLines and MaxLines 限制 高度; zero is 3-8。); Placeholder string; Buffer *ui.TextBuffer (Buffer 编辑lines in place of value。); ReadOnly bool (ReadOnly 保持 the 行 selectable and copyable but out of reach, the same。) }`

### `type TextFieldOptions { Placeholder, Help string (Placeholder and Help 是调用方文案。); Error func() string (Error 是the validation message, empty while the value is good. A 1.0 view。); LeadingIcon string (LeadingIcon 是kebab icon name inside the field。); Buffer *ui.TextBuffer (Buffer 编辑indexed text in place of value。); ReadOnly bool (ReadOnly 保持the text selectable and copyable but out of reach。) }`

### `type TextInputOptions { Placeholder string (Placeholder 是what an empty field shows；caller copy。); LeadingIcon string (LeadingIcon 是kebab icon name painted inside the field. It is。); ReadOnly bool (ReadOnly 保持the text selectable and copyable but out of reach。); Password bool (Password 掩码the text, as a credential field does。) }`

### `type TokenFieldOptions { Placeholder string (Placeholder 是caller copy。) }`

### `type URLFieldOptions { Scheme, Placeholder, Error string (Scheme, Placeholder and Error 是调用方文案。) }`

### `type UnderlineFieldOptions { Placeholder string (Placeholder 是caller copy。) }`

### `type UnitFieldOptions { Min, Max, Step float64 (Min, Max and Step 限制 the 数字。) }`

### `type VerifyFieldOptions { Placeholder, Send, Resend string (Placeholder, Send and Resend are copy; 倒计时 默认 to 3s。); Countdown time.Duration }`

