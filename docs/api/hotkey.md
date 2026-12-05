# hotkey

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Caps(c *ui.Context, keys string; p Options)`

Caps 将以 "+" 连接的快捷键字符串渲染成键帽行，供组件与示例直接绘制。

## 函数

### `Binding(keys string; platform Platform) ui.Modifiers, ui.Key, bool`

Binding 把 "mod+shift+k" 解析为 (ui.Modifiers, ui.Key, bool)。

### `Format(mods ui.Modifiers; key ui.Key; platform Platform) string, bool`

Format 把按下时的 (ui.Modifiers, ui.Key) 格式化为标准字符串（如 "mod+shift+k"）。

## 类型

### `type Options { Variant Variant (Variant 选择键帽样式。); Compact bool (Compact 将所有按键合并进一个键帽。); Platform Platform (Platform 决定键名风格；Auto 读取当前 OS。) }`

### `type Platform { int }`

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

