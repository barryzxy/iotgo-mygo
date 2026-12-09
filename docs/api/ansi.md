# ansi

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 函数

### `Default() Palette`

Default returns the standard xterm 256-color palette.

### `Parse(s string; pal Palette) []Run`

Parse turns one stream of ANSI text into styled runs.

## 类型

### `type Palette { [256]style.Color }`

### `type Run { Text string; Style Style }`

### `type Style { FG, BG style.Color (Zero alpha in FG or BG means the terminal default.); Bold bool; Faint bool; Italic bool; Under bool; Reverse bool; Strike bool }`

