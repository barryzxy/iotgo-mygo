# diagram

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Mermaid(source string; o MermaidOptions) ui.Element`

Mermaid 用主题色画一段 Mermaid 源码，缩放到刚好装得下。

## 类型

### `type MermaidOptions { Label string (Label names the diagram; empty takes the source's title.); Failed string (Failed heads the error box; empty is English.) }`

