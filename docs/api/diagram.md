# diagram

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Mermaid(c *ui.Context, source string; o MermaidOptions)`

Mermaid draws Mermaid source in theme colors, shrunk to fit.

### `NodeEditor(c *ui.Context, label string; g *FlowGraph; o NodeEditorOptions)`

NodeEditor draws g on a pan-zoom canvas you can edit.

## 类型

### `type FlowEdge { From, To string }`

### `type FlowGraph { Nodes []FlowNode; Edges []FlowEdge; hist *fl.History[flowSnapshot] }`

### `type FlowNode { ID string (ID is stable and unique; ports link by it.); Label string (Label is the text drawn in the box.); X, Y, W, H float64 (X, Y are the world top-left; W, H the size.); In, Out bool (In and Out give the node an input, output port.) }`

### `type MermaidOptions { Label string (Label names the diagram; empty takes the source's title.); Failed string (Failed heads the error box; empty is English.) }`

### `type NodeEditorOptions { Height float32 (Height caps the view; zero lets it fill the parent.); EdgeKind fl.EdgeKind (EdgeKind routes the links; straight by default.); Background ui.Color (Background is the canvas color; zero uses the surface.); Change func() (Change runs on the UI thread after an edit lands.) }`

