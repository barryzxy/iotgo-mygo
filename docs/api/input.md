# input

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AddressField(value *Address; o AddressFieldOptions) ui.Element`

AddressField 编辑街道、城市、地区与邮编四行。

### `AdornedField(label string; value *string; prefix func(); suffix func(); o AdornedFieldOptions) ui.Element`

AdornedField 有前缀与后缀两个槽位，并随焦点着色。

### `Autocomplete(label string; value *string; suggestions []string) ui.Element`

Autocomplete 是带着可过滤建议列表的文本输入框。

### `AutosizeInput(value *string; o AutosizeInputOptions) ui.Element`

AutosizeInput 让宽度跟着文字走，并用补间过渡过去。

### `CVCField(value *string; o CVCFieldOptions) ui.Element`

CVCField 是三到四位掩码数字。

### `CardNumberField(value *string; o CardNumberFieldOptions) ui.Element`

CardNumberField 把卡号按四位一组分开，并按前缀换品牌图标。

### `ClearableField(label string; value *string; o ClearableFieldOptions) ui.Element`

ClearableField 在有文字可清时显出清空按钮。

### `ColorField(label string; color *s.Color; o ColorFieldOptions) ui.Element`

ColorField 把一颗取色色块、一格可写的色号与一行常用色拼成颜色字段，值住宿主的 *color。

```go
field := input.ColorField("Tint", &a.tint, input.ColorFieldOptions{Swatches: brand})
field.OnChange(a.repaint)
```

### `Combobox(label string; selected *string; options []string) ui.Element`

Combobox 是带样式的组合框，弹出层缩放进场。

### `CommandInput(label string; value *string; commands []string) ui.Element`

CommandInput 敲斜杠唤出命令列表，并把选中的一项插进去。

### `ConfirmPassword(password *string; confirm *string; o ConfirmPasswordOptions) ui.Element`

ConfirmPassword 比较两个掩码输入框，并画出一致标记。

### `CountedField(label string; value *string; o CountedFieldOptions) ui.Element`

CountedField 统计字数，并在逼近上限时提醒。

### `CurrencyField(label string; value *float64; o CurrencyFieldOptions) ui.Element`

CurrencyField 在金额前加货币符号，并在失焦时取到分。

### `DebouncedSearch(label string; query *string; reported *string; o DebouncedSearchOptions) ui.Element`

DebouncedSearch 在一阵停顿之后才上报查询。

### `EditableText(value *string; o EditableTextOptions) ui.Element`

EditableText 把文字就地变成输入框，回车保存。

### `EditableTitle(value *string; o EditableTitleOptions) ui.Element`

EditableTitle 是标题字号的行内编辑。

### `EmailField(label string; value *string; o EmailFieldOptions) ui.Element`

EmailField 在焦点离开时校验邮箱地址。

### `ExpiryField(value *string; o ExpiryFieldOptions) ui.Element`

ExpiryField 按 MM/YY 格式化，并校验月份。

### `FileNameField(label string; name *string; extension string; o FileNameFieldOptions) ui.Element`

FileNameField 编辑文件名，后缀保持不变。

### `FilledField(label string; value *string; o FilledFieldOptions) ui.Element`

FilledField 是底色会补间变化的填充式输入框。

### `FilterSearch(query *string; filters []string; selected *[]string; o FilterSearchOptions) ui.Element`

FilterSearch 有一格搜索字段与若干可切换的筛选 chip。

### `FindBar(open *ui.Signal[bool]; query *ui.Signal[string]; matches func() int; current *ui.Signal[int]; o FindBarOptions) ui.Element`

FindBar 是 ui.FindBar 的带样式同族：open 为真时它画出一个查询字段、

```go
found := ui.NewMemo(func() []int { return find(doc.Get(), query.Get()) })
input.FindBar(finding, query, func() int { return len(found.Get()) }, match)
```

### `FloatingLabel(label string; value *string; o FloatingLabelOptions) ui.Element`

FloatingLabel 在拿到焦点或有值时把标题浮上去。

### `IBANField(value *string; o IBANFieldOptions) ui.Element`

IBANField 把号码四位一组分开，并校验 mod-97 校验位。

### `IPField(value *string; o IPFieldOptions) ui.Element`

IPField 编辑四个八位组，并校验各自的区间。

### `InputGroup(labels []string; values []*string; actionLabel string) ui.Element`

InputGroup 把几个输入框与一个动作按钮拼成共享边框的一行。

### `IntegerField(label string; value *int; o IntegerFieldOptions) ui.Element`

IntegerField 输入整数，并按步长微调。

### `JSONField(value *string; o JSONFieldOptions) ui.Element`

JSONField 编辑 JSON，并把校验错误淡入显示。

### `KeyValueField(rows *[]KeyValueRow; o KeyValueFieldOptions) ui.Element`

KeyValueField 编辑键值对行，可增可删。

### `ListField(label string; items *[]string; o ListFieldOptions) ui.Element`

ListField 编辑字符串行，可增可删。

### `MarkdownEditor(source *string; o MarkdownEditorOptions) ui.Element`

MarkdownEditor 编辑 Markdown，旁边是交叉淡入淡出的预览。

### `MaskedField(label string; value *string; mask string; o MaskedFieldOptions) ui.Element`

MaskedField 把数字填进形如 ###-##-#### 的掩码。

### `MentionInput(label string; value *string; people []string) ui.Element`

MentionInput 敲 @ 唤出人名建议，并把选中的一项作为提及插进去。

### `MultiCombo(label string; chosen *[]string; options []string) ui.Element`

MultiCombo 把选中的每一项做成可移除的药丸。

### `NameField(given *string; family *string; o NameFieldOptions) ui.Element`

NameField 在一行里编辑名与姓。

### `NoteInput(value *string; placeholder string) ui.Element`

NoteInput 是无边框的文本区，占位文案会淡入淡出。

### `NumberField(label string; value *float64; o NumberFieldOptions) ui.Element`

NumberField 有箭头、按键与滚动着的数字。

### `NumberInput(label string; value *ui.Signal[float64]; o NumberInputOptions) ui.Element`

NumberInput 输入数字，并按箭头或按键步进。

```go
box := input.NumberInput("Slave ID", app.Slave, input.NumberInputOptions{
	Min: 1, Max: 247, Step: 1,
})
box.Style(style.Width(110))
box.OnChange(func() {
	s.dirty = true
})
```

### `OTPInput(value *string; length int; o OTPInputOptions) ui.Element`

OTPInput 是 n 个数字格，带粘贴与填满的提示。

### `PasswordField(label string; value *string; o PasswordFieldOptions) ui.Element`

PasswordField 掩码输入、可显出明文并显示强度。

### `PercentField(label string; value *float64) ui.Element`

PercentField 带百分号后缀，取值钳在 0 到 100 之间。

### `PhoneField(label string; value *string; o PhoneFieldOptions) ui.Element`

PhoneField 边敲边把数字分组。

### `PinInput(value *string; length int; o PinInputOptions) ui.Element`

PinInput 是掩码数字格，圆点会弹出来。

### `PortField(label string; value *int; o PortFieldOptions) ui.Element`

PortField 编辑 1 到 65535 的端口号。

### `QuantityInput(label string; value *int; o QuantityInputOptions) ui.Element`

QuantityInput 是减号、一个滚动的值与加号。

### `RegexField(pattern *string; sample string; o RegexFieldOptions) ui.Element`

RegexField 针对模式与样本显出命中数。

### `RichEditor(doc *richtext.Document) ui.Element`

RichEditor 是带样式工具条的富文本编辑器。

### `SearchField(value *string; o SearchFieldOptions) ui.Element`

SearchField 带搜索图标、清空按钮，Escape 即清空。

### `SearchHistory(query *ui.Signal[string]; history *[]string; o SearchHistoryOptions) ui.Element`

SearchHistory 在输入框下方保留最近的搜索。

```go
query, history := ui.NewSignal(""), []string{}
input.SearchHistory(query, &history, input.SearchHistoryOptions{})
```

### `ShortcutInput(label string; keys *string; o ShortcutInputOptions) ui.Element`

ShortcutInput 把一串按键录成 "mod+shift+k" 这样的键串，写回宿主的 *keys。

### `SignaturePad(o SignaturePadOptions) ui.Element`

SignaturePad 画出指针的笔画，并且可以清空它们。

### `SlugField(title func() string; slug *string; locked *bool; o SlugFieldOptions) ui.Element`

SlugField 从标题派生 slug，直到上锁为止。

```go
title := ui.NewSignal("My First Post")
input.SlugField(title.Get, &slug, &locked, input.SlugFieldOptions{})
```

### `TemplateField(label string; value *string; variables []string; o TemplateFieldOptions) ui.Element`

TemplateField 从菜单里插入变量词元。

### `TextArea(value *string; o TextAreaOptions) *ui.TextAreaElement`

TextArea 随行数长高，并对高度做补间。

### `TextField(label string; value *string; o TextFieldOptions) ui.Element`

TextField 是带标题的输入框，出错时抖一下。

### `TextInput(value *string; o TextInputOptions) *ui.TextInputElement`

TextInput 是带边框的输入框，外面不包任何东西。它交回的是接住敲字

```go
field := input.TextInput(&a.host, input.TextInputOptions{LeadingIcon: "globe"})
field.Label("Host")
field.OnSubmit(a.connect)
```

### `TokenField(tags *[]string; draft *string; o TokenFieldOptions) ui.Element`

TokenField 用回车或逗号把草稿变成药丸加进去。

### `URLField(label string; value *string; o URLFieldOptions) ui.Element`

URLField 留住协议前缀，并在失焦时校验主机名。

### `UnderlineField(label string; value *string; o UnderlineFieldOptions) ui.Element`

UnderlineField 的下划线在拿到焦点时从中间向两头展开。

### `UnitField(label string; value *float64; unit *string; units []string; o UnitFieldOptions) ui.Element`

UnitField 把一个数字与一个单位下拉配成一对。

### `VerifyField(label string; code *string; o VerifyFieldOptions) ui.Element`

VerifyField 把填写格与一颗带倒计时的发送按钮配在一起。

## 类型

### `type Address { Street, City, Region, Postal string }`

### `type AddressFieldOptions { Street, City, Region, Postal string (Street、City、Region、Postal 是四行各自行首的文案。) }`

### `type AdornedFieldOptions { Placeholder string (Placeholder 是调用方给的文案。) }`

### `type AutosizeInputOptions { Placeholder string (Placeholder 是调用方给的文案；MinWidth、MaxWidth 框住字段的宽。); MinWidth, MaxWidth float32 }`

### `type CVCFieldOptions { Label, Error string (Label 与 Error 是调用方给的文案。) }`

### `type CardNumberFieldOptions { Label string (Label 是调用方给的文案。) }`

### `type ClearableFieldOptions { Placeholder, Clear string (Placeholder 与 Clear 各是字段占位与清空动作的文案。) }`

### `type ColorFieldOptions { Placeholder string (Placeholder 是色号框空着时显出来的字，由调用方给。); Hex string (Hex 是色号框的无障碍名；留空按 "Hex"，与原生取色面板里那一格同名。); NoLabel bool (NoLabel 不画字段上方那一行名字：label 仍是色块的无障碍名，只是不再占一行。); NoHex bool (NoHex 收掉色号框，只留那颗取色色块。存反一格是故意的：色号框默认开着，); Swatches []s.Color (Swatches 是一行常用色：点一下就取走它，色号本身就是这颗色的无障碍名。) }`

### `type ConfirmPasswordOptions { Password, Confirm, Error string (Password、Confirm 与 Error 是调用方给的文案。) }`

### `type CountedFieldOptions { Placeholder string (Placeholder 是调用方给的文案；Max 是字数上限。); Max int }`

### `type CurrencyFieldOptions { Currency string (Currency 是看得见的符号或代码。) }`

### `type DebouncedSearchOptions { Placeholder, Searching string (Placeholder 与 Searching 是调用方给的文案；Delay 留空按 300 ms。); Delay time.Duration }`

### `type EditableTextOptions { Placeholder string (Placeholder 在值为空时显示。) }`

### `type EditableTitleOptions { Placeholder string (Placeholder 在标题为空时显示。) }`

### `type EmailFieldOptions { Placeholder, Error string (Placeholder 与 Error 是调用方给的文案。) }`

### `type ExpiryFieldOptions { Label, Error string (Label 与 Error 是调用方给的文案。) }`

### `type FileNameFieldOptions { Placeholder string (Placeholder 是调用方给的文案。) }`

### `type FilledFieldOptions { Placeholder string (Placeholder 是调用方给的文案。) }`

### `type FilterSearchOptions { Placeholder string (Placeholder 是调用方给的文案。) }`

### `type FindBarOptions { Placeholder string (Placeholder 是查询框空着时的提示文字（调用方给的文案）。); Prev, Next, Done string (Prev、Next 与 Done 是给步进按钮和关闭按钮贴的标签。); Of string (Of 在计数器里把位置和总数连起来，比如 "3 of 12"。); NoMatches string (NoMatches 在查询非空却一无所获时显示（调用方给的文案）。) }`

### `type FloatingLabelOptions { Placeholder string (Placeholder 在值为空时使用。) }`

### `type IBANFieldOptions { Label, Error string (Label 与 Error 是调用方给的文案。) }`

### `type IPFieldOptions { Label, Placeholder, Error string (Label、Placeholder 与 Error 是调用方给的文案。) }`

### `type IntegerFieldOptions { Min, Max int (Min 与 Max 框住取值。); Step int (Step 是一颗箭头走多远；留空按 1。); NoLabel bool (NoLabel 不画框上方那一行字段名：label 仍然是件与两颗箭头的无障碍名，只是不再); Help, Error string (Help 与 Error 是调用方给的文案。); OutOfRange string (OutOfRange 是「框里的数不在 Min..Max 之内」那一行的说法，调用方文案；留空则由件按 Min 与 Max 拼一句，形状与 PortField 那句相同。); NoRangeWarn bool (NoRangeWarn 连越界那句默认话也不拼：格子只染框边，底下不多长一行。) }`

### `type JSONFieldOptions { Label, Placeholder, Error string (Label、Placeholder 与 Error 是调用方给的文案。) }`

### `type KeyValueFieldOptions { Add, Key, Value string (Add、Key 与 Value 是调用方给的文案。) }`

### `type KeyValueRow { Key, Value string }`

### `type ListFieldOptions { Add, Item string (Add 与 Item 是调用方给的文案。) }`

### `type MarkdownEditorOptions { Placeholder string (Placeholder 是调用方给的文案。) }`

### `type MaskedFieldOptions { Label, Placeholder string (Label 与 Placeholder 是调用方给的文案。) }`

### `type NameFieldOptions { Given, Family string (Given 与 Family 是占位文案。) }`

### `type NumberFieldOptions { Min, Max, Step float64 (Min、Max 与 Step 限制键盘带来的变化。) }`

### `type NumberInputOptions { Min, Max, Step float64 (Min、Max 与 Step 管住能敲什么、箭头一次挪多少。); NoStepper bool (NoStepper 去掉箭头，给那种摆不下它们的小格子用。); Placeholder string (Placeholder 是空字段显出来的文案，由调用方给。); Suffix string (Suffix 是画在框里、跟在数字后面的单位：等待的 ms、占比的百分号。) }`

### `type OTPInputOptions { Label string (Label 是那个隐藏输入的文案。) }`

### `type PasswordFieldOptions { Placeholder string (Placeholder 是调用方给的文案。) }`

### `type PhoneFieldOptions { CountryCode, Placeholder string (CountryCode 与 Placeholder 是调用方给的文案。) }`

### `type PinInputOptions { Label string (Label 是那个隐藏输入的文案。) }`

### `type PortFieldOptions { Label, Error string (Label 与 Error 是调用方给的文案。) }`

### `type QuantityInputOptions { Min, Max int (Min 与 Max 框住数量。) }`

### `type RegexFieldOptions { Label, Error, Matches string (Label、Error 与 Matches 是调用方给的文案。) }`

### `type SearchFieldOptions { Placeholder string (Placeholder 是调用方给的文案。) }`

### `type SearchHistoryOptions { Placeholder, Empty string (Placeholder 与 Empty 是调用方给的文案。) }`

### `type ShortcutInputOptions { Placeholder, Recording, Clear string (Placeholder、Recording、Clear 是三条文案：空闲时脸里的字、录入时脸里的字、); NeedMods string (NeedMods 是拒绝裸键时顶上那行提示。); AllowBare bool (AllowBare 放开不带修饰键的单键（f1、n）。默认关：按 hotkey.EditsField 的) }`

### `type SignaturePadOptions { Width, Height float32 (Width 与 Height 定下板面尺寸；Clear 是清空动作的文案。); Clear string }`

### `type SlugFieldOptions { Label string (Label 是调用方给的文案。) }`

### `type TemplateFieldOptions { Placeholder, Insert string (Placeholder 与 Insert 是调用方给的文案。) }`

### `type TextAreaOptions { MinLines, MaxLines int (MinLines 与 MaxLines 限制高度；留空是 3 到 8 行。); Placeholder string; Buffer *ui.TextBuffer (Buffer 代替 value 就地编辑那些行。); ReadOnly bool (ReadOnly 让行仍然可选中、可复制，但改不动，) }`

### `type TextFieldOptions { Placeholder, Help string (Placeholder 与 Help 是调用方给的文案。); Error func() string (Error 是那句校验消息，值没问题时为空。1.0 的视图只跑一趟，); LeadingIcon string (LeadingIcon 是字段内部的 kebab 图标名。); Buffer *ui.TextBuffer (Buffer 代替 value 就地编辑带下标的文本。); ReadOnly bool (ReadOnly 让文本仍然可选中、可复制，但改不动。) }`

### `type TextInputOptions { Placeholder string (Placeholder 是空字段显出来的文案，由调用方给。); LeadingIcon string (LeadingIcon 是画在字段内部的 kebab 图标名。它只是装饰，); ReadOnly bool (ReadOnly 让文本仍然可选中、可复制，但改不动。); Password bool (Password 按凭证字段的样子掩码文本。) }`

### `type TokenFieldOptions { Placeholder string (Placeholder 是调用方给的文案。) }`

### `type URLFieldOptions { Scheme, Placeholder, Error string (Scheme、Placeholder 与 Error 是调用方给的文案。) }`

### `type UnderlineFieldOptions { Placeholder string (Placeholder 是调用方给的文案。) }`

### `type UnitFieldOptions { Min, Max, Step float64 (Min、Max 与 Step 限制这个数字。) }`

### `type VerifyFieldOptions { Placeholder, Send, Resend string (Placeholder、Send 与 Resend 是调用方给的文案；倒计时留空按 3 秒。); Countdown time.Duration }`

