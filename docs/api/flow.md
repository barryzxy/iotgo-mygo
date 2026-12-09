# flow

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `DevToolsPanel(st *EditorState; o DevToolsPanelOptions) ui.Element`

DevToolsPanel is the floating inspector: viewport, selection, change log.

### `Diagram(props DiagramProps) ui.Element`

Diagram shows a screen as a native component: one call in the app's own

### `EditorControls(st *EditorState; o EditorControlsOptions) ui.Element`

EditorControls is a floating strip that zooms, fits, and rolls the graph.

### `NodeEditor(label string; g *FlowGraph; o NodeEditorOptions) ui.Element`

NodeEditor draws g on a pan-zoom canvas you can edit.

### `NodeSearch(st *EditorState; o NodeSearchOptions) ui.Element`

NodeSearch is the Ctrl+K palette that finds a node and centers it.

### `NodeToolbar(st *EditorState; o NodeToolbarOptions; content func()) ui.Element`

NodeToolbar floats content above the selected node, like React Flow's

### `ZoomSelect(st *EditorState; o ZoomSelectOptions) ui.Element`

ZoomSelect is the dropdown that pins the camera to a chosen scale.

## 函数

### `AutoLayout(dir LayoutDir; boxes []LayoutBox; edges [][2]string; rankGap float64; nodeGap float64) map[string]Pt`

AutoLayout ranks boxes topologically, then orders each rank by barycenter

### `Bezier(from Pt; to Pt) Pt, Pt`

Bezier returns control points for a horizontal cubic edge.

### `CubicAt(p0 Pt; c1 Pt; c2 Pt; p1 Pt; t float64) Pt`

CubicAt evaluates a cubic curve at t within [0,1].

### `Default() Camera`

Default returns a camera at natural scale.

### `DefaultLabels() Labels`

DefaultLabels are the English words a screen falls back on when the app

### `DefaultPalette(t *ui.Theme) Palette`

DefaultPalette takes the theme's colors and adds what a theme has no word

### `InRect(p Pt; min Pt; max Pt) bool`

InRect reports whether p lies inside the box bounds.

### `LoadDoc(data []byte) *Doc, error`

LoadDoc reads a screen out of the JSON its file holds. What it returns has

### `LoadJSON(data []byte) *FlowGraph, error`

LoadJSON decodes a document saved by SaveJSON into a fresh editable graph.

### `New(name string; width float32; height float32) *Builder`

New starts a screen of the given size in the screen's own units. The size

### `NodeTemplates() []NodeTemplate`

NodeTemplates returns the ready-made templates a node editor can offer.

### `PointAt(x float32; y float32) Port`

PointAt is a port at a place on the canvas rather than on a node.

### `PresetDataPipeline() *FlowGraph`

PresetDataPipeline returns an extract-transform-load line whose edges carry

### `PresetDatabaseSchema() *FlowGraph`

PresetDatabaseSchema returns a foreign-key graph: two fact tables and the

### `Route(kind EdgeKind; from Pt; to Pt; steps int) []Pt`

Route returns the polyline for one edge of a kind.

### `SampleCubic(p0 Pt; c1 Pt; c2 Pt; p1 Pt; n int) []Pt`

SampleCubic flattens a cubic curve into n plus one points.

## 类型

### `type ArrowMode { int }`

### `type Box { X float32; Y float32; W float32; H float32 }`

### `type Builder { doc *Doc; nIdx int; lIdx int; first error }`

### `type Camera { Pan Pt (Pan is the screen-space translation.); Zoom float64 (Zoom is the scale factor; one is natural size.) }`

### `type DevToolsPanelOptions { Graph *FlowGraph (Graph supplies node counts for the summary line.); Show *ui.Signal[bool] (Show gates the panel; its × button clears the flag.); Change func() (Change runs when the panel closes.) }`

### `type DiagramProps { Doc *Doc (Doc is the screen. A nil one shows an empty canvas rather than); Palette *Palette (Palette is the screen's colors and measures; nil takes the theme's.); Resolver Resolver (Resolver answers for a tag as the screen builds. Values is what the); Values Snapshot; View *View (View is where the zoom, the pan and the choice live. The app keeps); Options ViewOptions (Options is what the operator may do to the screen.); OnNodeClick func( NodeRef) (OnNodeClick takes the node the pointer chose, and OnNodeHover the); OnNodeHover func( NodeRef,  bool); OnLinkClick func( LinkRef) (OnLinkClick takes the pipe the pointer chose, where the pipes are); Tooltip func( Node) string (Tooltip is what a node says about itself when the pointer waits on); Labels Labels (Labels are the words the screen itself reads out: the states, the); Change func() (Change runs after the screen moved of its own accord, which today) }`

