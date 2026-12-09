# fx

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Aurora(content func()) ui.Element`

Aurora moves soft bands of theme colors behind content.

### `Beam(from ui.Point; to ui.Point; content func()) ui.Element`

Beam runs light between two box-fraction anchors behind content.

### `Blob(content func()) ui.Element`

Blob morphs a soft shape behind content.

### `BorderBeam(content func()) ui.Element`

BorderBeam runs a light segment around content's border.

### `Bubbles(content func()) ui.Element`

Bubbles rises circles behind content, fading near the top.

### `Caret() ui.Element`

Caret is a blinking text caret one line tall.

### `ClickBurst(content func()) ui.Element`

ClickBurst bursts particles from each click over content.

### `Confetti(run *ui.Signal[uint64]; content func()) ui.Element`

Confetti bursts falling, spinning pieces over content when run changes.

### `ConicBorder(content func()) ui.Element`

ConicBorder rings content with a turning conic gradient.

### `ConicSpin(content func()) ui.Element`

ConicSpin turns a soft conic gradient behind content.

### `DotBackdrop(content func()) ui.Element`

DotBackdrop draws a dot grid drifting behind content.

### `DotGlobe(content func()) ui.Element`

DotGlobe turns a sphere of dots behind content.

### `Fireworks(run *ui.Signal[uint64]; content func()) ui.Element`

Fireworks rises shells that open into sparks when run changes.

### `Flicker(text string) ui.Element`

Flicker shows text dimming in bursts like a failing sign.

### `FlowingText(text string) ui.Element`

FlowingText fills text with gradient stops that keep moving.

### `Frosted(content func()) ui.Element`

Frosted is a panel that blurs what lies behind it.

### `GlowEffect(o GlowEffectOptions; content func()) ui.Element`

GlowEffect 给内容包一圈多色流动的柔和光晕。

### `GradientBackdrop(content func()) ui.Element`

GradientBackdrop fills behind content from accent to surface, turning slowly.

### `GradientText(text string) ui.Element`

GradientText fills text from accent to success; it rises in.

### `Grain(content func()) ui.Element`

Grain flickers faint dither dots over content.

### `GridBackdrop(content func()) ui.Element`

GridBackdrop draws faint grid lines drifting behind content.

### `Halftone(content func()) ui.Element`

Halftone sizes grid dots by a turning gradient behind content.

### `LightRays(content func()) ui.Element`

LightRays fans swaying rays from the top left behind content.

### `MagicCard(content func()) ui.Element`

MagicCard is a card whose glow follows the pointer.

### `MatrixRain(content func()) ui.Element`

MatrixRain drops columns of changing glyphs behind content.

### `Mesh(content func()) ui.Element`

Mesh shifts a four-corner color mesh behind content.

### `Meteors(content func()) ui.Element`

Meteors crosses streaks diagonally behind content.

### `OrbitRings(content func()) ui.Element`

OrbitRings turns dots on concentric rings behind content.

### `Particles(content func()) ui.Element`

Particles drifts dots behind content, wrapping at the edges.

### `Pattern(o PatternOptions; content func()) ui.Element`

Pattern drifts stripes or checks in theme tints behind content.

### `Plasma(content func()) ui.Element`

Plasma colors cells by moving sine fields behind content.

### `Rainfall(content func()) ui.Element`

Rainfall drops slanted streaks behind content.

### `RetroGrid(content func()) ui.Element`

RetroGrid scrolls a perspective grid toward the viewer behind content.

### `RippleBackdrop(content func()) ui.Element`

RippleBackdrop expands rings from the center behind content.

### `Scanlines(content func()) ui.Element`

Scanlines rolls faint lines and a band down over content.

### `ShimmerSurface(content func()) ui.Element`

ShimmerSurface passes a slow sheen over a surface behind content.

### `ShineBorder(content func()) ui.Element`

ShineBorder passes a sheen along content's border.

### `ShinyText(text string) ui.Element`

ShinyText passes a sheen over muted text in a loop.

### `Snowfall(content func()) ui.Element`

Snowfall drops swaying flakes behind content.

### `Sparkles(content func()) ui.Element`

Sparkles blinks small stars around content.

### `Spotlight(content func()) ui.Element`

Spotlight casts a soft light following the pointer.

### `Starfield(content func()) ui.Element`

Starfield sends points outward from the center behind content.

### `Trail(content func()) ui.Element`

Trail leaves dots fading behind the pointer over content.

### `Vignette(content func()) ui.Element`

Vignette darkens content's edges toward the corners, breathing.

### `WaterRipple(content func()) ui.Element`

WaterRipple expands a ring from each click over content.

### `Waves(content func()) ui.Element`

Waves moves layered sine lines behind content.

## 类型

### `type GlowEffectOptions { Mode GlowMode (Mode 决定光晕怎么动，零值走 GlowRotate。); Colors []s.Color (Colors 是光晕取用的色；少于两条时改用主题信号色。); Blur float32 (Blur 是光晕外扩的模糊半径。); Scale float32 (Scale 是光晕盒相对内容的放大。); Duration time.Duration (Duration 是一整圈或一次呼吸的周期。); Radius float32 (Radius 是光晕盒的圆角。); Opacity float32 (Opacity 是光晕的峰值不透明度。) }`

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

