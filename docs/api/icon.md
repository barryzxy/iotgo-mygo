# icon

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Gallery(c *ui.Context, )`

Gallery 画一组内置 Lucide 图标，每个带图标名做无障碍名与 tooltip。

### `View(c *ui.Context, svg *ui.SVG)`

View draws an SVG the caller already holds, e.g. a brand mark.

## 函数

### `Filled(name string) *ui.SVG`

Filled returns a filled Lucide icon by name.

### `Must(name string) *ui.SVG`

Must returns the icon named name; it panics when missing.

### `Names() []string`

Names lists every icon name in order.

