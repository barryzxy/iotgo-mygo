# color

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AlphaSlider(c *ui.Context, label string; value *ui.Color)`

AlphaSlider sets a color's opacity over a checkered track.

### `BeforeAfter(c *ui.Context, before ui.Color; after ui.Color; o BeforeAfterOptions)`

BeforeAfter sets two swatches apart with an arrow.

### `ColorBlind(c *ui.Context, colors []ui.Color; o ColorBlindOptions)`

ColorBlind shows colors as color-blind eyes see them.

### `ColorName(c *ui.Context, value ui.Color; names []NamedColor)`

ColorName shows the nearest of names for value; it cross-fades.

### `ColorPicker(c *ui.Context, label string; value *ui.Color)`

ColorPicker is a color field opening MyGo's picker.

### `ColorWell(c *ui.Context, label string; value *ui.Color)`

ColorWell is a swatch button that opens MyGo's picker.

### `Contrast(c *ui.Context, fg ui.Color; bg ui.Color; o ContrastOptions)`

Contrast shows fg on bg, its ratio and marks.

### `Eyedropper(c *ui.Context, label string; colors []ui.Color; value *ui.Color)`

Eyedropper picks a color from a strip under the pointer.

### `GradientEditor(c *ui.Context, label string; stops *[]ui.GradientStop; o GradientEditorOptions)`

GradientEditor drags stops along a bar; a click adds one.

### `HSLFields(c *ui.Context, label string; value *ui.Color; o HSLFieldsOptions)`

HSLFields edits hue, saturation and lightness; the swatch follows.

### `Harmony(c *ui.Context, label string; base ui.Color; value *ui.Color; o HarmonyOptions)`

Harmony offers base's complement, triad and analogous colors.

### `HexField(c *ui.Context, label string; value *ui.Color; o HexFieldOptions)`

HexField edits a color as hex beside its swatch.

### `HueRing(c *ui.Context, label string; hue *float64)`

HueRing sets a hue by dragging round a ring.

### `OklchFields(c *ui.Context, label string; value *ui.Color; o OklchFieldsOptions)`

OklchFields edits lightness, chroma and hue, noting sRGB's edge.

### `Palette(c *ui.Context, base ui.Color; o PaletteOptions)`

Palette shows shades of base's hue; they grow in.

### `RGBFields(c *ui.Context, label string; value *ui.Color; o RGBFieldsOptions)`

RGBFields edits red, green and blue; the swatch follows.

### `RecentColors(c *ui.Context, label string; colors []ui.Color; value *ui.Color; o RecentColorsOptions)`

RecentColors shows colors newest first; a new one slides in.

### `ShadePad(c *ui.Context, label string; value *ui.Color)`

ShadePad sets saturation across and value up.

### `SwatchGrid(c *ui.Context, label string; colors []ui.Color; value *ui.Color; o SwatchGridOptions)`

SwatchGrid picks one of its colors; the chosen one rings.

### `ThemePreview(c *ui.Context, label string; th *ui.Theme)`

ThemePreview draws a small window in th; colors animate.

## 类型

### `type BeforeAfterOptions { Before, After string (Before and After caption the two swatches.) }`

### `type ColorBlindOptions { Names [4]string (Names title the normal, protan, deutan and tritan rows.) }`

### `type ContrastOptions { Sample, AA, AAA string (Sample is shown text; AA and AAA name marks.); Pass, Fail string (Pass and Fail tell assistive technology each result.) }`

### `type GradientEditorOptions { Stop string (Stop names each handle; it formats the stop's percent.) }`

### `type HSLFieldsOptions { Names [3]string (Names label the hue, saturation and lightness inputs.) }`

### `type HarmonyOptions { Names [3]string (Names title the complement, triad and analogous rows.) }`

### `type HexFieldOptions { Invalid string (Invalid shows under text that is no hex color.) }`

### `type NamedColor { Name string; Color ui.Color }`

### `type OklchFieldsOptions { Names [3]string (Names label the lightness, chroma and hue inputs.); Gamut string (Gamut notes a color sRGB screens cannot show.) }`

### `type PaletteOptions { Steps int (Steps counts shades from light to dark; 9 when zero.) }`

### `type RGBFieldsOptions { Names [3]string (Names label the red, green and blue inputs.) }`

### `type RecentColorsOptions { Max int (Max caps the swatches shown; 8 when zero.); Empty string (Empty shows before any color is chosen.) }`

### `type SwatchGridOptions { Columns int (Columns per row; 8 when zero.); Names []string (Names name the swatches; their hex when empty.) }`

