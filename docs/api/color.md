# color

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AlphaSlider(label string; value *style.Color) ui.Element`

AlphaSlider sets a color's opacity over a checkered track.

### `BeforeAfter(before s.Color; after s.Color; o BeforeAfterOptions) ui.Element`

BeforeAfter sets two swatches apart with an arrow.

### `ColorBlind(colors []s.Color; o ColorBlindOptions) ui.Element`

ColorBlind shows colors as color-blind eyes see them.

### `ColorName(value s.Color; names []NamedColor) ui.Element`

ColorName shows the nearest of names for value; it cross-fades.

### `ColorPicker(label string; value *s.Color) ui.Element`

ColorPicker is a color field opening MyGo's picker.

### `ColorWell(label string; value *s.Color) ui.Element`

ColorWell is a swatch button that opens MyGo's picker.

### `Contrast(fg style.Color; bg style.Color; o ContrastOptions) ui.Element`

Contrast shows fg on bg, its ratio and marks.

### `Eyedropper(label string; colors []s.Color; value *s.Color) ui.Element`

Eyedropper picks a color from a strip under the pointer.

### `GradientEditor(label string; stops *[]ui.GradientStop; o GradientEditorOptions) ui.Element`

GradientEditor drags stops along a bar; a click adds one.

### `HSLFields(label string; value *style.Color; o HSLFieldsOptions) ui.Element`

HSLFields edits hue, saturation and lightness; the swatch follows.

### `Harmony(label string; base s.Color; value *s.Color; o HarmonyOptions) ui.Element`

Harmony offers base's complement, triad and analogous colors.

### `HexField(label string; value *s.Color; o HexFieldOptions) ui.Element`

HexField edits a color as hex beside its swatch.

### `HueRing(label string; hue *float64) ui.Element`

HueRing sets a hue by dragging round a ring.

### `OklchFields(label string; value *s.Color; o OklchFieldsOptions) ui.Element`

OklchFields edits lightness, chroma and hue, noting sRGB's edge.

### `Palette(base s.Color; o PaletteOptions) ui.Element`

Palette shows shades of base's hue; the series grows in as it appears.

### `RGBFields(label string; value *s.Color; o RGBFieldsOptions) ui.Element`

RGBFields edits red, green and blue; the swatch follows.

### `RecentColors(label string; colors []s.Color; value *s.Color; o RecentColorsOptions) ui.Element`

RecentColors shows colors newest first; the strip slides in as it appears.

### `ShadePad(label string; value *style.Color) ui.Element`

ShadePad sets saturation across and value up.

### `SwatchGrid(label string; colors []s.Color; value *s.Color; o SwatchGridOptions) ui.Element`

SwatchGrid picks one of its colors; the chosen one rings.

### `ThemePreview(label string; th *ui.Theme) ui.Element`

ThemePreview draws a small window in th; colors animate.

## 类型

### `type BeforeAfterOptions { Before, After string (Before and After caption the two swatches.) }`

### `type ColorBlindOptions { Names [4]string (Names title the normal, protan, deutan and tritan rows.) }`

### `type ContrastOptions { Sample, AA, AAA string (Sample is shown text; AA and AAA name marks.); Pass, Fail string (Pass and Fail tell assistive technology each result.) }`

### `type GradientEditorOptions { Stop string (Stop names each handle; it formats the stop's percent.) }`

### `type HSLFieldsOptions { Names [3]string (Names label the hue, saturation and lightness inputs.) }`

### `type HarmonyOptions { Names [3]string (Names title the complement, triad and analogous rows.) }`

### `type HexFieldOptions { Invalid string (Invalid shows under text that is no hex color.) }`

### `type NamedColor { Name string; Color s.Color }`

### `type OklchFieldsOptions { Names [3]string (Names label the lightness, chroma and hue inputs.); Gamut string (Gamut notes a color sRGB screens cannot show.) }`

### `type PaletteOptions { Steps int (Steps counts shades from light to dark; 9 when zero.) }`

### `type RGBFieldsOptions { Names [3]string (Names label the red, green and blue inputs.) }`

### `type RecentColorsOptions { Max int (Max caps the swatches shown; 8 when zero.); Empty string (Empty shows before any color is chosen.) }`

### `type SwatchGridOptions { Columns int (Columns per row; 8 when zero.); Names []string (Names name the swatches; their hex when empty.) }`

