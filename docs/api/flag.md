# flag

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Gallery(c *ui.Context, )`

Gallery 画一排内置国旗，每面带国家名做无障碍名与 tooltip。

## 函数

### `CodeByName(name string) string, bool`

CodeByName maps a country name to its ISO code.

### `Get(code string) *ui.SVG`

Get parses the flag for code, or nil when absent.

### `Has(code string) bool`

Has reports whether a flag is bundled for code.

### `Lookup(code string) Country, bool`

Lookup returns the metadata recorded for code.

### `Names() []string`

Names lists every bundled country code.

## 类型

### `type Country { Code, Name, Region string }`