### `type Doc { Name string (Name titles the screen, for its accessibility description.); Width float32 (Width and Height are the screen's units, the box a view fits itself); Height float32; Background string (Background is the canvas color; empty follows the palette.); Nodes []Node; Links []Link; hist *History[[]byte] (hist remembers the states an editor passed through on the way here. It) }`

### `type EdgeKind { int }`

### `type EditorChange { Kind string (Kind is the action: "add", "link", "move", "undo"...); Target string (Target names the node or edge the action touched.); Detail string (Detail carries a short human-readable tail.) }`

### `type EditorControlsOptions { Graph *FlowGraph (Graph lets undo, redo, and fit roll this graph; nil hides them.); Labels Labels (Labels are the words the squares name themselves with, for a screen); ZoomStep float64 (ZoomStep scales one click, as React Flow's default 1.2.); Change func() (Change runs after any button lands its camera move.) }`

### `type EditorState { editState }`

### `type Finding { Kind FindingKind; Nodes []string (Nodes are the node IDs involved, and Link what joins them, empty for); Link string; Delta float32 (Delta is how far off it is, in the screen's units: for a slant the) }`

### `type FindingKind { int }`

### `type FlowEdge { From, To string; Label string; Color style.Color; SourcePort string; TargetPort string; Animated bool }`

### `type FlowGraph { Nodes []FlowNode; Edges []FlowEdge; hist *History[flowSnapshot] }`

### `type FlowKind { int }`

### `type FlowNode { ID string (ID is stable and unique; ports link by it.); Label string (Label is the text drawn in the box.); X, Y, W, H float64 (X, Y are the world top-left; W, H the size.); In, Out bool (In and Out give the node an input, output port.); Status theme.Status (Status is the node's live state; Neutral draws no indicator.); Busy bool (Busy marks Status as still running, so its dot gets a ring.); Ports []Socket (Ports, when set, replaces the In/Out handles with named sockets on); Variant NodeVariant (Variant sets the node's visual role; Base is the ordinary box.); Subtitle string (Subtitle is a dimmer second line drawn under the label.); Accent style.Color (Accent tints the node's fill; its zero value inherits the surface.); Fields []NodeField (Fields are optional label/value rows packed under the label.) }`

### `type GridKind { int }`

### `type History { past []T; future []T; limit int }`

### `type Labels { Off string (Off, Running, Warning, Alarm and Fault name what a tag says a part); Running string; Warning string; Alarm string; Fault string; NoData string; Forced string; Masked string; ZoomIn string; ZoomOut string; Fit string; Undo string; Redo string; Minimap string (Minimap is the overview floated beside the canvas, named for what it) }`

### `type LayoutBox { ID string (ID keys the node so edges can reference it and callers map back.); W, H float64 (W, H are the box size, used to stack ranks without overlap.) }`

### `type LayoutDir { int }`

### `type Link { ID string (ID is optional; it names the link for nothing but a screen's own); From Port; To Port; Via []Point (Via are places the link runs through, in the screen's units; given); Route RouteKind; Flow FlowKind; Tag string (Tag is what says whether the link is live; empty means live); Style LinkStyle }`

### `type LinkRef { Link Link; At Point }`

### `type LinkStyle { Color string; Live string; Width float32; Dash []float32; Arrows ArrowMode }`

### `type Node { ID string (ID names the node, unique in the Doc: it is the element's key and); Shape ShapeKind (Shape is its outline; SVG and SVGBox matter only for ShapePath.); SVG string (SVG is path data, as an SVG's d attribute, for ShapePath.); SVGBox Box (SVGBox is the range that data is drawn in, which the view maps onto); Box Box; Title string (Title is the component's name. It may hold newlines, as a narrow); TitleSize float32 (TitleSize is its text size in the screen's units; zero uses the); Rows []Row (Rows are the labels and states listed inside it.); RowLayout RowLayout (RowLayout is how those rows sit.); Tag string (Tag is where the node's own state comes from; a row with no tag of); Style Style; Hidden bool (Hidden leaves out the node, its rows and every link at it.) }`

### `type NodeEditorOptions { Height float32 (Height caps the view; zero lets it fill the parent.); EdgeKind EdgeKind (EdgeKind routes the links; straight by default.); Background s.Color (Background is the canvas color; zero uses the surface.); Grid GridKind (Grid paints a lattice under the nodes; GridNone leaves it plain.); Change func() (Change runs on the UI thread after an edit lands.); Controls func(st *EditorState) (Controls builds floating panels over the canvas, as React Flow's) }`

### `type NodeField { Label string; Value string }`

### `type NodeRef { ID string; Title string; Shape ShapeKind; Box Box; Tag string }`

### `type NodeSearchOptions { Graph *FlowGraph (Graph supplies the nodes the query filters.); Show *ui.Signal[bool] (Show gates the palette; the × button and a pick clear it.); Limit int (Limit caps the result rows; zero means eight.); Change func() (Change runs after a node is picked.) }`

