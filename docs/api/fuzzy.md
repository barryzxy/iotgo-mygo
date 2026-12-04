# fuzzy

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 函数

### `NewRecency() *Recency`

NewRecency makes an empty tracker.

### `Score(query string; text string) float64, []int, bool`

Score matches query as a subsequence of text.

### `Search(items []Item; query string) []Hit`

Search ranks items by query; empty keeps order.

## 类型

### `type Hit { Index int; Score float64; Bound []int }`

### `type Item { Text string; Group string; Bonus float64 }`

### `type Recency { tick int; last map[string]int }`

