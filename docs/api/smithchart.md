# smithchart

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Chart(c *ui.Context, props Props)`

Chart shows a Smith chart as a native component: one call in the app's own

## 函数

### `AllLabels() Labels`

AllLabels is the chart with everything it can write written, which is what

### `At(angle float64; magnitude float64) Gamma`

At is the place on the chart a reflection coefficient of that size at that

### `DefaultPalette(t *ui.Theme) Palette`

DefaultPalette takes the theme's colors and adds what a theme has no word

### `DefaultQ() []float64`

DefaultQ is the set of qualities a chart asked for none draws: the ones a

### `DefaultReactance() []float64`

### `DefaultResistance() []float64`

DefaultResistance and DefaultReactance are the rings a chart whose caller

### `FineReactance() []float64`

FineReactance is the same ladder for the arcs, one for each side of the axis.

### `FineResistance() []float64`

FineResistance is the resistance ladder the dense net is drawn for: hundredths

### `FormatGamma(g Gamma) string`

FormatGamma writes a reflection coefficient as the second line of a

### `FormatZ(z Z) string`

FormatZ writes an impedance as a chart's figure has it, with the

### `FromZ(z Z) Gamma`

FromZ is the reflection coefficient of an impedance: (z − 1) / (z + 1).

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

### `StandingWaveAt(g Gamma; wavelengths float64) float64`

StandingWaveAt is how large the voltage stands so many wavelengths from the

### `VSWRCircle(v float64) Circle, bool`

VSWRCircle is the ring of points standing that much of a reflection off the

### `WavelengthsToGenerator(g Gamma) float64`

WavelengthsToGenerator is what the chart's outer scale reads at that place:

### `WavelengthsToLoad(g Gamma) float64`

WavelengthsToLoad is the same ring of numbers read the other way about,

## 类型

### `type Arc { CX, CY, R float64; From, To float64 }`

### `type Circle { CX, CY, R float64 }`

### `type Density { int }`

### `type Gamma { Re, Im float64 }`

### `type Grid { Density Density (Density picks the ladder each family is drawn with, for a caller that); Resistance []float64 (Resistance and Reactance are the values each family is drawn for, in); Reactance []float64; Admittance bool (Admittance draws the conductance and susceptance net over the); AdmittanceDensity Density; Conductance []float64 (Conductance and Susceptance are the values the second net's two families are); Susceptance []float64; Thin bool (Thin cuts the crowded ends out of every ladder the chart draws, the named) }`

### `type Labels { Rings bool (Rings writes the wavelengths toward the generator round the edge, and); RimLoad bool (RimLoad adds the second column of the same scale, the wavelengths); RimDegrees bool; Resistance bool (Resistance numbers each ring where it crosses the axis, and); Reactance bool; Conductance bool (Conductance and Susceptance number the second net's rings and arcs, in); Susceptance bool; FineGrid bool (FineGrid is the one thing in here that writes no figure: the dense net); Axis bool (Axis is the line of no reactance, drawn from the short circuit to the); Coordinates bool (Coordinates squares the disk with the other coordinate line: the places); Quality bool (Quality rings the disk with the arcs of equal Q, each through the short); StandingWave bool (StandingWave lays the voltage of the standing wave along the axis, the) }`

### `type Palette { Disk ui.Color (Disk is the face of the chart and Edge the rim it stops at.); Edge ui.Color; Ring ui.Color (Ring is the grid's own line and Axis the real axis drawn over it,); Axis ui.Color; Fine ui.Color (Fine is the dense net drawn under the named grid, paler than it so); Tick ui.Color (Tick is the rim's scale and Text the figures that name the rings.); Text ui.Color; Small ui.Color; Trace ui.Color (Trace is a measurement's line and Mark the point on it. Readout is); Mark ui.Color; Readout ui.Color; VSWR ui.Color; Admittance ui.Color (Admittance is the second net's line: the conductance and susceptance); Quality ui.Color (Quality is the arcs of equal Q, and Wave the standing wave laid along); Wave ui.Color; RingWidth float32 (Measures, in DIPs.); EdgeWidth float32; TraceWidth float32; MarkWidth float32; TickWidth float32; FineWidth float32; TextSize float32 (TextSize numbers the rings and Small the rim's scale, whose figures); SmallSize float32; Dot float32 (Dot is how large a point's mark is across.); RimTick float32 (RimTick and RimTickMajor are how far the rim's marks reach past the); RimTickMajor float32; RimReach float32 (RimReach is how far the first column of the rim's numbers is written); RimGap float32; WaveReach float32 (WaveReach is how far the standing wave reaches off the axis, as a share) }`

### `type Point { Z Z; Name string (Name is what the caller calls it, written beside it: the chart knows); Color ui.Color (Color is the dot's own, where the caller has one to keep; left out,); VSWR bool (VSWR rings the chart through the point, which is what makes a standing) }`

### `type Props { Grid Grid; Labels Labels; Points []Point; Traces []Trace; View *View (View is the app's own memory of the chart: the reading the pointer is); Palette *Palette (Palette is the chart's look; left out, it follows the window's theme.); Label string (Label names the chart to assistive technology, in the app's language,); Rotate float64 (Rotate turns the whole chart about its centre, in degrees, clockwise as); Scale float64 (Scale is how much of the box the disk is given: one, or nothing said,); Snap Snap (Snap says what the pointer is pulled onto: the sweep it is passing over,); OnPick func( Z) (OnPick is called with the impedance the pointer let go of, or the one) }`

### `type RimMark { Angle float64; Label string }`

### `type Snap { Trace bool (Trace pulls the pointer onto the sweep it is passing over, at a place on); Grid bool (Grid pulls the pointer onto the crossing of two named curves, which is) }`

### `type Trace { Name string; Points []Z; Color ui.Color }`

### `type View { Picked Z (Picked is where the pointer or the keys last put the reading, and); Shown bool; gamma Gamma; held bool; disk disk; pal Palette (pal is the look the last frame was painted with, kept beside the disk it); keys ui.Handle }`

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

