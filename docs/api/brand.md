# brand

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 函数

### `Get(id string) *ui.SVG`

Get parses the logo for id, or nil when absent.

### `Has(id string) bool`

Has reports whether a logo is bundled for id.

### `Lookup(id string) Brand, bool`

Lookup returns the metadata recorded for id.

### `Names() []string`

Names lists every bundled provider id.

## 类型

### `type Brand { ID, Name, Docs string }`

