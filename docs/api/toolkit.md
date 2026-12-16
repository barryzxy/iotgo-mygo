# toolkit

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 函数

### `Builtin(o Options) []tmaitools.Group`

Builtin 返回目录里自带的那四十二件，可直接喂给 tmaitools.Page。目录拼在这一层，

## 类型

### `type Options { T func(text string) string; LongDate func(t time.Time) string; Since func(now at time.Time) string }`

