# theme

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Paint(el ui.Element; layer Layer) ui.Element`

Paint 把某层投影画到元素上，按从低到高的顺序叠加。

## 函数

### `AccentBorder() s.Color`

AccentBorder 返回强调态的描边：把静止描边朝强调色拉一档，用于选中的卡片、

### `AccentInk() s.Color`

AccentInk 返回「用强调色写字」时的那一支：浅色下压暗、深色下抬亮，直到它

### `AccentSoft() s.Color`

AccentSoft 返回强调色的淡底，明暗两档成对交回，绘制时按当帧主题解。

### `AccentSoftHover() s.Color`

AccentSoftHover 返回软底悬停那一档，与 AccentSoft 同系：两者取一个升序，

### `AccentSoftPress() s.Color`

AccentSoftPress 返回软底按下那一档。

### `Accents() []AccentFamily`

Accents 返回内置强调色族，按展示顺序；给副本，外部改不动内置表。

### `Anim(kind MotionKind) ui.Animation`

Anim 返回某类几何变化（位置、尺寸、缩放）的动画参数。

### `Apply(o Options) `

Apply 就地把 For 的结果装到 Context 上。装同一份主题是空操作，

### `Base(dark bool) *ui.Theme`

Base 返回一套干净的基色主题，供无 Context 的场景（测试、离屏绘制）取用；

### `BlockGap() float32`

BlockGap 返回页面块与块竖排时应当留的间距（DIP，已按密度缩放）。

### `Cast(layer Layer) s.Attr`

Cast 返回某层投影的属性，可以直接交给 Element.Style，不必自己把 token 列表

### `ControlGap() float32`

ControlGap 返回竖排控件之间应当留的间距（DIP）。列里堆两个按钮时把它交给

### `ControlMinHeight() float32`

ControlMinHeight 返回控件的最小高度（DIP）：即便内容为空，按钮与输入框

### `ControlPadX() float32`

ControlPadX 返回控件的横向内衬（DIP，已按密度缩放）。

### `ControlPadY() float32`

ControlPadY 返回控件的纵向内衬（DIP，已按密度缩放）。

### `Current() Language`

Current 返回发布中的设计语言副本，调用方可以改动后再 Use。

### `Default() Language`

Default 返回内置的设计语言；调用方拥有返回值。

### `DefaultElevation() Elevation`

DefaultElevation 返回内置投影。抬起来的面受光于上方：内缘在浅色下是一条

### `DetectPlatform() Platform`

DetectPlatform 把 runtime.GOOS 映射成最接近的外观平台；

### `Edge() float32`

Edge 返回一条分隔线的宽度：浅色下 1 DIP，随字号略微增长。

### `Effects() EffectTokens`

Effects 返回发布中的效果 token。

### `ExportTokens(t *ui.Theme) Tokens`

ExportTokens 从发布中的设计语言构建快照；theme 非 nil 时附带其颜色与明暗，

### `Fade(kind MotionKind) ui.Animation`

Fade 像 Anim，但声明被动画的值不动任何东西（透明度、颜色、模糊）：

### `FadeOut(kind MotionKind) ui.Animation`

FadeOut 是 Out 的非移动版本，与 Fade 同理。

### `FamilyByName(name string) AccentFamily, bool`

FamilyByName 按 id 找一族，找不到返回 false。

### `FontSize(rem float32) float32`

FontSize 按 em 倍数返回字号（配合 ui.Element.FontSize），随主题字号缩放。

### `For(o Options) *ui.Theme`

For 返回一份独立主题，交给宿主的安装点（根视图 SetTheme 或 shell 钩子）。

### `HeadingFont() string`

HeadingFont 返回标题字体栈，没有单独配置时与正文同族。

### `Height(shape Shape; size Size) float32`

Height 返回某族某档控件的高度（DIP，已按字号缩放）。

### `Icon(size Size) float32`

Icon 返回某档图标的边长（DIP，已按字号缩放）。

### `Inner(outer float32; pad float32) float32`

Inner 返回同心圆角：外角 outer、内衬 pad 的容器里，贴边那一层该用

### `InnerRadius(pad float32) float32`

InnerRadius 按当前主题的圆角基准与内衬算同心圆角，省得调用点再去

### `Instant() ui.Animation`

Instant 返回「立刻到位」的动画参数：减少动效或无动画的降级路径用它，

### `IsFlat() bool`

IsFlat 报告发布中的语言是否平面材质（组件可据此改画描边）。

### `Metrics() MetricTokens`

Metrics 返回发布中的度量 token。

### `MonoFont() string`

MonoFont 返回等宽字体栈；配置里没有通用等宽名时补上，

### `Motion() MotionTokens`

Motion 返回发布中的动效 token（时长已按 instant 归一）。

### `Out(kind MotionKind) ui.Animation`

Out 是离开动画：比进入更短、先慢后快，让人不必等它走完。

### `Palette() Colors`

Palette 从 c.Theme() 派生语义色。基色能直接映射的就映射，缺的

### `PaletteOf(t *ui.Theme) Colors`

PaletteOf 是 Palette 的无上下文版：宿主把主题接在手里而非在一帧构建里

### `ProfileByName(name string) Profile, bool`

ProfileByName 按 id 找一档，找不到返回 false。

### `Profiles() []Profile`

Profiles 返回内置主题档，按展示顺序；返回副本防外部改写。

### `RadiiOf() Radii`

RadiiOf 返回当前帧的圆角刻度。基准取 Metrics.Radius（未设置时用

### `Radius(kind RadiusKind) float32`

Radius 返回某档圆角的像素值：以主题（或设计语言）的基准为中心，

### `SansFont() string`

SansFont 返回正文字体栈；未配置时留空，让 MyGo 用系统的 UI 字体。

### `Scale(dip float32) float32`

Scale 把一个按参考字号写的 DIP 度量换算成当前主题的 DIP。

### `SeriesColor(index int) s.Color`

SeriesColor 按索引返回分类色，供多序列图表与图例共用同一映射。

### `ShadowsOf(layer Layer) []Shadow`

ShadowsOf 返回某层在当前明暗下的投影层，从低到高。

### `Space(units float32) float32`

Space 返回按主题间距单位缩放后的间距（units 为倍数）。密度用

### `Style(role Role) ResolvedStyle`

Style 返回某字阶角色在当前帧的样式。

### `TextScale() float32`

TextScale 返回当前主题字号相对度量参考字号的倍数。系统放大文字、

### `Typography() TypeTokens`

Typography 返回发布中的字体与字阶 token。

### `Use(t Language) error`

Use 发布 t 作为设计语言，校验过的值整体替换当前发布的内容。

### `WithAccent(base *ui.Theme; accent s.Color) *ui.Theme`

WithAccent 返回副本，避免一个窗口的强调色污染另一个窗口。

## 类型

### `type AccentFamily { Name string; Light s.Color; Dark s.Color }`

### `type Colors { Background style.Color; Foreground style.Color; Surface style.Color (Surface 是控件与卡片的面（原生控件也画它），SurfaceFg 是其上的文字；); SurfaceFg style.Color; Card style.Color; CardFg style.Color; Popover style.Color; PopoverFg style.Color; Muted style.Color (Muted 是弱填充（轨道、占位底），MutedForeground 是次要文字。); MutedForeground style.Color; Subtle style.Color (Subtle 一族是中性交互底：静止、悬停、按下；Selected 是选中行/项；); SubtleHover style.Color; SubtlePress style.Color; Selected style.Color; SurfaceHover style.Color; SurfacePressed style.Color; Border style.Color; BorderStrong style.Color; Input style.Color; Primary style.Color; PrimaryFg style.Color; PrimaryHover style.Color; PrimaryPress style.Color (PrimaryPress 是按住时的主色；原生主题只有 Accent 一族给了三档，); Secondary style.Color; SecondaryFg style.Color; Accent style.Color (Accent 与 Primary 同源：本库把主题的强调色当作主色用，); AccentFg style.Color; Success style.Color; SuccessFg style.Color; Warning style.Color; WarningFg style.Color; Danger style.Color; DangerFg style.Color; Info style.Color (Info 是「提示」那一档，用主题的强调色充当（ui.Theme 没有 Info）。); InfoFg style.Color; Ring style.Color; Selection style.Color; Backdrop style.Color (Backdrop 是模态遮罩；BackdropMedia 是看图、看视频那种压暗整幅画面的遮罩。); BackdropMedia style.Color; Scrollbar style.Color; Inverse style.Color; InverseFg style.Color; Link style.Color }`

### `type Density { uint8 }`

### `type EffectTokens { PopupScale float32 (PopupScale 是浮层/宽对话框进入时的缩放。); BackdropOpacity, BackdropOpacityMedia float32 (BackdropOpacity 是模态遮罩的不透明度，BackdropOpacityMedia 给看图这类); FadeEdge float32 (FadeEdge 是裁切内容淡出的深度（DIP）。); SpinnerPeriod, SweepPeriod time.Duration (SpinnerPeriod 是转一圈的时长，SweepPeriod 是不确定进度条扫过一遍的时长，); SweepBand float32; LoadingDelay time.Duration (LoadingDelay 让区域的加载指示等一下：比它更早结束的加载不显示指示。); RefreshOpacity float32; ShimmerPeriod time.Duration (ShimmerPeriod 是骨架屏微光一圈的时长（<=0 保持静止），); ShimmerPeak, ShimmerPeakDark float32; ThumbPressScale float32 (ThumbPressScale 是滑块拇指按住时相对静止尺寸的放大倍数。); HoverKeep float32 (HoverKeep 是指针悬停时保留的自身不透明度份额（0.9 即加深一成）。); SoftAlpha, SoftAlphaDark float32 (SoftAlpha 是状态色做软底时的不透明度，明暗分开：暗色底下同样的); SubtleAlpha, SubtleHoverAlpha, SubtlePressAlpha, SelectedAlpha float32 (SubtleAlpha 系列是中性弱填充的份额：静止、悬停、按下、选中。); Material Material (Material 是表面材质：浮起用投影表达层级，平面去掉外投影只留描边/内缘。) }`

### `type Elevation { Resting, Field, Overlay, Tooltip, Panel Shadows }`

### `type Inset { uint8 }`

### `type Language { Typography TypeTokens; Metrics MetricTokens; Motion MotionTokens; Effects EffectTokens; Elevation Elevation }`

### `type Layer { uint8 }`

### `type Material { uint8 }`

### `type MetricTokens { TextBase float32 (TextBase 是度量的参考字号（桌面默认 14）；主题的 FontSize 与它之比); Radius float32 (Radius 是圆角基准；<=0 时跟随 c.Theme().Radius。); Density Density (Density 是控件纵向密度档：只缩放高度与间距，不动字号。); SpacingBase float32 (SpacingBase 是密度换算所用的间距参考（DIP），<=0 时按 MyGo 默认的 4。); HeightButtonSM, HeightButtonMD, HeightButtonLG float32 (控件高度。); HeightInput, HeightTextarea, HeightRow, HeightKbd float32; HeightChipSM, HeightChipMD, HeightChipLG float32; HeightBadgeSM, HeightBadgeMD, HeightBadgeLG float32; HeightAvatarSM, HeightAvatarMD, HeightAvatarLG float32; IconXS, IconSM, IconMD, IconLG float32 (IconXS..LG 是图标边长；Hairline 是分隔线在缩放后的取值。); Hairline float32 }`

### `type MotionKind { uint8 }`

### `type MotionTokens { State, Reveal, Shift, Roll, Page, Popup, Dialog, Drawer, Resize time.Duration; Ease ui.Easing (Ease 是没有别的曲线时的默认：减速停入新状态。); EaseTravel ui.Easing (EaseTravel 是「在两处静止之间移动」的曲线：指示条、对话框、高亮。); EaseResize ui.Easing (EaseResize 是尺寸变化的曲线。); EaseDrawer ui.Easing (EaseDrawer 是抽屉族的曲线。); EaseExit ui.Easing (EaseExit 是离开动画的曲线（先慢后快，更快消失）。) }`

### `type Options { Base *ui.Theme (Base 是显式起点，例如宿主强制了明暗（theme.Base(dark)）。); Accent *s.Color (Accent 覆盖主色，同时重算 AccentHover/Pressed、Selection、Focus 与前景。); Family *AccentFamily (Family 按当前主题的明暗取该族标定过的那一支，用来替掉「一颗 hex 明暗共用」：); FontSize float32 (FontSize 与 Radius 是绝对 DIP：设了就固定，不再随系统文字缩放变化。); Radius float32; Font string (Font 是字体栈，逗号分隔；MyGo 认识 system-ui、monospace 这类通用名。); ThinScrollbars bool (ThinScrollbars 缩细视觉滑块，但保留宽命中区域。false 不是「别动」而是退回) }`

### `type Platform { string }`

### `type Profile { Name string; Accent s.Color (Accent 是该档的展示色（选档面板上的那颗色块），以浅色那一档为准；); Family string; Radius float32; FontSize float32; Sans string; ThinScrollbars bool; Density Density; Material Material }`

### `type Radii { XS, SM, MD, LG, XL, XXL, Full float32 }`

### `type RadiusKind { uint8 }`

### `type ResolvedStyle { Size, Line float32; Weight int; Tracking float32; Font string }`

### `type Role { uint8 }`

### `type Shadow { X, Y, Blur, Spread float32; Color style.Color; Inset bool }`

### `type ShadowToken { X float32; Y float32; Blur float32; Spread float32; Color string; Inset bool }`

### `type Shadows { Light, Dark []Shadow }`

### `type Shape { uint8 }`

### `type Shares { Light, Dark float32 }`

### `type Size { uint8 }`

### `type Status { uint8 }`

### `type TextStyle { Size, Line float32; Weight int; Tracking float32; Mono bool; Heading bool }`

### `type Tokens { Dark bool; Radius map[string]float32; Space map[string]float32; Height map[string]float32; Icon map[string]float32; Type map[string]TypeToken; Motion map[string]float32; Effects map[string]float32; Colors map[string]string; Shadow map[string]string }`

### `type TypeToken { Size float32; Line float32; Weight int; Font string }`

### `type TypeTokens { Sans, Heading, Mono string (Sans 是正文字体栈，Heading 是标题字体栈（空则跟随 Sans），); Roles map[Role]TextStyle (Roles 是未缩放的字阶角色，以 RoleBody 为基准；Style 按主题字号缩放它们。) }`

## 常量

### `DensityCompact `

DensityCompact 收紧控件，适合密集表格与工具条。

### `DensityDefault Density`

DensityDefault 保持参考度量，倍数为 1。

### `DensityRoomy `

DensityRoomy 明显加大高度与间距，适合触屏。

### `DensitySnug `

DensitySnug 比默认略高一点。

### `IconSizePx float32`

### `IconSizeSmallPx float32`

### `InsetBadge Inset`

InsetBadge 是贴在小件上的计数与按键：计数气泡、kbd、单位角标。

### `InsetBar `

InsetBar 是一条只有一行控件的横杆：工具条、分页条、表头、菜单项。

### `InsetCard `

InsetCard 是带边框与底色的面：卡片、面板、弹层的内容区。

### `InsetChip `

InsetChip 是一行文字大小的可选中块：chip、tag、状态徽章。

### `InsetRow `

InsetRow 是带说明的一行，或卡片里成组的字段：列表行、内嵌凹槽。

### `InsetSection `

InsetSection 是成块分区：大表单、登录卡、空态，需要更多呼吸。

### `LayerCard Layer`

LayerCard 是卡片与静态面，LayerField 是描边控件，

### `LayerField `

### `LayerOverlay `

### `LayerPanel `

### `LayerTooltip `

### `MaterialElevated Material`

MaterialElevated 用外投影表达层级。

### `MaterialFlat `

MaterialFlat 去掉外投影，靠描边与内缘区分面。

### `MotionDialog `

MotionDialog 是对话框、模态与其遮罩。

### `MotionDrawer `

MotionDrawer 是抽屉、边缘面板滑入。

### `MotionPage `

MotionPage 是整页滑到下一页。

### `MotionPopup `

MotionPopup 是锚定浮层与下拉出现、离开。

### `MotionResize `

MotionResize 是面板、侧栏的尺寸变化。

### `MotionReveal `

MotionReveal 是内容展开收起：折叠面板、指示条移到另一项。

### `MotionRoll `

MotionRoll 是数字翻滚。

### `MotionShift `

MotionShift 是行/页签为被拖动的那一个让位。

### `MotionState MotionKind`

MotionState 是控件原地换态：填充、边框、墨色淡入，勾画法。

### `PlatformAuto Platform`

PlatformAuto 跟随当前系统（runtime.GOOS 推断）。

### `PlatformGnome Platform`

### `PlatformMacOS Platform`

### `PlatformWindows Platform`

### `RadiusFull `

### `RadiusLg `

### `RadiusMd `

### `RadiusSm `

### `RadiusXl `

### `RadiusXs RadiusKind`

### `RoleBody Role`

### `RoleCode `

### `RoleH1 `

### `RoleH2 `

### `RoleH3 `

### `RoleH4 `

### `RoleH5 `

### `RoleH6 `

### `RoleHelp `

### `RoleLG `

### `RoleLabel `

### `RoleSM `

### `RoleXL `

### `RoleXS `

### `ShapeAvatar `

### `ShapeBadge `

### `ShapeButton Shape`

### `ShapeChip `

### `ShapeInput `

### `ShapeKbd `

### `ShapeRow `

### `ShapeTextarea `

### `SizeDefault Size`

SizeDefault 是「没特别要求」的那一档，取值等同 SizeMD。

### `SizeLG `

### `SizeMD `

### `SizeSM `

### `SizeXS `

SizeXS 只部分族有对应值；没有的族回落到 SizeSM。

### `StatusDanger `

### `StatusInfo `

### `StatusNeutral Status`

### `StatusSuccess `

### `StatusWarning `

### `TrackingTight `

### `WeightBold `

### `WeightMedium `

### `WeightNormal `

### `WeightSemibold `

