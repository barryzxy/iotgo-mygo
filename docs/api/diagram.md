# diagram

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `DevToolsPanel(c *ui.Context, st *EditorState; o DevToolsPanelOptions)`

DevToolsPanel is the floating inspector: viewport, selection, change log.

### `EditorControls(c *ui.Context, st *EditorState; o EditorControlsOptions)`

EditorControls is a floating strip that zooms, fits, and rolls the graph.

### `Mermaid(c *ui.Context, source string; o MermaidOptions)`

Mermaid draws Mermaid source in theme colors, shrunk to fit.

### `NodeEditor(c *ui.Context, label string; g *FlowGraph; o NodeEditorOptions)`

NodeEditor draws g on a pan-zoom canvas you can edit.

### `NodeSearch(c *ui.Context, st *EditorState; o NodeSearchOptions)`

NodeSearch is the Ctrl+K palette that finds a node and centers it.

### `NodeToolbar(c *ui.Context, st *EditorState; o NodeToolbarOptions; content func())`

NodeToolbar floats content above the selected node, like React Flow's

### `ZoomSelect(c *ui.Context, st *EditorState; o ZoomSelectOptions)`

ZoomSelect is the dropdown that pins the camera to a chosen scale.

## 类型

### `type DevToolsPanelOptions { Graph *FlowGraph (Graph supplies node counts for the summary line.); Show *bool (Show gates the panel; its × button clears the flag.); Change func() (Change runs when the panel closes.) }`

### `type EditorChange { Kind string (Kind is the action: "add", "link", "move", "undo"...); Target string (Target names the node or edge the action touched.); Detail string (Detail carries a short human-readable tail.) }`

### `type EditorControlsOptions { Graph *FlowGraph (Graph lets undo, redo, and fit roll this graph; nil hides them.); ZoomStep float64 (ZoomStep scales one click, as React Flow's default 1.2.); Change func() (Change runs after any button lands its camera move.) }`

### `type EditorState { editState }`

### `type FlowEdge { From, To string; Label string }`

### `type FlowGraph { Nodes []FlowNode; Edges []FlowEdge; hist *fl.History[flowSnapshot] }`

### `type FlowNode { ID string (ID is stable and unique; ports link by it.); Label string (Label is the text drawn in the box.); X, Y, W, H float64 (X, Y are the world top-left; W, H the size.); In, Out bool (In and Out give the node an input, output port.) }`

### `type MermaidOptions { Label string (Label names the diagram; empty takes the source's title.); Failed string (Failed heads the error box; empty is English.) }`

### `type NodeEditorOptions { Height float32 (Height caps the view; zero lets it fill the parent.); EdgeKind fl.EdgeKind (EdgeKind routes the links; straight by default.); Background ui.Color (Background is the canvas color; zero uses the surface.); Change func() (Change runs on the UI thread after an edit lands.); Controls func(c *ui.Context, st *EditorState) (Controls builds floating panels over the canvas, as React Flow's) }`

### `type NodeSearchOptions { Graph *FlowGraph (Graph supplies the nodes the query filters.); Show *bool (Show gates the palette; the × button and a pick clear it.); Limit int (Limit caps the result rows; zero means eight.); Change func() (Change runs after a node is picked.) }`

### `type NodeToolbarOptions { Graph *FlowGraph (Graph locates the node the editor currently selects.); Gap float32 (Gap is the DIPs between node top and toolbar bottom edge.) }`

### `type ZoomSelectOptions { Graph *FlowGraph (Graph powers the Best Fit entry; without it the entry is dropped.); Open *bool (Open gates the popup; the host flips it from its trigger button.); Change func() (Change runs after a level lands on the camera.) }`

