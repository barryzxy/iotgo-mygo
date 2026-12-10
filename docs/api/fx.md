# fx

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Aurora(content func()) ui.Element`

“极光”会在内容后方显示柔和的主题色带。

### `Beam(from ui.Point; to ui.Point; content func()) ui.Element`

光束在内容后方的两个方框式锚点之间穿行。

### `Blob(content func()) ui.Element`

Blob 在内容后面变形为柔和的形状。

### `BorderBeam(content func()) ui.Element`

BorderBeam 在内容边框周围显示一条光带。

### `Bubbles(content func()) ui.Element`

气泡在内容后方升起形成圆圈，并在接近顶部时淡出。

### `Caret() ui.Element`

插入符号是一个闪烁的文本插入符号，高一行。

### `ClickBurst(content func()) ui.Element`

ClickBurst 会在每次点击内容时爆出粒子。

### `Confetti(run *ui.Signal[uint64]; content func()) ui.Element`

彩纸屑爆裂落下，在运行变化时在内容上方旋转。

### `ConicBorder(content func()) ui.Element`

ConicBorder 用旋转的锥形渐变环绕内容。

### `ConicSpin(content func()) ui.Element`

ConicSpin 在内容后面显示一个柔和的锥形渐变。

### `DotBackdrop(content func()) ui.Element`

DotBackdrop 绘制一个漂浮在内容后面的点阵。

### `DotGlobe(content func()) ui.Element`

DotGlobe 在内容后面呈现一个由点组成的球体。

### `Fireworks(run *ui.Signal[uint64]; content func()) ui.Element`

烟花升空后，在运行变化时绽放出火花。

### `Flicker(text string) ui.Element`

闪烁效果显示文本像故障的标志一样间歇性变暗。

### `FlowingText(text string) ui.Element`

FlowingText 用不断移动的渐变色填充文本。

### `Frosted(content func()) ui.Element`

磨砂是一种使位于其后的内容模糊的面板。

### `GlowEffect(o GlowEffectOptions; content func()) ui.Element`

GlowEffect 给内容包一圈多色流动的柔和光晕。

### `GradientBackdrop(content func()) ui.Element`

渐变背景从强调色到表面色填充在内容后面，缓慢变化。

### `GradientText(text string) ui.Element`

GradientText 将文本从强调色填充为成功色；文本逐渐显现。

### `Grain(content func()) ui.Element`

颗粒效果会在内容上呈现出微弱的抖动点。

### `GridBackdrop(content func()) ui.Element`

GridBackdrop 绘制漂浮在内容背后的浅色网格线。

### `Halftone(content func()) ui.Element`

半色调通过内容背后的旋转渐变来调整网格点的尺寸。

### `LightRays(content func()) ui.Element`

光线：从左上方照射的光线在内容后方摇曳。

### `MagicCard(content func()) ui.Element`

MagicCard 是一张会随着指针移动而发光的卡片。

### `MatrixRain(content func()) ui.Element`

MatrixRain 在内容后面显示一列列不断变化的符号。

### `Mesh(content func()) ui.Element`

网格将四角彩色网格移至内容后面。

### `Meteors(content func()) ui.Element`

流星以对角线方向划过内容后方。

### `OrbitRings(content func()) ui.Element`

OrbitRings 会在内容后方的同心圆环上显示圆点。

### `Particles(content func()) ui.Element`

粒子漂移的点状效果出现在内容后面，并在边缘处环绕。

### `Pattern(o PatternOptions; content func()) ui.Element`

图案漂移：条纹或格纹在内容后方以主题色调显示。

### `Plasma(content func()) ui.Element`

等离子体通过将正弦场移至内容后面来为单元格着色。

### `Rainfall(content func()) ui.Element`

雨滴在内容后面留下倾斜的条纹。

### `RetroGrid(content func()) ui.Element`

RetroGrid 将透视网格滚动至内容后方的观看者方向。

### `RippleBackdrop(content func()) ui.Element`

RippleBackdrop 从内容背后的中心向外扩展圆环。

### `Scanlines(content func()) ui.Element`

“扫描线”会在内容上滚动显示淡淡的线条和一条带状阴影。

### `ShimmerSurface(content func()) ui.Element`

ShimmerSurface 在内容背后的表面上呈现出缓慢的光泽。

### `ShineBorder(content func()) ui.Element`

ShineBorder 在内容的边框上添加光泽。

### `ShinyText(text string) ui.Element`

ShinyText 会以循环方式在柔和的文本上添加光泽。

### `Snowfall(content func()) ui.Element`

雪花飘落，雪片在内容后面摇曳。

### `Sparkles(content func()) ui.Element`

闪光效果会在内容周围闪烁小星星。

### `Spotlight(content func()) ui.Element`

聚光灯会随着指针投射出柔和的光线。

### `Starfield(content func()) ui.Element`

星空效果从内容背后的中心向外发射点。

### `Trail(content func()) ui.Element`

当指针在内容上移动时，轨迹会留下逐渐消失的点。

### `Vignette(content func()) ui.Element`

晕影效果使内容边缘向四角变暗，呈现呼吸感。

### `WaterRipple(content func()) ui.Element`

WaterRipple 会在每次点击内容时扩展一个圆环。

### `Waves(content func()) ui.Element`

波浪使分层的正弦曲线在内容后方移动。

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