### `type NodeTemplate { Kind string (Kind is the stable id behind the spawned node's prefix.); Title string (Title is the box label and palette row text.); Subtitle string (Subtitle is the dimmer second line.); Badge string (Badge is a short tag drawn at the row's right edge.); Accent s.Color (Accent tints both the palette bar and the node fill.); Status theme.Status (Status seeds the node's live indicator.); Variant NodeVariant (Variant sets the node's visual role.); In, Out bool (In and Out give the spawned node legacy handles when Ports is empty.); Ports []Socket (Ports, when set, replaces the handles with named sockets.); Fields []NodeField (Fields are starter label/value rows packed under the label.) }`

### `type NodeToolbarOptions { Graph *FlowGraph (Graph locates the node the editor currently selects.); Gap float32 (Gap is the DIPs between node top and toolbar bottom edge.) }`

### `type NodeVariant { int }`

### `type Palette { Canvas style.Color (Canvas is behind the whole screen, NodeFill the face of a node and); NodeFill style.Color; NodeBorder style.Color; Pipe style.Color (Pipe is a dead line, PipeLive one that carries, PipeAlarm one whose); PipeLive style.Color; PipeAlarm style.Color; Flow style.Color; Grid style.Color (Grid tiles the canvas when it is not transparent.); Text style.Color; TextMuted style.Color; Accent style.Color; StateOn style.Color (The state colors, for dots and for a node whose tag says that much.); StateOff style.Color; StateWarn style.Color; StateAlarm style.Color; StateFault style.Color; StateUnknown style.Color; DotBorder style.Color (DotBorder outlines a state dot, so a dark dot shows on a dark face.); NodeRadius float32 (Measures, in the screen's units.); BorderWidth float32; PipeWidth float32; TitleSize float32; RowSize float32; DotSize float32; Stub float32 (Stub is how far a pipe leaves its port before it turns.); Corner float32 (Corner is the largest radius a pipe's bend takes.); Arrow float32 (Arrow is the length of an arrowhead.); PortSize float32 (PortSize is the side of the square drawn over a pipe's end when the); GridStep float32 (GridStep and GridLine are the spacing and the weight of a canvas's); GridLine float32 }`

### `type Point { X float32; Y float32 }`

### `type Port { Node string (Node is a node's ID, and Side where on it the link starts.); Side Side; At *Point (At is a place on the canvas, for a) }`

### `type PortKind { int }`

### `type PortSide { Side }`

### `type Pt { X, Y float64 }`

### `type Resolver { func(tag string) (Value, bool) }`

### `type RouteKind { int }`

### `type Row { Label string; Tag string (Tag is where its value comes from; empty falls back to the node's.); Kind RowKind; Unit string; Format string (Format is a float verb for a RowValue, such as "%.1f".); Trend []float64 (Trend is the shape a RowTrend's number has been making, oldest first.); Style Style }`

### `type RowKind { int }`

### `type RowLayout { int }`

### `type ShapeKind { int }`

### `type Side { int }`

### `type Snapshot { map[string]Value }`

### `type Socket { ID string (ID is unique within the node and referenced by FlowEdge ends.); Kind PortKind (Kind marks the socket as an input or an output.); Side PortSide (Side is the node edge the socket sits on.) }`

### `type State { int }`

### `type Style { Fill string; Border string; Text string; Radius float32; BorderWidth float32 }`

### `type Value { State State; Number float64; Text string; Valid bool; Quality uint8 (Quality is how much of this value to believe, of the numbers above.); Updated time.Time (Updated is when the source last said this; a value older than the) }`

### `type View { Zoom float32 (Zoom is how many window DIPs one unit of the screen is drawn at. Zero); Scroll *ui.ScrollState (Scroll is where the canvas is scrolled. The scroll container writes); Selected string (Selected is the node the operator chose and Hovered the one the); Hovered string; fit, at float32 (fit is the factor that shows the whole screen at the size the canvas); want, easeFrom float32 (want is the factor the operator asked for, and easeFrom the one the); easeStart time.Time; reveal string (reveal is the node asked to come into view, and reveals the number of); reveals int; pan *Point (pan is a drag in progress: where the pointer took hold of the canvas,); panStart Point; press *Point (press is where the canvas took hold of the pointer, in its own DIPs,); look bool (look is the overview being held: its moves follow the pointer instead); keys ui.Element (keys is the screen's own element, which is what the zoom and the fit); moved *ui.Signal[int] (moved counts what the screen did of its own accord. A 1.0 view is made); loop *ui.FrameLoop (loop is the frames a zoom still on its way asks for, and nil); pending bool (pending says an ask is waiting for the frames to show, which is what) }`

