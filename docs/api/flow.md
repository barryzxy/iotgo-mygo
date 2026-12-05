# flow

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `DevToolsPanel(c *ui.Context, st *EditorState; o DevToolsPanelOptions)`

DevToolsPanel is the floating inspector: viewport, selection, change log.

### `EditorControls(c *ui.Context, st *EditorState; o EditorControlsOptions)`

EditorControls is a floating strip that zooms, fits, and rolls the graph.

### `NodeEditor(c *ui.Context, label string; g *FlowGraph; o NodeEditorOptions)`

NodeEditor draws g on a pan-zoom canvas you can edit.

### `NodeSearch(c *ui.Context, st *EditorState; o NodeSearchOptions)`

NodeSearch is the Ctrl+K palette that finds a node and centers it.

### `NodeToolbar(c *ui.Context, st *EditorState; o NodeToolbarOptions; content func())`

NodeToolbar floats content above the selected node, like React Flow's

### `ZoomSelect(c *ui.Context, st *EditorState; o ZoomSelectOptions)`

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

### `DefaultPalette() []NodeTemplate`

DefaultPalette returns the ready-made templates a node editor can offer.

### `InRect(p Pt; min Pt; max Pt) bool`

InRect reports whether p lies inside the box bounds.

### `LoadJSON(data []byte) *FlowGraph, error`

LoadJSON decodes a document saved by SaveJSON into a fresh editable graph.

### `PresetDataPipeline() *FlowGraph`

PresetDataPipeline returns an extract-transform-load line whose edges carry

### `PresetDatabaseSchema() *FlowGraph`

PresetDatabaseSchema returns a foreign-key graph: two fact tables and the

### `Route(kind EdgeKind; from Pt; to Pt; steps int) []Pt`

Route returns the polyline for one edge of a kind.

### `SampleCubic(p0 Pt; c1 Pt; c2 Pt; p1 Pt; n int) []Pt`

SampleCubic flattens a cubic curve into n plus one points.

## 类型

### `type Camera { Pan Pt (Pan is the screen-space translation.); Zoom float64 (Zoom is the scale factor; one is natural size.) }`

### `type DevToolsPanelOptions { Graph *FlowGraph (Graph supplies node counts for the summary line.); Show *bool (Show gates the panel; its × button clears the flag.); Change func() (Change runs when the panel closes.) }`

### `type EdgeKind { int }`

### `type EditorChange { Kind string (Kind is the action: "add", "link", "move", "undo"...); Target string (Target names the node or edge the action touched.); Detail string (Detail carries a short human-readable tail.) }`

### `type EditorControlsOptions { Graph *FlowGraph (Graph lets undo, redo, and fit roll this graph; nil hides them.); ZoomStep float64 (ZoomStep scales one click, as React Flow's default 1.2.); Change func() (Change runs after any button lands its camera move.) }`

### `type EditorState { editState }`

### `type FlowEdge { From, To string; Label string; Color ui.Color; SourcePort string; TargetPort string; Animated bool }`

### `type FlowGraph { Nodes []FlowNode; Edges []FlowEdge; hist *History[flowSnapshot] }`

### `type FlowNode { ID string (ID is stable and unique; ports link by it.); Label string (Label is the text drawn in the box.); X, Y, W, H float64 (X, Y are the world top-left; W, H the size.); In, Out bool (In and Out give the node an input, output port.); Status theme.Status (Status is the node's live state; Neutral draws no indicator.); Busy bool (Busy marks Status as still running, so its dot gets a ring.); Ports []Port (Ports, when set, replaces the In/Out handles with named sockets on); Variant NodeVariant (Variant sets the node's visual role; Base is the ordinary box.); Subtitle string (Subtitle is a dimmer second line drawn under the label.); Accent ui.Color (Accent tints the node's fill; its zero value inherits the surface.); Fields []NodeField (Fields are optional label/value rows packed under the label.) }`

### `type GridKind { int }`

### `type History { past []T; future []T; limit int }`

### `type LayoutBox { ID string (ID keys the node so edges can reference it and callers map back.); W, H float64 (W, H are the box size, used to stack ranks without overlap.) }`

### `type LayoutDir { int }`

### `type NodeEditorOptions { Height float32 (Height caps the view; zero lets it fill the parent.); EdgeKind EdgeKind (EdgeKind routes the links; straight by default.); Background ui.Color (Background is the canvas color; zero uses the surface.); Grid GridKind (Grid paints a lattice under the nodes; GridNone leaves it plain.); Change func() (Change runs on the UI thread after an edit lands.); Controls func(c *ui.Context, st *EditorState) (Controls builds floating panels over the canvas, as React Flow's) }`

### `type NodeField { Label string; Value string }`

### `type NodeSearchOptions { Graph *FlowGraph (Graph supplies the nodes the query filters.); Show *bool (Show gates the palette; the × button and a pick clear it.); Limit int (Limit caps the result rows; zero means eight.); Change func() (Change runs after a node is picked.) }`

### `type NodeTemplate { Kind string (Kind is the stable id behind the spawned node's prefix.); Title string (Title is the box label and palette row text.); Subtitle string (Subtitle is the dimmer second line.); Badge string (Badge is a short tag drawn at the row's right edge.); Accent ui.Color (Accent tints both the palette bar and the node fill.); Status theme.Status (Status seeds the node's live indicator.); Variant NodeVariant (Variant sets the node's visual role.); In, Out bool (In and Out give the spawned node legacy handles when Ports is empty.); Ports []Port (Ports, when set, replaces the handles with named sockets.); Fields []NodeField (Fields are starter label/value rows packed under the label.) }`

### `type NodeToolbarOptions { Graph *FlowGraph (Graph locates the node the editor currently selects.); Gap float32 (Gap is the DIPs between node top and toolbar bottom edge.) }`

### `type NodeVariant { int }`

### `type Port { ID string (ID is unique within the node and referenced by FlowEdge ends.); Kind PortKind (Kind marks the socket as an input or an output.); Side PortSide (Side is the node edge the socket sits on.) }`

### `type PortKind { int }`

### `type PortSide { int }`

### `type Pt { X, Y float64 }`

### `type ZoomSelectOptions { Graph *FlowGraph (Graph powers the Best Fit entry; without it the entry is dropped.); Open *bool (Open gates the popup; the host flips it from its trigger button.); Change func() (Change runs after a level lands on the camera.) }`

## 常量

### `EdgeBezier `

### `EdgeStep `

### `EdgeStraight EdgeKind`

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

### `SideBottom `

### `SideLeft PortSide`

### `SideRight `

### `SideTop `

