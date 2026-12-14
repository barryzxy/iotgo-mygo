# icon

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Gallery() ui.Element`

Gallery 画一组内置 Lucide 图标，每个带图标名做无障碍名与 tooltip。

### `View(svg *ui.SVG) ui.Element`

View 绘制调用方已有的 SVG，例如品牌标记。

## 函数

### `Filled(name string) *ui.SVG`

Filled 按 name 返回填充版 Lucide 图标。

### `Must(name string) *ui.SVG`

Must 按 name 返回图标；缺失时 panic。

### `Names() []string`

Names 按顺序列出全部图标名。

