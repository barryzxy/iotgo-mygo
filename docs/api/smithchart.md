# smithchart

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Chart(props Props) ui.Element`

Chart shows a Smith chart as a native component: one call in the app's own

## 函数

### `AllLabels() Labels`

AllLabels is the chart with everything it can write written, which is what

### `At(angle float64; magnitude float64) Gamma`

At is the place on the chart a reflection coefficient of that size at that

### `BuildMatchWaypoints(load Z; steps []MatchStep; samplesPerStep int) []Z`

BuildMatchWaypoints walks the steps from a load and samples each leg along the

### `ComputeMatchAdvice(load Z; z0 float64; freqHz float64; opts MatchOptions) MatchAdvice`

ComputeMatchAdvice lists L, pi, and T ways to match load to MatchZ0 at z0 ohms.

### `DefaultPalette(t *ui.Theme) Palette`

DefaultPalette takes the theme's colors and adds what a theme has no word

### `DefaultQ() []float64`

DefaultQ is the set of qualities a chart asked for none draws: the ones a

### `DefaultReactance() []float64`

### `DefaultResistance() []float64`

DefaultResistance and DefaultReactance are the rings a chart whose caller

### `DenormalizeZ(z Z; z0 float64) float64`

DenormalizeZ multiplies normalized Z by z0.

### `FineReactance() []float64`

FineReactance is the same ladder for the arcs, one for each side of the axis.

### `FineResistance() []float64`

FineResistance is the resistance ladder the dense net is drawn for: hundredths

### `FormatFarad(f float64; ok bool) string`

FormatFarad writes a capacitance for a match step readout.

### `FormatGamma(g Gamma) string`

FormatGamma writes a reflection coefficient as the second line of a

### `FormatHenry(h float64; ok bool) string`

FormatHenry writes an inductance for a match step readout.

### `FormatReferenceZ0(z0 float64) string`

FormatReferenceZ0 writes the chart's reference impedance caption.

### `FormatReturnLoss(g Gamma) string`

FormatReturnLoss writes return loss in dB the way an instrument labels it.

### `FormatVSWR(g Gamma) string`

FormatVSWR writes the standing-wave ratio at g.

### `FormatWavelengths(v float64) string`

FormatWavelengths writes a rim figure with the chart's own minus sign.

### `FormatZ(z Z) string`

FormatZ writes an impedance as a chart's figure has it, with the

### `FormatZOhms(z Z; z0 float64) string`

FormatZOhms writes normalized Z as physical R+jX at reference z0 (ohms).

### `FromZ(z Z) Gamma`

FromZ is the reflection coefficient of an impedance: (z − 1) / (z + 1).

### `GammaMagFromPowerRatio(pRef float64; pFwd float64) float64, bool`

GammaMagFromPowerRatio is |Γ| from reflected and forward power (linear watts).

### `GammaMagFromVSWR(vswr float64) float64, bool`

GammaMagFromVSWR is |Γ| implied by a standing-wave ratio (≥ 1).

### `InsideUnitDisk(z Z) bool`

InsideUnitDisk says whether a normalized impedance belongs on the chart.

### `MatchPathTrace(waypoints []Z; pal Palette) Trace`

MatchPathTrace is the purple path an app shows after the operator picks a solution.

### `NormalizeZ(rOhm float64; xOhm float64; z0 float64) Z, bool`

NormalizeZ divides physical R+jX by z0. z0 must be positive.

### `PaletteForExport(opt PictureOptions) Palette`

PaletteForExport builds the palette a PictureWithOptions frame will paint with.

### `Picture(width int; height int; props Props) image.Image`

Picture paints one chart frame into a bitmap of the given size. Props.View may

### `PictureWithOptions(width int; height int; props Props; opt PictureOptions) image.Image`

PictureWithOptions renders one frame with export theme and optional scale.

### `PreparePictureProps(props Props; opt PictureOptions) Props`

PreparePictureProps copies props for export: no picker, palette from options.

### `QCircle(q float64) Arc, bool`

QCircle is the arc of places whose quality factor is q - the reactance

### `QLabel(q float64) Gamma`

QLabel is where a quality's arc is numbered: its own top, where the arc

### `ReactanceLabel(x float64) Gamma`

ReactanceLabel is where a reactance arc is numbered: at the end of it away

### `ReactanceRing(x float64) Arc, bool`

ReactanceRing is the arc of points whose impedance has that imaginary

### `ResistanceLabel(r float64) Gamma`

ResistanceLabel is where a resistance ring is numbered: where it crosses

### `ResistanceRing(r float64) Circle, bool`

ResistanceRing is the circle of points whose impedance has that real part:

### `RimDegrees(step float64; label float64) []RimMark`

RimDegrees is the angle of the reflection coefficient, round the edge: a

### `RimTicks(step float64; label float64) []RimMark`

RimTicks are the marks of the wavelengths-toward-generator scale: a half

### `RimTicksLoad(step float64; label float64) []RimMark`

RimTicksLoad is the same scale read the other way about, toward the load:

### `Schemes() []Scheme`

Schemes is every scheme the chart carries, in the order a caller should offer

### `StandingWaveAt(g Gamma; wavelengths float64) float64`

StandingWaveAt is how large the voltage stands so many wavelengths from the

### `SweepTrace(points []Z; freqHz []float64; pal Palette) Trace`

SweepTrace builds a frequency-tinted trace with direction arrows.

### `TrailTrace(points []Z; pal Palette) Trace`

TrailTrace is a sweep line through trail points, using the palette trace ink.

### `VSWRCircle(v float64) Circle, bool`

VSWRCircle is the ring of points standing that much of a reflection off the

### `ValidLoadZ(z Z) bool`

ValidLoadZ says whether a normalized impedance is a passive load the chart

### `WattsFromDBm(dBm float64) float64`

WattsFromDBm converts dBm to linear watts.

### `WavelengthsToGenerator(g Gamma) float64`

WavelengthsToGenerator is what the chart's outer scale reads at that place:

### `WavelengthsToLoad(g Gamma) float64`

WavelengthsToLoad is the same ring of numbers read the other way about,

### `ZFromForwardReflectDBm(pFwdDBm float64; pRefDBm float64; phaseRad float64; z0 float64) Z, bool`

ZFromForwardReflectDBm is the dBm form of ZFromForwardReflectWatts.

### `ZFromForwardReflectWatts(pFwd float64; pRef float64; phaseRad float64; z0 float64) Z, bool`

ZFromForwardReflectWatts builds normalized Z from forward/reflected power,

### `ZFromReflectCoeff(mag float64; phaseRad float64) Z`

ZFromReflectCoeff maps |Γ| and phase (radians, anticlockwise from +Re) to Z.

### `ZFromVSWRPhase(vswr float64; phaseRad float64) Z, bool`

ZFromVSWRPhase builds Z from VSWR and reflection phase when magnitude alone

## 类型

### `type Arc { CX, CY, R float64; From, To float64 }`

### `type Circle { CX, CY, R float64 }`

### `type Density { int }`

### `type Gamma { Re, Im float64 }`

### `type Grid { Density Density (Density picks the ladder each family is drawn with, for a caller that); Resistance []float64 (Resistance and Reactance are the values each family is drawn for, in); Reactance []float64; Admittance bool (Admittance draws the conductance and susceptance net over the); AdmittanceDensity Density; Conductance []float64 (Conductance and Susceptance are the values the second net's two families are); Susceptance []float64; Thin bool (Thin cuts the crowded ends out of every ladder the chart draws, the named) }`

### `type Labels { Rings bool (Rings writes the wavelengths toward the generator round the edge, and); RimLoad bool (RimLoad adds the second column of the same scale, the wavelengths); RimDegrees bool; Resistance bool (Resistance numbers each ring where it crosses the axis, and); Reactance bool; Conductance bool (Conductance and Susceptance number the second net's rings and arcs, in); Susceptance bool; FineGrid bool (FineGrid is the one thing in here that writes no figure: the dense net); Axis bool (Axis is the line of no reactance, drawn from the short circuit to the); Coordinates bool (Coordinates squares the disk with the other coordinate line: the places); Quality bool (Quality rings the disk with the arcs of equal Q, each through the short); StandingWave bool (StandingWave lays the voltage of the standing wave along the axis, the) }`

### `type MatchAdvice { Status MatchStatus; Message string; Load Z; Solutions []MatchSolution; Qualitative []string }`

### `type MatchElementKind { string }`

### `type MatchOptions { Topologies []MatchTopology; QDelta float64; PathSamples int }`

### `type MatchSolution { ID string; Topology MatchTopology; Title string; Steps []MatchStep; PathHint string; DesignQ float64; Waypoints []Z; Score float64 }`

### `type MatchStatus { string }`

### `type MatchStep { Kind MatchElementKind; Normalized float64; Henry float64; Farad float64; HaveHenry bool; HaveFarad bool; Label string; SmithHint string }`

### `type MatchTopology { string }`

### `type Palette { Disk s.Color (Disk is the face of the chart and Edge the rim it stops at.); Edge s.Color; Ring s.Color (Ring is the grid's own line and Axis the real axis drawn over it,); Axis s.Color; Fine s.Color (Fine is the dense net drawn under the named grid, paler than it so); Tick s.Color (Tick is the rim's scale and Text the figures that name the rings.); Text s.Color; Small s.Color; Trace s.Color (Trace is a measurement's line and Mark the point on it. Readout is); Mark s.Color; Readout s.Color; VSWR s.Color; Match s.Color (Match is the path from a pinned load to the centre along a match network,); Admittance s.Color (Admittance is the second net's line: the conductance and susceptance); Quality s.Color (Quality is the arcs of equal Q, and Wave the standing wave laid along); Wave s.Color; AdmittanceStyle Style (The three styles are how a chart tells its reference curves apart where a); VSWRStyle Style; QualityStyle Style; MatchStyle Style; RingWidth float32 (Measures, in DIPs.); EdgeWidth float32; TraceWidth float32; MarkWidth float32; TickWidth float32; FineWidth float32; AdmittanceWidth float32 (AdmittanceWidth is the second net's stroke. Left unsaid it is the impedance); TextSize float32 (TextSize numbers the rings and Small the rim's scale, whose figures); SmallSize float32; Dot float32 (Dot is how large a point's mark is across.); RimTick float32 (RimTick and RimTickMajor are how far the rim's marks reach past the); RimTickMajor float32; RimReach float32 (RimReach is how far the first column of the rim's numbers is written); RimGap float32; WaveReach float32 (WaveReach is how far the standing wave reaches off the axis, as a share) }`

### `type PictureOptions { Scheme Scheme (Scheme picks a fixed printed palette. Zero keeps the theme/default palette); LightPaper bool (LightPaper uses a white chart face and dark ink suited to print/PDF.); Scale float32 (Scale is device pixels per DIP; zero means 1.) }`

### `type Point { Z Z; Name string (Name is what the caller calls it, written beside it: the chart knows); Color s.Color (Color is the dot's own, where the caller has one to keep; left out,); VSWR bool (VSWR rings the chart through the point, which is what makes a standing) }`

### `type Props { Grid Grid; Labels Labels; Points []Point; Traces []Trace; View *View (View is the app's own memory of the chart: the reading the pointer is); Palette *Palette (Palette is the chart's look; left out, it follows the window's theme.); Label string (Label names the chart to assistive technology, in the app's language,); Rotate float64 (Rotate turns the whole chart about its centre, in degrees, clockwise as); Scale float64 (Scale is how much of the box the disk is given: one, or nothing said,); Snap Snap (Snap says what the pointer is pulled onto: the sweep it is passing over,); OnPick func( Z) (OnPick is called with the impedance the pointer let go of, or the one); ReferenceZ0 float64 (ReferenceZ0 is the system impedance in ohms. When positive it is written) }`

### `type RimMark { Angle float64; Label string }`

### `type Scheme { uint8 }`

### `type Snap { Trace bool (Trace pulls the pointer onto the sweep it is passing over, at a place on); Grid bool (Grid pulls the pointer onto the crossing of two named curves, which is) }`

### `type Style { uint8 }`

### `type Trace { Name string; Points []Z; Color s.Color; Style Style; FreqHz []float64 (FreqHz gives each point's frequency (Hz). When FreqGradient is set and); FreqGradient bool (FreqGradient tints the sweep along FreqHz.); Arrows bool (Arrows draws direction chevrons along the sweep.); ArrowEvery int (ArrowEvery is how many segments between arrows; zero means about eight per sweep.) }`

### `type Trail { Max int (Max is how many points to keep; zero means smithTrailDefaultMax.); MinGap float64 (MinGap is the least |Δz| before another sample is kept; zero uses default.); MinInterval time.Duration (MinInterval is the shortest time between samples at the same place; zero); pts []Z; at time.Time }`

### `type View { Picked Z (Picked is where the pointer or the keys last put the reading, and); Shown bool; gamma Gamma; held bool; disk disk; pal Palette (pal is the look the last frame was painted with, kept beside the disk it); keys ui.Element (keys 是这棵树自己的根元素：1.0 里 Element 不再一帧就过期，握住它就能在事件里); desc *ui.Signal[string] (desc 是无障碍读数：1.0 里改字段不会自动刷新 Description。) }`

### `type Z { R, X float64 }`

## 常量

### `DensityCoarse `

DensityCoarse keeps only the rings a hand can point at - the matched

### `DensityFine `

DensityFine is the ladder a measurement is read off, named as well as

### `DensityOff `

DensityOff draws none of the family at all. It is a ladder rather than

### `DensityStandard Density`

DensityStandard is what a printed chart names: the rings a reading is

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

SchemeAcademic is a journal figure: near-black ink for the line the paper

### `SchemeBalanced `

SchemeBalanced is the one a slide wants: hues far enough apart to be told

### `SchemeInstrument Scheme`

SchemeInstrument is the instrument's own screen: deep blue for the

### `SchemeMono `

SchemeMono is what survives a photocopier: four grays, and the hierarchy

### `StyleDashDot `

StyleDashDot is the alternate curve's own: a dash, a gap, a dot, a gap.

### `StyleDashed `

StyleDashed is the reference line's style, a dash and a gap of one length

### `StyleDotted `

StyleDotted is nothing but dots, the faintest line a chart can ask a stroke

### `StyleLongDash `

StyleLongDash is the same broken line with the dash stretched, which is how

### `StyleSolid `

StyleSolid is the whole line: the grid, and the sweep laid over it.

### `StyleUnset Style`

StyleUnset is a line nobody styled, told as the role's own default.

