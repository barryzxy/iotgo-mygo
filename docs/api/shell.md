# shell

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 函数

### `CaptionRoom() float32`

CaptionRoom is the band at the header's end the shell keeps for its own

### `Gutter() float32`

Gutter is the shell's one left inset: the room a page leaves between itself

### `Header() float32`

Header is the floating header's height in DIPs for this frame, clearing

### `NewSidebar(o SidebarOptions) *Frame`

NewSidebar opens a window with the given sidebar and installs the page.

### `NewWindow(o WindowOptions) *Frame`

NewWindow opens a plain window. It hides the standard title bar, keeps the

## 类型

### `type Frame { window *mygo.Window; host host; options SidebarOptions; leading func() (leading belongs to a plain window's header. actions is the header's trailing); actions func(); behind bool; pageFn func() (覆盖页是一个闭包，Go 比不了它，装不进 Signal：闭包留在字段里，); pageGen *ui.Signal[int]; pageOn *ui.Signal[bool]; open *ui.Signal[bool] (1.0 的视图只装配一轮，靠 Invalidate 重跑是旧写法：状态一律进信号，); maximized *ui.Signal[bool]; width *ui.Signal[float32]; title *ui.Signal[string]; toastGen *ui.Signal[int]; themeGen *ui.Signal[int] (themeGen 是「换了一份主题」的代号。库件在装配时就把颜色算成了常量——) }`

### `type SidebarOptions { Title string (Title names the window. Nil ContentTitle shows it in the header.); Hidden bool (Hidden creates the window unseen, so handlers can be installed first.); Width, Height, MinWidth, MinHeight int (Dimensions are outer DIPs. Zero falls back to 1180x780 over an 880x580 floor.); StateKey string (StateKey has MyGo remember the window's bounds. Use one key per window kind.); Side func() (Side builds the sidebar's body, which owns its top inset: start it with); SideHeader func() (SideHeader builds the sidebar's head, inside the floating header.); SideToolbar func() (SideToolbar builds a fixed bar under Side.); Content func() (Content builds the main page, inset below the floating header unless); ContentBehindHeader bool (ContentBehindHeader runs Content to the window's top, under the header. It is); ContentTitle func() (ContentTitle builds the header's leading area over Content.); HeaderActions func() (HeaderActions builds trailing controls in the header, before the caption); ContentGutter int (ContentGutter is the left inset the pages pad their content by. The header); SideWidth, SideMinWidth, SideMaxWidth int (SideWidth 是the opened width; SideMinWidth and SideMaxWidth bound drags。); SideRailWidth int (SideRailWidth 是the width a folded sidebar keeps; zero hides it whole。); ShowToggle bool (ShowToggle adds the shell's own fold button at the header's start.); ToggleLabel string (ToggleLabel names that button for the accessibility tree; English when empty.); SideResized func(width float32) (SideResized reports the width a drag, key or double click left behind.); Toasts feedback.ToasterOptions (Toasts places the window's toast stack.); Theme func() *ui.Theme (Theme returns this frame's theme. It is asked for before anything is) }`

### `type WindowOptions { Title string (Title names the window and shows in the header until Frame.SetTitle); Hidden bool (Hidden creates the window unseen, so handlers can be installed first.); Width, Height, MinWidth, MinHeight int (Dimensions are outer DIPs. Zero falls back to 760x560 over a 360x300 floor.); StateKey string (StateKey has MyGo remember the window's bounds. Use one key per window kind.); Content func() (Content builds the page, inset below the header by default.); ContentBehindHeader bool (ContentBehindHeader runs Content to the window's top, under the header.); HeaderLeading func() (HeaderLeading replaces the header's title, e.g. with tabs or a breadcrumb.); HeaderActions func() (HeaderActions builds trailing controls before the caption buttons.); Toasts feedback.ToasterOptions (Toasts places the window's toast stack.); Theme func() *ui.Theme (Theme returns this frame's theme. It is asked for before anything is built,) }`

