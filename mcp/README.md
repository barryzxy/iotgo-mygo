# mcp

The shared MCP service skeleton for the IoTGo debug assistants. It is the one place
the family keeps everything about running an MCP face that has nothing to do with
which wire a given assistant drives.

## What lives here

| File | Owns |
|---|---|
| `transport.go` | The loopback HTTP `Transport`, the bearer check, session counting and reaping, and the `Engine` seam a branch implements. `ServeStdio` runs one agent over stdin/stdout. |
| `options.go` | `Options`, `WaitBounds`, `NewDefaults`, `Clamp`, `ClampMS` — the operating envelope and the clamps, with a branch's own wait bounds passed in. |
| `errors.go` | The family-neutral refusals (`ErrDisabled`, `ErrReadOnly`, ...) a policy answers with. |
| `url.go` | `Path`, `URL`, the `Origin*` / `HeldBy*` constants, `stdioEntry`, `lower`. |
| `args.go` | `Mode`, `Args`, `Usage`, `ParseArgs`, `Apply` — the command line, with `appUsage`, the default port and the wait bounds injected. |
| `ports.go` | The authoritative family `Ports` table plus `DefaultPort`, `CheckPortRow`, `DocsAgreeWithPort`. |
| `skill.go` | `SetupJSON`, `FillSkillDoc`, `FirstNonEmpty`, `TokenPlaceholder` — the config block and the brief-fill; the prose itself stays in the branch. |
| `model.go` | The read-back records: `Call`, `Pending`, `State`, and `Session` (neutral fields; the branch's own config rides in `Meta`). |

## How a branch uses it

A branch keeps only its domain adapter:

- a `Core` that implements `Engine` (`Name`, `OptionsNow`, `Serving`, `ClientArrived`,
  `ClientLeft`, `Server`) by bridging to its own engine;
- a `Host` that knows what a window is, plus its tool table;
- its `ServerName`, `appUsage`, `skilldoc.md` and instructions prose.

It reaches the skeleton as `github.com/barryzxy/iotgo-mygo/mcp`. The seam is narrow on
purpose: the skeleton never imports a domain package, so one copy serves every assistant
instead of a per-branch mirror that can drift.

## The one code-name clash

`github.com/modelcontextprotocol/go-sdk/mcp` is also package `mcp`. Inside this package
and in any branch that imports both, the SDK is aliased (here `mcpgo`) so the two never
collide.
