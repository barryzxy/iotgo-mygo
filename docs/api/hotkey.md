# hotkey

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Caps(keys string; p Options) ui.Element`

Caps 将以 "+" 连接的快捷键字符串渲染成键帽行，供组件与示例直接绘制。

## 函数

### `Badge(anchor ui.Element; keys string; p Options) `

Badge 把裸键帽浮到 anchor 的左上角，角对角，因此它整颗落在控件的脸里：

### `Binding(keys string; platform Platform) ui.Modifiers, ui.Key, bool`

Binding 把 "mod+shift+k" 解析为 (ui.Modifiers, ui.Key, bool)。

### `EditsField(key ui.Key) bool`

EditsField 报告一个裸键落在「正在打字」的焦点上时，会不会动到那个字段。

### `Float(anchor ui.Element; keys string; p Options) `

Float 把组合键键帽浮到 anchor 下方，仅在揭示态出现。走 ui.Overlay 而不参与

### `Format(mods ui.Modifiers; key ui.Key; platform Platform) string, bool`

Format 把按下时的 (ui.Modifiers, ui.Key) 格式化为标准字符串（如 "mod+shift+k"）。

### `IsBare(keys string) bool`

IsBare 报告键串是否为无修饰单键。裸键的派发要额外的文本焦点守卫，见 Bindings。

### `Kind(keys string) Shape`

Kind 判定键串的键形。Auto 平台足够：mod 展开成 Ctrl 还是 ⌘ 不改变键形。

### `Mods(m ui.Modifiers; platform Platform) string`

Mods 把按住中的修饰符写成键串（"mod+shift"），一个主键都没有时返回空串。

### `NewBindings(actions ...Action) *Bindings`

NewBindings 按给定顺序建表。同 ID 重复出现时后写的覆盖前写的。

### `Plain(keys string; platform Platform) string`

Plain 把键串渲染成一行纯文本（Other 上 "Ctrl+Shift+K"，Apple 上 "⇧⌘K"），

### `RevealMods() ui.Modifiers`

RevealMods 返回当前的揭示键。

### `Revealed() bool`

Revealed 报告此刻是否处于揭示态：揭示键被按住，且焦点不在吃文本的控件上

### `SetRevealMods(m ui.Modifiers) `

SetRevealMods 换掉揭示键（如让给 Cmd，或设 0 关掉悬浮揭示）。

### `Tip(label string; keys string; platform Platform) string`

Tip 把动作名与键串拼成一行 tooltip（「保存 (Ctrl+S)」）。没录键时只给动作名：

## 类型

### `type Action { ID string (ID 是稳定标识（"save"、"comm"），键位覆盖表以它为键，勿用文案当键。); Group string (Group 是清单与设置页里的分组标题（"会话"、"屏幕"）。空则单组。); Label string (Label 是动作名，进 tooltip、无障碍名与快捷键清单。); Hint string (Hint 是一句话说明，可空；清单里跟在动作名之后。); Default string (Default 是出厂键串（"mod+s"、"f1"），空表示默认不绑键。); Enabled func() bool (Enabled 报告此刻该不该做这个动作：派发端拿它决定听不听键，ActionButton); Run func() (Run 是动作本体。它改宿主状态即可，重绘由按键所在的那一帧带走。); Repeat bool (Repeat 允许按键自动重复连续触发（步进、滚动类）。零值 false：) }`

### `type Bindings { order []Action; index map[string]int; overrides map[string]string; rev *ui.Signal[int] (rev 是键位表的版本号，只为让注册它的组件在键位变更后重跑。1.0 的组件只在读到) }`

### `type Options { Variant Variant (Variant 选择键帽样式。); Compact bool (Compact 将所有按键合并进一个键帽。); Platform Platform (Platform 决定键名风格；Auto 读取当前 OS。); Color style.Color (Color 是键帽文字色，零值沿用主题的次要色。画在实心按钮脸上时); FontSize float32 (FontSize 是键帽字号，零值用 12。角标要贴在控件的角上、不跟标签抢地方，); Tight bool (Tight 去掉键帽自己的内衬与最小宽度，让文字贴住键帽的左上角。) }`

### `type Platform { int }`

### `type Shape { uint8 }`

### `type Variant { int }`

## 常量

### `Apple `

Apple 强制 Apple 风格（⌘ ⌥ ⇧ ⌃）。

### `Auto Platform`

Auto 按运行设备自动判断（Apple 平台用 ⌘ 等符号）。

### `Borderless `

Borderless 以纯文字展示，无边框无背景。

### `Filled Variant`

Filled 用半透明背景填充键帽。

### `Other `

Other 强制非 Apple 风格（Ctrl Alt Shift）。

### `Outlined `

Outlined 绘制键帽边框。

### `ShapeBare `

ShapeBare 是无修饰的单键（f1、1、n）。一个键帽约二十 DIP，放得进按钮脸。

### `ShapeChord `

ShapeChord 是带修饰的组合键（mod+s、mod+shift+k）。三五个键帽近一百 DIP，

### `ShapeNone Shape`

ShapeNone 是空串或解析不出键：不显示，也不占用按键。

