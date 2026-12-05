# fx

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Aurora(c *ui.Context, content func())`

Aurora moves soft bands of theme colors behind content.

### `Beam(c *ui.Context, from ui.Point; to ui.Point; content func())`

Beam runs light between two box-fraction anchors behind content.

### `Blob(c *ui.Context, content func())`

Blob morphs a soft shape behind content.

### `BorderBeam(c *ui.Context, content func())`

BorderBeam runs a light segment around content's border.

### `Bubbles(c *ui.Context, content func())`

Bubbles rises circles behind content, fading near the top.

### `Caret(c *ui.Context, )`

Caret is a blinking text caret one line tall.

### `ClickBurst(c *ui.Context, content func())`

ClickBurst bursts particles from each click over content.

### `Confetti(c *ui.Context, run uint64; content func())`

Confetti bursts falling, spinning pieces over content when run changes.

### `ConicBorder(c *ui.Context, content func())`

ConicBorder rings content with a turning conic gradient.

### `ConicSpin(c *ui.Context, content func())`

ConicSpin turns a soft conic gradient behind content.

### `DotBackdrop(c *ui.Context, content func())`

DotBackdrop draws a dot grid drifting behind content.

### `DotGlobe(c *ui.Context, content func())`

DotGlobe turns a sphere of dots behind content.

### `Fireworks(c *ui.Context, run uint64; content func())`

Fireworks rises shells that open into sparks when run changes.

### `Flicker(c *ui.Context, text string)`

Flicker shows text dimming in bursts like a failing sign.

### `FlowingText(c *ui.Context, text string)`

FlowingText fills text with gradient stops that keep moving.

### `Frosted(c *ui.Context, content func())`

Frosted is a panel that blurs what lies behind it.

### `GlowEffect(c *ui.Context, o GlowEffectOptions; content func())`

GlowEffect 给内容包一圈多色流动的柔和光晕。

### `GradientBackdrop(c *ui.Context, content func())`

GradientBackdrop fills behind content from accent to surface, turning slowly.

### `GradientText(c *ui.Context, text string)`

GradientText fills text from accent to success; it rises in.

### `Grain(c *ui.Context, content func())`

Grain flickers faint dither dots over content.

### `GridBackdrop(c *ui.Context, content func())`

GridBackdrop draws faint grid lines drifting behind content.

### `Halftone(c *ui.Context, content func())`

Halftone sizes grid dots by a turning gradient behind content.

### `LightRays(c *ui.Context, content func())`

LightRays fans swaying rays from the top left behind content.

### `MagicCard(c *ui.Context, content func())`

MagicCard is a card whose glow follows the pointer.

### `MatrixRain(c *ui.Context, content func())`

MatrixRain drops columns of changing glyphs behind content.

### `Mesh(c *ui.Context, content func())`

Mesh shifts a four-corner color mesh behind content.

### `Meteors(c *ui.Context, content func())`

Meteors crosses streaks diagonally behind content.

### `OrbitRings(c *ui.Context, content func())`

OrbitRings turns dots on concentric rings behind content.

### `Particles(c *ui.Context, content func())`

Particles drifts dots behind content, wrapping at the edges.

### `Pattern(c *ui.Context, o PatternOptions; content func())`

Pattern drifts stripes or checks in theme tints behind content.

### `Plasma(c *ui.Context, content func())`

Plasma colors cells by moving sine fields behind content.

### `Rainfall(c *ui.Context, content func())`

Rainfall drops slanted streaks behind content.

### `RetroGrid(c *ui.Context, content func())`

RetroGrid scrolls a perspective grid toward the viewer behind content.

### `RippleBackdrop(c *ui.Context, content func())`

RippleBackdrop expands rings from the center behind content.

### `Scanlines(c *ui.Context, content func())`

Scanlines rolls faint lines and a band down over content.

### `ShimmerSurface(c *ui.Context, content func())`

ShimmerSurface passes a slow sheen over a surface behind content.

### `ShineBorder(c *ui.Context, content func())`

ShineBorder passes a sheen along content's border.

### `ShinyText(c *ui.Context, text string)`

ShinyText passes a sheen over muted text in a loop.

### `Snowfall(c *ui.Context, content func())`

Snowfall drops swaying flakes behind content.

### `Sparkles(c *ui.Context, content func())`

Sparkles blinks small stars around content.

### `Spotlight(c *ui.Context, content func())`

Spotlight casts a soft light following the pointer.

### `Starfield(c *ui.Context, content func())`

Starfield sends points outward from the center behind content.

### `Trail(c *ui.Context, content func())`

Trail leaves dots fading behind the pointer over content.

### `Vignette(c *ui.Context, content func())`

Vignette darkens content's edges toward the corners, breathing.

### `WaterRipple(c *ui.Context, content func())`

WaterRipple expands a ring from each click over content.

### `Waves(c *ui.Context, content func())`

Waves moves layered sine lines behind content.

## 类型

### `type GlowEffectOptions { Mode GlowMode (Mode 决定光晕怎么动，零值走 GlowRotate。); Colors []ui.Color (Colors 是光晕取用的色；少于两条时改用主题信号色。); Blur float32 (Blur 是光晕外扩的模糊半径。); Scale float32 (Scale 是光晕盒相对内容的放大。); Duration time.Duration (Duration 是一整圈或一次呼吸的周期。); Radius float32 (Radius 是光晕盒的圆角。); Opacity float32 (Opacity 是光晕的峰值不透明度。) }`

### `type GlowMode { string }`

### `type PatternKind { int }`

### `type PatternOptions { Kind PatternKind }`

## 常量

### `Checks `

### `GlowBreathe GlowMode`

### `GlowFlow GlowMode`

### `GlowPulse GlowMode`

### `GlowRotate GlowMode`

### `GlowShift GlowMode`

### `GlowStatic GlowMode`

### `Stripes PatternKind`

