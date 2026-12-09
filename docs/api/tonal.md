# tonal

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 函数

### `At(seed s.Color; chroma float64; tone float64) s.Color`

At returns the seed-hue color at a tone.

### `ByName(name string) Preset, bool`

ByName finds a preset by its id.

### `Dark(seed s.Color) *ui.Theme`

Dark returns a dark theme seeded from a color.

### `DarkNamed(name string) *ui.Theme, bool`

DarkNamed builds a dark theme from a named seed.

### `Light(seed s.Color) *ui.Theme`

Light returns a light theme seeded from a color.

### `LightNamed(name string) *ui.Theme, bool`

LightNamed builds a light theme from a named seed.

### `Palette(seed s.Color; chroma float64) []s.Color`

Palette returns the ramp for a seed hue.

### `Presets() []Preset`

Presets returns the built-in seeds in display order.

### `Scheme(base *ui.Theme; seed s.Color) *ui.Theme`

Scheme returns a theme seeded from a color.

## 类型

### `type Preset { Name string; Seed s.Color }`

## 常量

### `Tones `

