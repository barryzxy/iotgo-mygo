# mcp

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 函数

### `CheckPortRow(name string) error`

CheckPortRow is the shared port-table guard a branch's port test calls with its

### `Clamp(o Options; port int; wait WaitBounds) Options`

Clamp returns the options as the service can honour them. A port outside the

### `ClampMS(ms int; wait WaitBounds) int`

ClampMS bounds a wait the agent asked for inside what the engine will hold a

### `DefaultPort(name string) int`

DefaultPort is a branch's row in the table, read through the name it declares in

### `DocsAgreeWithPort(name string; docs ...[]byte) error`

DocsAgreeWithPort fails when a doc does not name this branch's default port. It

### `FillSkillDoc(tmpl string; name string; url string; token string; setup string; minutes string; instructions string) string`

FillSkillDoc fills the branch's skilldoc.md with the numbers and words of this

### `FirstNonEmpty(v string; fallback string) string`

FirstNonEmpty keeps the copied text honest about the case it cannot answer for:

### `NewDefaults(port int; wait WaitBounds) Options`

NewDefaults are the settings a first run has: the service is on, so the skill can

### `NewTransport(e Engine; version string) *Transport`

NewTransport pairs the service with a listener. Call Start to open the port.

### `ParseArgs(args []string; appUsage string; defaultPort int; wait WaitBounds) Args, error`

ParseArgs reads the command line. Anything that is not a flag is left alone -

### `ServeStdio(ctx context.Context; e Engine; version string) error`

ServeStdio serves one agent over stdin and stdout, which is the mode a CI job or a

### `SetupJSON(name string; url string; token string) string`

SetupJSON is the configuration block to paste into an AI tool. name keys the

### `URL(port int) string`

URL is what an agent is told to connect to for a given port. Callers pass a

### `Usage(appUsage string; defaultPort int) string`

Usage is --help: the branch's own headline and endpoints (appUsage) and then every

## 类型

### `type Args { Mode Mode; Help bool (Help says --help or -h was passed, or that an argument was bad and the usage); Usage string (Usage is the text Help asks for. It is built here rather than by the caller); Enabled *bool; Port *int; ReadOnly *bool; NeedApproval *bool; MaxWaitMS *int; MinSendGapMS *int; CloseOnDisconnect *bool }`

### `type Call { Seq int64; At time.Time; Tool string; Args string; Session string; Origin string; OK bool; Note string; Ms int64 }`

### `type Engine { interface{} }`

### `type Mode { int }`

### `type Options { Enabled bool (Enabled is the switch on the settings page. Off, the listener still answers); Port int (Port is what the listener asks for. 0 means the branch's default row.); Token string (Token is the bearer string an agent must present. Empty means the service); ReadOnly bool (ReadOnly lets the agent look but never touch the wire: reading answers, while); Paused bool (Paused is the person's "stop the agent" - held until they let go again.); Takeover bool (Takeover is the stronger switch: the bench is a person's, and the agent may); NeedApproval bool (NeedApproval makes every outgoing request wait for a click.); MaxWaitMS int (MaxWaitMS bounds how long one send-and-wait may hold the queue.); MinSendGapMS int (MinSendGapMS is the smallest spacing between two frames the agent sends.); CloseOnDisconnect bool (CloseOnDisconnect gives up sessions the agent opened when its last client goes) }`

### `type Pending { ID string; Tool string; Session string; Text string; Hex string; At time.Time }`

### `type Session { Name string (Name is the engine's session name. The agent passes it back to every tool, so a); Label string (Label is what the operator sees in the window's tab strip.); Port string (Port and Open are the truth of the wire rather than the last thing a page); Open bool; Holder string; Meta any (Meta is the branch's own session configuration, asserted back to its type in) }`

### `type State { Running bool; Addr string; URL string; Clients int; Started time.Time; Options Options; Holds []string; Calls int64; Refused int64; Sent int64; Bytes int64; Pending *Pending; LastCall time.Time; Operation string (Operation is the tool that is on the wire right now, which is what the page) }`

### `type Transport { e Engine; version string; OnFailure func( string) (OnFailure says the listener stopped serving by itself. The app sets it to wake); once sync.Once (mux is built once: the streamable handler wants one server for the life of the); mux *http.ServeMux; mu sync.Mutex; ln net.Listener; srv *http.Server; stop chan struct{}; done chan struct{}; unserve func() (unserve takes this listener's registration out of the core's idea of how the); sessions map[string]time.Time (sessions maps a live session id to the last request that carried it.); failed error (failed is why the listener stopped serving on its own, if it ever did. The) }`

### `type WaitBounds { Default int; Least int; Most int }`

## 常量

### `HeldByAgent `

### `HeldByUI `

### `ModeStdio `

ModeStdio is the service alone, speaking MCP on stdin and stdout: the mode a

### `ModeUI Mode`

ModeUI is the assistant: the windows come up, and the service listens on

### `OriginAgent `

### `OriginUI `

### `Path `

### `TokenPlaceholder `

