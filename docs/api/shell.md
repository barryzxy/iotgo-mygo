# shell

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `CaptionRoom(c *ui.Context, )`

CaptionRoom is the band at the header's end the shell keeps for its own

### `Header(c *ui.Context, )`

Header is the floating header's height in DIPs for this frame, clearing

## 函数

### `Gutter() float32`

Gutter is the shell's one left inset: the room a page leaves between itself

### `NewSidebar(o SidebarOptions) *Frame`

NewSidebar opens a window with the given sidebar and installs the page.

### `NewWindow(o WindowOptions) *Frame`

NewWindow opens a plain window. It hides the standard title bar, keeps the

## 类型

### `type Frame { window *mygo.Window; host host; options SidebarOptions; leading func( *ui.Context) (leading, actions and behind belong to a plain window's header.); actions func( *ui.Context); behind bool; page func( *ui.Context); open bool; width float32 }`

### `type SidebarOptions { Title string (Title names the window. Nil ContentTitle shows it in the header.); Hidden bool (Hidden creates the window unseen, so handlers can be installed first.); Width, Height, MinWidth, MinHeight int (Dimensions are outer DIPs. Zero falls back to 1180x780 over an 880x580 floor.); StateKey string (StateKey has MyGo remember the window's bounds. Use one key per window kind.); Side func( *ui.Context) (Side builds the sidebar's body, which owns its top inset: use Header(c).); SideHeader func( *ui.Context) (SideHeader builds the sidebar's head, inside the floating header.); SideToolbar func( *ui.Context) (SideToolbar builds a fixed bar under Side.); Content func( *ui.Context) (Content builds the main page.); ContentTitle func( *ui.Context) (ContentTitle builds the header's leading area over Content.); ContentGutter int (ContentGutter is the left inset the pages pad their content by. The header); SideWidth, SideMinWidth, SideMaxWidth int (SideWidth is the opened width; SideMinWidth and SideMaxWidth bound drags.); SideRailWidth int (SideRailWidth is the width a folded sidebar keeps; zero hides it whole.); ShowToggle bool (ShowToggle adds the shell's own fold button at the header's start.); ToggleLabel string (ToggleLabel names that button for the accessibility tree; English when empty.); SideResized func(width float32) (SideResized reports the width a drag, key or double click left behind.); Toasts feedback.ToasterOptions (Toasts places the window's toast stack.); Theme func( *ui.Context) *ui.Theme (Theme returns this frame's theme and runs every frame, before anything is) }`

### `type WindowOptions { Title string (Title names the window and shows in the header until the window is renamed.); Hidden bool (Hidden creates the window unseen, so handlers can be installed first.); Width, Height, MinWidth, MinHeight int (Dimensions are outer DIPs. Zero falls back to 760x560 over a 360x300 floor.); StateKey string (StateKey has MyGo remember the window's bounds. Use one key per window kind.); Content func( *ui.Context) (Content builds the page, inset below the header by default.); ContentBehindHeader bool (ContentBehindHeader runs Content to the window's top, under the header.); HeaderLeading func( *ui.Context) (HeaderLeading replaces the header's title, e.g. with tabs or a breadcrumb.); HeaderActions func( *ui.Context) (HeaderActions builds trailing controls before the caption buttons.); Toasts feedback.ToasterOptions (Toasts places the window's toast stack.); Theme func( *ui.Context) *ui.Theme (Theme returns this frame's theme and runs every frame, before anything is) }`

