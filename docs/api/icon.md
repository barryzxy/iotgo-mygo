# icon

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Gallery() ui.Element`

### `View(svg *ui.SVG) ui.Element`

View draws an SVG the caller already holds, e.g. a brand mark.

## 函数

### `Filled(name string) *ui.SVG`

Filled returns a filled Lucide icon by name.

### `Must(name string) *ui.SVG`

Must returns the icon named name; it panics when missing.

### `Names() []string`

Names lists every icon name in order.

