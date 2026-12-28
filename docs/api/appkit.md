# appkit

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `ActionButton(b *hotkey.Bindings; id string; o ActionButtonOptions) ui.Element`

ActionButton 画一个表驱动的动作按钮：标签、键串、禁用态、点击要做的事，

```go
btn := appkit.ActionButton(a.bindings, "comm.toggle", appkit.ActionButtonOptions{
	Variant: button.ButtonSolid, Icon: "plug",
})
btn.Style(s.Grow(1))
```

### `Choose[T comparable](key string; label string; selected *T; values []T; text func( T) string; onChange func( T); o ChooseOptions) ui.Element`

Choose 是宿主 choose 的对应面：label 做无障碍名，key 做身份。

### `ChooseFixed[T comparable](key string; label string; width float32; selected *T; values []T; text func( T) string; onChange func( T); o ChooseOptions) ui.Element`

ChooseFixed 把框钉在给定宽度上。

### `ChooseSearch[T comparable](key string; label string; selected *T; values []T; text func( T) string; onChange func( T); o ChooseOptions) ui.Element`

ChooseSearch 面向长列表，弹层顶部带过滤框。

### `ChooseSearchFixed[T comparable](key string; label string; width float32; selected *T; values []T; text func( T) string; onChange func( T); o ChooseOptions) ui.Element`

ChooseSearchFixed 是带过滤框又钉住宽度的那一版，工具条上的端口列表用它。

### `Hotkey(keys string; p HotkeyOptions) ui.Element`

Hotkey 将以 "+" 连接的快捷键字符串（如 "mod+shift+k"）渲染成键帽行。

### `HotkeyInput(value *string; p HotkeyInputOptions) ui.Element`

HotkeyInput 录制键盘快捷键并写入 *value，格式与 Hotkey 一致（如 "mod+shift+k"）。

### `NavChildRow(key string; label string; note string; selected bool) ui.Element`

NavChildRow 是侧栏的二级行：父行去掉图标，note 收尾说明这一行是什么。

### `NavExternal(key string; label string; iconName string) ui.Element`

NavExternal 是一个跳出本应用的侧栏行，末尾的外链标记是它唯一的区别。

### `NavItem(key string; label string; iconName string; selected bool; groupID uint64) ui.Element`

NavItem 是侧栏的一个入口行，配色与 `navigation.SideNav` 的行一致。

### `QRCode(text string; p QRCodeOptions) ui.Element`

QRCode 把 text 渲染为二维码位图。text 为空时绘制占位框。

### `RailItem(key string; label string; iconName string; selected bool) ui.Element`

RailItem 是侧栏折成图标条时的单独一行。

### `RailItemTip(key string; label string; tip string; iconName string; selected bool) ui.Element`

RailItemTip 允许 tooltip 与 label 不同，例如把状态拼进悬停文字。

## 函数

### `Busy() bool`

Busy 报告本窗口是否还有库件登记的弹层开着（另一扇窗口的不算）。见 kit.Busy。

### `FormatHotkey(mods ui.Modifiers; key ui.Key; platform HotkeyPlatform) string, bool`

FormatHotkey 把 (ui.Modifiers, ui.Key) 格式化为 Hotkey 接受的标准字符串（如 "mod+shift+k"）。

### `Hold[K comparable](get func() K) func() K`

Hold 包住 DynamicOn 的 key，本窗口的弹层开着时挡住整页重装（别的窗口有弹层不关这里的事）。

### `HoldDanger(key string; label string; armedLabel string; armedAt *time.Time; disabled bool; busy bool; tip string; onConfirm func()) `

HoldDanger 是需要两段式确认的高危按钮，确认那一次调 onConfirm。

### `HotkeyBinding(keys string; platform HotkeyPlatform) ui.Modifiers, ui.Key, bool`

HotkeyBinding 把 "mod+shift+k" 解析为 (ui.Modifiers, ui.Key, bool)。

