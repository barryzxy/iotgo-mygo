# tonal

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 函数

### `At(seed ui.Color; chroma float64; tone float64) ui.Color`

At returns the seed-hue color at a tone.

### `ByName(name string) Preset, bool`

ByName finds a preset by its id.

### `Dark(seed ui.Color) *ui.Theme`

Dark returns a dark theme seeded from a color.

### `DarkNamed(name string) *ui.Theme, bool`

DarkNamed builds a dark theme from a named seed.

### `Light(seed ui.Color) *ui.Theme`

Light returns a light theme seeded from a color.

### `LightNamed(name string) *ui.Theme, bool`

LightNamed builds a light theme from a named seed.

### `Palette(seed ui.Color; chroma float64) []ui.Color`

Palette returns the ramp for a seed hue.

### `Presets() []Preset`

Presets returns the built-in seeds in display order.

### `Scheme(base *ui.Theme; seed ui.Color) *ui.Theme`

Scheme returns a theme seeded from a color.

## 类型

### `type Preset { Name string; Seed ui.Color }`

## 常量

### `Tones `

