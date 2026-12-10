# smithchart

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Chart(props Props) ui.Element`

Chart 以原生组件展示 Smith 图：在应用视图中调用一次，填满布局所给区域。

## 函数

### `AllLabels() Labels`

AllLabels 打开图表所能写出的全部标记，供文档插图或手绘示例。

### `At(angle float64; magnitude float64) Gamma`

At 由该幅度、该相位（弧度，自右缘逆时针，同 Angle）得到圆盘上的点。

### `BuildMatchWaypoints(load Z; steps []MatchStep; samplesPerStep int) []Z`

BuildMatchWaypoints 从负载沿各步行走，在等 r 或等 g 圆上分段采样。

### `ComputeMatchAdvice(load Z; z0 float64; freqHz float64; opts MatchOptions) MatchAdvice`

ComputeMatchAdvice 列出在 z0 欧姆下将负载匹配到 MatchZ0 的 L、π、T 方案。

### `DefaultPalette(t *ui.Theme) Palette`

DefaultPalette 取 theme 颜色并补上 theme 无对应项的：网格、轮圈刻度、穿过读数的圆环。

### `DefaultQ() []float64`

DefaultQ 是未指定品质时图表绘制的默认集合：与印刷版图 Q 刻度一致，

### `DefaultReactance() []float64`

### `DefaultResistance() []float64`

DefaultResistance 与 DefaultReactance 是调用方未指定时图表绘制的默认环列，

### `DenormalizeZ(z Z; z0 float64) float64`

DenormalizeZ 将归一化 Z 乘以 z0。

### `FineReactance() []float64`

FineReactance 是电抗弧的同类阶梯，轴两侧各一套。

### `FineResistance() []float64`

FineResistance 是密网绘制用的电阻阶梯：靠短路处百分之一欧一档，

### `FormatFarad(f float64; ok bool) string`

FormatFarad 为匹配步骤读数写电容值。

### `FormatGamma(g Gamma) string`

FormatGamma 将反射系数写成读数第二行：回波大小与相位。

### `FormatHenry(h float64; ok bool) string`

FormatHenry 为匹配步骤读数写电感值。

### `FormatReferenceZ0(z0 float64) string`

FormatReferenceZ0 写图表参考阻抗标题。

### `FormatReturnLoss(g Gamma) string`

FormatReturnLoss 按仪器标注方式写回波损耗（dB）。

### `FormatVSWR(g Gamma) string`

FormatVSWR 在 g 处写驻波比。

### `FormatWavelengths(v float64) string`

FormatWavelengths 用图表自带的减号写圆边标度读数。

### `FormatZ(z Z) string`

FormatZ 将阻抗写成图表读数样式：电抗单独带符号，

### `FormatZOhms(z Z; z0 float64) string`

FormatZOhms 在参考 z0（欧姆）下将归一化 Z 写成物理 R+jX。

### `FromZ(z Z) Gamma`

FromZ 由阻抗求反射系数：(z − 1) / (z + 1)。

### `GammaMagFromPowerRatio(pRef float64; pFwd float64) float64, bool`

GammaMagFromPowerRatio 由反射功率与入射功率（瓦特线性值）求 |Γ|。

### `GammaMagFromVSWR(vswr float64) float64, bool`

GammaMagFromVSWR 由驻波比（≥1）推出 |Γ|。

### `InsideUnitDisk(z Z) bool`

InsideUnitDisk 判断归一化阻抗是否落在图表上。

### `MatchPathTrace(waypoints []Z; pal Palette) Trace`

MatchPathTrace 是操作者选定方案后应用显示的匹配路径迹线。

### `NormalizeZ(rOhm float64; xOhm float64; z0 float64) Z, bool`

NormalizeZ 用 z0 除物理 R+jX 得到归一化值。z0 必须为正。

### `PaletteForExport(opt PictureOptions) Palette`

PaletteForExport 构建 PictureWithOptions 一帧将使用的调色板。

### `Picture(width int; height int; props Props) image.Image`

Picture 将一帧图表画进给定尺寸的位图。Props.View 可为 nil；OnPick 被忽略。结果可用于 PNG 导出或缩略图。

### `PictureWithOptions(width int; height int; props Props; opt PictureOptions) image.Image`

PictureWithOptions 用导出主题与可选缩放渲染一帧。

### `PreparePictureProps(props Props; opt PictureOptions) Props`

PreparePictureProps 为导出复制 props：无拾取器，调色板来自选项。

### `QCircle(q float64) Arc, bool`

QCircle 是品质因数为 q 的点构成的弧——按随附电阻量的电抗 |X|/R 定义。

### `QLabel(q float64) Gamma`

QLabel 是品质弧标数位置：弧顶与虚轴交处，

### `ReactanceLabel(x float64) Gamma`

ReactanceLabel 是电抗弧标数位置：远离开路的一端、落在弧上而非图外，

### `ReactanceRing(x float64) Arc, bool`

ReactanceRing 是阻抗虚部为 x 的点构成的弧：圆心 (1, 1/x)、半径 1/|x| 的圆上

### `ResistanceLabel(r float64) Gamma`

ResistanceLabel 是电阻环标数位置：朝向短路方向与实轴的交点。

### `ResistanceRing(r float64) Circle, bool`

ResistanceRing 是阻抗实部为 r 的点构成的圆：圆心 (r/(1+r), 0)，

### `RimDegrees(step float64; label float64) []RimMark`

RimDegrees 是反射系数角度沿图缘的刻度：每 step 度一刻度、每 label 度一数，

### `RimTicks(step float64; label float64) []RimMark`

RimTicks 是朝向发生器的波长刻度：半波长绕圆盘一圈，

### `RimTicksLoad(step float64; label float64) []RimMark`

RimTicksLoad 是同一刻度朝向负载的读法：位置相同、数值相差半波长。

### `Schemes() []Scheme`

Schemes 返回图表提供的全部 Scheme，顺序为供调用方展示用：从最艳到无色。

### `StandingWaveAt(g Gamma; wavelengths float64) float64`

StandingWaveAt 给定负载反射系数 g，距负载 wavelengths 处电压驻波幅度。

### `SweepTrace(points []Z; freqHz []float64; pal Palette) Trace`

SweepTrace 构造沿频率渐变色、带方向箭头的迹线。

### `TrailTrace(points []Z; pal Palette) Trace`

TrailTrace 用 palette 迹线墨色贯穿 trail 点连成扫掠线。

### `VSWRCircle(v float64) Circle, bool`

VSWRCircle 是相对匹配中心反射幅度为给定驻波比 v 的圆环：|Γ| = (v − 1)/(v + 1)。

### `ValidLoadZ(z Z) bool`

ValidLoadZ 判断归一化阻抗是否为图表可显示、可匹配的被动负载：在单位圆盘内且电阻为正。

### `WattsFromDBm(dBm float64) float64`

WattsFromDBm 将 dBm 转为线性瓦特。

### `WavelengthsToGenerator(g Gamma) float64`

WavelengthsToGenerator 为圆边外刻度在该点的读数：

### `WavelengthsToLoad(g Gamma) float64`

WavelengthsToLoad 为同一圈数字反向阅读的读数，

### `ZFromForwardReflectDBm(pFwdDBm float64; pRefDBm float64; phaseRad float64; z0 float64) Z, bool`

ZFromForwardReflectDBm 是 ZFromForwardReflectWatts 的 dBm 形式。

### `ZFromForwardReflectWatts(pFwd float64; pRef float64; phaseRad float64; z0 float64) Z, bool`

ZFromForwardReflectWatts 由正向/反射功率、反射相位（弧度）与参考 z0（欧姆）

### `ZFromReflectCoeff(mag float64; phaseRad float64) Z`

ZFromReflectCoeff 由 |Γ| 与相位（弧度，自 +Re 逆时针）映射到 Z。

### `ZFromVSWRPhase(vswr float64; phaseRad float64) Z, bool`

ZFromVSWRPhase 在仪器只报告幅度时，由 VSWR 与反射相位构造 Z。

## 类型

### `type Arc { CX, CY, R float64; From, To float64 }`

### `type Circle { CX, CY, R float64 }`

### `type Density { int }`

### `type Gamma { Re, Im float64 }`

### `type Grid { Density Density (Density 为各族选取绘制用的阶梯，供调用方要更密或更疏的图、); Resistance []float64 (Resistance 与 Reactance 为各族绘制的数值，单位与系统一致。); Reactance []float64; Admittance bool (Admittance 在同一圆盘上叠绘电导/电纳网，相对阻抗网转半圈：); AdmittanceDensity Density; Conductance []float64 (Conductance 与 Susceptance 为第二网两族的取值，规则同阻抗对：); Susceptance []float64; Thin bool (Thin 裁去所绘各阶梯（含命名网格与底下稠密网）在轴两端过密处。) }`

### `type Labels { Rings bool (Rings 在圆边写向发生器方向的波长，并标下一格的起点。); RimLoad bool (RimLoad 在发生器列外再加同刻度第二列（向负载方向读数）。); RimDegrees bool; Resistance bool (Resistance 在环与轴交点处标电阻；Reactance 在弧伸出盘缘处标电抗。); Reactance bool; Conductance bool (Conductance 与 Susceptance 用第二网色标其环与弧。); Susceptance bool; FineGrid bool (FineGrid 此处唯一不写数字的选项：纸质图在命名环下铺的稠密网，便于插读。); Axis bool (Axis 为零电抗线，自短路画至开路；网格横穿并沿其编号，缺之则数字悬空。); Coordinates bool (Coordinates 画与轴正交的另一坐标线：反射系数纯虚的点，); Quality bool (Quality 用等 Q 弧绕盘，每条过短路、开路，在弧顶标 Q；); StandingWave bool (StandingWave 沿轴绘制驻波电压，把所持读数说成线而非点。) }`

### `type MatchAdvice { Status MatchStatus; Message string; Load Z; Solutions []MatchSolution; Qualitative []string }`

### `type MatchElementKind { string }`

### `type MatchOptions { Topologies []MatchTopology; QDelta float64; PathSamples int }`

### `type MatchSolution { ID string; Topology MatchTopology; Title string; Steps []MatchStep; PathHint string; DesignQ float64; Waypoints []Z; Score float64 }`

### `type MatchStatus { string }`

### `type MatchStep { Kind MatchElementKind; Normalized float64; Henry float64; Farad float64; HaveHenry bool; HaveFarad bool; Label string; SmithHint string }`

### `type MatchTopology { string }`

### `type Palette { Disk s.Color (Disk 是图盘面，Edge 是盘面止于的轮圈。); Edge s.Color; Ring s.Color (Ring 是网格线，Axis 是叠在其上的实轴（各电阻圆相交、电抗为零处）。); Axis s.Color; Fine s.Color (Fine 是命名网格下方的细密网，比网格更淡，); Tick s.Color (Tick 是轮圈刻度，Text 是标出各圆环的数值；Small 用于更密的轮圈刻度。); Text s.Color; Small s.Color; Trace s.Color (Trace 是测量线，Mark 是其上的点。Readout 是指针所求读数，); Mark s.Color; Readout s.Color; VSWR s.Color; Match s.Color (Match 是从钉住的负载沿匹配网络到圆心的路径，); Admittance s.Color (Admittance 是第二层网络的线：导纳与电纳圆叠在阻抗圆上；); Quality s.Color (Quality 是等 Q 弧，Wave 是沿轴绘制的驻波。二者供对照网格而非衬托网格，); Wave s.Color; AdmittanceStyle Style (三种 Style 在调用方需用线型而非墨色区分参考曲线时区分驻波环、等 Q 弧与第二层网：); VSWRStyle Style; QualityStyle Style; MatchStyle Style; RingWidth float32 (度量单位为 DIP。); EdgeWidth float32; TraceWidth float32; MarkWidth float32; TickWidth float32; FineWidth float32; AdmittanceWidth float32 (AdmittanceWidth 是第二层网的线宽。未指定时与阻抗网相同；); TextSize float32 (TextSize 标圆环数字，SmallSize 标轮圈刻度（更密）。); SmallSize float32; Dot float32 (Dot 是点标记的横向尺寸。); RimTick float32 (RimTick、RimTickMajor 是轮圈刻度超出盘边的长度，带数字者更长。); RimTickMajor float32; RimReach float32 (RimReach 是轮圈数字第一列写出盘边的距离（以该字号计），); RimGap float32; WaveReach float32 (WaveReach 是驻波相对盘半径、在最高波峰处离轴的距离比例。) }`

### `type PictureOptions { Scheme Scheme (Scheme 选用固定印刷调色板。为零则保留主题/默认调色板，); LightPaper bool (LightPaper 使用白底图表面色与适合印刷/PDF 的深色墨迹。); Scale float32 (Scale 为每 DIP 的设备像素数；为零则为 1。) }`

### `type Point { Z Z; Name string (Name 为调用方名称，写在点旁；图表无自有文案，无名则仅圆点。); Color s.Color (Color 为点色；调用方有指定则用，否则用 palette。); VSWR bool (VSWR 经该点画驻波比圆，使比值可沿图目视追踪。) }`

### `type Props { Grid Grid; Labels Labels; Points []Point; Traces []Trace; View *View (View 为应用对图表的状态：指针所求读数及读取时尺寸。); Palette *Palette (Palette 为图表外观；省略则跟随窗口主题。); Label string (Label 供辅助技术命名图表，用应用语言，是图表向调用方索要的唯一字符串。); Rotate float64 (Rotate 绕中心顺时针旋转整图（度）。半圈为导纳图：); Scale float64 (Scale 为圆盘占布局盒的比例：1 或未说则为留刻度后最大圆盘；); Snap Snap (Snap 指定指针吸附到何处：所经扫掠或所指网格交叉。); OnPick func( Z) (OnPick 在指针松开或 Enter 确认时以阻抗回调。); ReferenceZ0 float64 (ReferenceZ0 为系统阻抗（欧姆）。为正时写在指针读数旁及无障碍描述中。) }`

### `type RimMark { Angle float64; Label string }`

### `type Scheme { uint8 }`

### `type Snap { Trace bool (Trace 吸附到扫掠线段上最近点，而非单个测量点；扫掠按连线阅读。); Grid bool (Grid 吸附到两族曲线交点，即两标号合读的阻抗。仅搜当前所绘网，) }`

### `type Style { uint8 }`

### `type Trace { Name string; Points []Z; Color s.Color; Style Style; FreqHz []float64 (FreqHz 为各点频率（Hz）。FreqGradient 且 len(FreqHz)==len(Points) 时，); FreqGradient bool (FreqGradient 沿 FreqHz 为扫掠着色。); Arrows bool (Arrows 在扫掠上画方向 chevron。); ArrowEvery int (ArrowEvery 为相邻箭头间隔的段数；零则大约每条扫掠八个。) }`

### `type Trail { Max int (Max 保留的点数；为零则用 trailDefaultMax。); MinGap float64 (MinGap 再保留样本前 |Δz| 的最小间隔；为零用默认。); MinInterval time.Duration (MinInterval 同一点上两次样本的最短间隔；为零则为一秒。); pts []Z; at time.Time }`

### `type View { Picked Z (Picked 为指针或按键最后置放的读数，Shown 表示是否显示读数；由图表写入。); Shown bool; gamma Gamma; held bool; disk disk; pal Palette (pal 为上一帧绘制所用外观，与 disk 成对保存：指针无主题可问，); keys ui.Element (keys 是这棵树自己的根元素：1.0 里 Element 不再一帧就过期，握住它就能在事件里); desc *ui.Signal[string] (desc 是无障碍读数：1.0 里改字段不会自动刷新 Description。) }`

### `type Z { R, X float64 }`

## 常量

### `DensityCoarse `

DensityCoarse 仅保留手容易指的环——匹配负载及近旁两三档——

### `DensityFine `

DensityFine 是测量读数用的密阶梯，可标可画：

### `DensityOff `

DensityOff 完全不绘该族。作为阶梯选项而非空切片，

### `DensityStandard Density`

DensityStandard 与印刷版图同名：读数所依的主环，且可标数。

### `MatchImpossible MatchStatus`

### `MatchMatched MatchStatus`

### `MatchOK MatchStatus`

### `MatchSeriesC MatchElementKind`

### `MatchSeriesL MatchElementKind`

### `MatchShuntC MatchElementKind`

### `MatchShuntL MatchElementKind`

### `MatchTopologyL MatchTopology`

### `MatchTopologyPi MatchTopology`

### `MatchTopologyT MatchTopology`

### `SchemeAcademic `

SchemeAcademic 为期刊插图：近黑墨强调论文主线，其余退后。

### `SchemeBalanced `

SchemeBalanced 适合幻灯：色相分得开、远距离可辨、不过分抢眼。

### `SchemeInstrument Scheme`

SchemeInstrument 为仪器屏：深蓝测量、砖红 admittance、金色标记便于辨认。

### `SchemeMono `

SchemeMono 经复印仍可读：四档灰度，层级全靠线型——实线、长虚线、虚线、点线。

### `StyleDashDot `

StyleDashDot 为点划线：实线、空白、点、空白。

### `StyleDashed `

StyleDashed 为参考线样式，一段实线一段空白各一单位长度，

### `StyleDotted `

StyleDotted 为仅由点构成的最淡线型，约四分之一为墨、其余透出盘面。

### `StyleLongDash `

StyleLongDash 为加长实线段的断续，印刷图用于希望后读的曲线。

### `StyleSolid `

StyleSolid 为整线：网格及叠在其上的扫描线。

### `StyleUnset Style`

StyleUnset 表示未指定线型，采用该角色的默认 Style。