### `NavMarkBox(el ui.Element; marked bool) `

NavMarkBox 是卡片版的选中态：卡片本身已有底色，只戴得上一圈描边。

### `NavMarkRow(el ui.Element; marked bool) `

NavMarkRow 给被路由选中的行加上侧栏同款底色。

### `PeekBusy() bool`

PeekBusy 是 Busy 的不订阅版：在窗口里问就答那扇窗口，问在窗口外退回「任一窗口忙」。

### `Tabs(selected *int; items []TabItem; o TabsOptions) TabsResult`

Tabs 画一页页签，事件直通宿主给的回调。

## 类型

### `type ActionButtonOptions { Variant button.ButtonVariant (Variant 选表面处理，零值与 button.Button 同口径（实心强调色）。); Icon string (Icon 是前置图标的 kebab 名。图标不顶替文字：无障碍名仍是动作的 Label。); Disabled bool (Disabled 是表之外的临时禁用，例如这一页还没就绪、上一次的活儿还没完。); Busy bool (Busy 转圈并吞掉点击，脸上的角标同时让位给 spinner。); Full bool (Full 让按钮铺满所在行。); Dense bool (Dense 用工具条的紧凑内衬。); Tip string (Tip 是补充说明，多用来交代为什么不能点。动作绑了键时，它排在) }`

### `type ChooseOptions { Open *ui.Signal[bool]; Words ChooseWords }`

### `type ChooseWords { Placeholder string; Empty string }`

### `type HotkeyInputOptions { Words *HotkeyInputWords (Words 注入界面文案；nil 时使用内置英文 fallback。); Placeholder string (Placeholder 是没有快捷键时的占位文字；Words 非 nil 时由 Words.Placeholder 覆盖。); ResetValue string (ResetValue 是"恢复默认"目标值；空字符串隐藏恢复按钮。); AllowClear bool (AllowClear 在值非空时显示清空按钮。); Conflicts []string (Conflicts 是已占用的快捷键列表，录制时命中这些值触发 OnConflict 而不写入 value。); OnConflict func(keys string) (OnConflict 在快捷键冲突时调用，传入被拒绝的键串。); Platform HotkeyPlatform (Platform 控制键名风格和 mod 映射。); Disabled bool (Disabled 禁用录制，不允许改变 value。) }`

### `type HotkeyInputWords { Placeholder string (Placeholder 是没有快捷键时显示的文字（如"按下按键录制快捷键"）。); Reset string (Reset 是恢复默认按钮的无障碍名称（如"恢复默认"）。); Clear string (Clear 是清空按钮的无障碍名称（如"清空快捷键"）。); ConflictTip string (ConflictTip 是快捷键冲突时的提示文字（如"与其他快捷键冲突"）。); InvalidTip string (InvalidTip 是无效输入时的提示文字（如"需要修饰键与普通键组合"）。) }`

### `type HotkeyOptions { hotkey.Options }`

### `type HotkeyPlatform { hotkey.Platform }`

### `type HotkeyVariant { hotkey.Variant }`

### `type QRCodeOptions { Size float32 (Size 是渲染边长（DIP）；0 使用默认 200。); Level string (Level 是纠错等级；留空默认 "M"。可选 "L" "M" "Q" "H"。); Margin int (Margin 是四周留白模块数（放大比例内的白边）；0 使用默认 2。); Dark, Light s.Color (Dark/Light 是前景/背景色；零值时分别回退到黑/白。); Alt string (Alt 是无障碍名；空时使用 "QR code"。) }`

### `type TabItem { navigation.TabItem }`

### `type TabWords { Close string; Add string; More string }`

### `type TabsOptions {  navigation.TabBarOptions; Words TabWords }`

### `type TabsResult { Root ui.Element; List ui.Element }`

## 常量

### `HotkeyApple `

### `HotkeyAuto `

### `HotkeyBorderless `

### `HotkeyFilled `

### `HotkeyOther `

### `HotkeyOutlined `

