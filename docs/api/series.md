# series

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 函数

### `Bollinger(vs []float64; period int; k float64) []float64`

Bollinger returns mid, upper and lower bands k widths apart.

### `EMA(vs []float64; period int) []float64`

EMA returns the exponential moving average over period points.

### `KDJ(high []float64; low []float64; cl []float64; n int; kp int; dp int) []float64`

KDJ returns K, D, J lines from candles.

### `MACD(vs []float64; fast int; slow int; signal int) []float64`

MACD returns the line, signal line and histogram.

### `RSI(vs []float64; period int) []float64`

RSI returns the relative strength index over period points.

### `SMA(vs []float64; period int) []float64`

SMA returns the simple moving average over period points.

