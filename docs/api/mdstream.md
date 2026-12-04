# mdstream

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 函数

### `New() *Stream`

New returns an empty streaming buffer.

### `Segment(text string) []Block`

Segment splits text at blank lines and keeps fences whole.

## 类型

### `type Block { Kind Kind; Text string; Lang string; Settled bool }`

### `type Kind { uint8 }`

### `type Stream { buf strings.Builder }`

## 常量

### `KindCode `

### `KindHeading `

### `KindList `

### `KindParagraph Kind`

### `KindQuote `

### `KindThematic `