### `type ViewOptions { EnableZoom bool (EnableZoom adds the buttons that make the screen larger or smaller.); EnablePan bool (EnablePan lets the pointer drag the screen around, and leaves the); ShowFitButton bool (ShowFitButton adds the button that draws the whole screen at once.); EnableHistory bool (EnableHistory adds the two ways to roll the screen back and forth, the); EnableMinimap bool (EnableMinimap floats the whole screen at the canvas's far corner from); ShowPorts bool (ShowPorts squares the two ends of every pipe, so a screen being laid); MinZoom float32 (MinZoom and MaxZoom bound the zoom, and ZoomStep is how much a press); MaxZoom float32; ZoomStep float32; StaleAfter time.Duration (StaleAfter is how old a value may be before the screen shows it as) }`

### `type ZoomSelectOptions { Graph *FlowGraph (Graph powers the Best Fit entry; without it the entry is dropped.); Open *ui.Signal[bool] (Open gates the popup; the host flips it from its trigger button.); Change func() (Change runs after a level lands on the camera.) }`

## 常量

### `ArrowAlways `

ArrowAlways draws one at To whatever the flow.

### `ArrowAuto ArrowMode`

ArrowAuto draws one at To when the link flows: the zero value.

### `ArrowBoth `

ArrowBoth draws them at both ends.

### `ArrowNever `

ArrowNever draws none.

### `DefaultHistory `

### `DocSchemaVersion `

### `EdgeBezier `

### `EdgeStep `

### `EdgeStraight EdgeKind`

### `FindingOverlap `

FindingOverlap is two nodes drawn partly on top of each other.

### `FindingSlantHoriz FindingKind`

FindingSlantHoriz is a pipe between two side ports whose stages are

### `FindingSlantVert `

FindingSlantVert is a lead between two top or bottom ports whose

### `FlowBackward `

FlowBackward runs them the other way.

### `FlowForward `

FlowForward runs dashes from From to To.

### `FlowGlow `

FlowGlow runs a bright head with a fading tail along the pipe, the

### `FlowNone FlowKind`

FlowNone leaves the link a still pipe: the zero value.

### `FlowPulse `

FlowPulse sends one dash back and forth, as a check or an interlock

### `GridCross `

### `GridDots `

### `GridLines `

### `GridNone GridKind`

### `LayoutLR LayoutDir`

LayoutLR advances ranks left to right; the default.

### `LayoutTB `

LayoutTB advances ranks top to bottom.

### `NodeAnnotation `

### `NodeBase NodeVariant`

### `NodeGroup `

### `PortInput PortKind`

### `PortOutput `

### `QualityBad `

### `QualityForced `

### `QualityGood uint8`

### `QualityMasked `

### `QualityUncertain `

### `RouteOrthogonal `

RouteOrthogonal runs along the axes with rounded corners, for a pipe

### `RouteStraight RouteKind`

RouteStraight joins the two ports as the crow flies: the zero value,

### `RowBracket `

RowBracket sets them side by side under a branch line, each taking an

### `RowGrid `

RowGrid spreads them over as many columns as fit, as the "external,

### `RowIndicator RowKind`

RowIndicator is a label with a state dot: the zero value.

### `RowStack RowLayout`

RowStack puts one row under the next, the label at the start and its

### `RowText `

RowText is a label with a text value, or the label alone.

### `RowTrend `

RowTrend is a RowValue with the recent shape of its number drawn

### `RowValue `

RowValue is a label with a number, by the row's Format and Unit.

### `ShapeCircle `

ShapeCircle is an ellipse filling the box.

### `ShapeDiamond `

ShapeDiamond is a rhombus, for switches and decisions.

### `ShapeGroup `

ShapeGroup is a light frame around sub-items, with its title on top.

### `ShapePath `

ShapePath draws SVG path data, for symbols no primitive covers: an

### `ShapeRect ShapeKind`

ShapeRect is a plain rectangle: the zero value, so a node that says

### `ShapeRectRound `

ShapeRectRound is a rectangle with the palette's corner radius.

### `ShapeTrapezoid `

ShapeTrapezoid is narrow at the right, as a filter or a horn.

### `ShapeTriangle `

ShapeTriangle points right, as an amplifier stage.

### `ShapeTriangleUp `

ShapeTriangleUp points up.

### `SideBottom `

### `SideCenter `

SideCenter is the middle, for a lead that comes out of nowhere.

### `SideLeft Side`

### `SideRight `

### `SideTop `

### `StateAlarm `

StateAlarm is a condition the operator must act on.

### `StateFault `

StateFault is something broken: a blown stage, a bad conversion.

### `StateOff `

StateOff is de-energised, idle: dim.

### `StateOn `

StateOn is running as it should.

### `StateUnknown State`

StateUnknown is no value, or one too old to trust: drawn grey.

### `StateWarn `

StateWarn is running outside its comfortable range.

