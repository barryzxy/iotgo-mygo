// Package mcp is the shared MCP service skeleton for the IoTGo debug assistants.
//
// It owns everything about running an MCP face that has nothing to do with which
// wire a given assistant drives: the loopback HTTP transport, the bearer check, the
// session bookkeeping, the option model and its clamps, the refusals a policy
// answers with, the command-line reader, the family port table, the record model an
// operator reads back, and the setup text an agent is handed.
//
// A branch (serial, network, ...) keeps only its domain adapter: a Core that
// implements Engine by bridging to its own engine, a Host that knows what a window
// is, and its tool table and prose. The seam is narrow on purpose - the skeleton
// never imports a domain package, so one copy serves every assistant instead of a
// per-branch mirror that can drift.
package mcp

import "strings"

// Path is where the streamable HTTP endpoint is mounted.
const Path = "/mcp"

// stdioEntry names the pipe as the way in, for a run started with --mcp: the
// service is online but has no address to report, so the entry is a word rather
// than a host:port.
const stdioEntry = "stdio"

// Where a call came from. Kept on every record so the running log can say who
// moved the wire - an operator debugging beside an agent needs to tell the two
// apart before either of them is believed.
const (
	OriginAgent = "agent"
	OriginUI    = "ui"
)

// Who holds a session. Empty means nobody opened it, which is what a closed line
// says, and what a line the operator opened by hand says until the agent is
// handed it.
const (
	HeldByUI    = "ui"
	HeldByAgent = "agent"
)

// URL is what an agent is told to connect to for a given port. Callers pass a
// resolved port: Clamp keeps Options.Port in range, and SetupJSON fills an empty
// url from DefaultPort(name), so port here is never the unset zero.
func URL(port int) string {
	return "http://127.0.0.1:" + itoa(port) + Path
}

// itoa is strconv.Itoa without a second import in the hot files: this package
// needs it once, in a string built per request rather than a constant.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// lower is the little helper the argument readers share: an agent that writes
// "HEX" and one that writes "hex" mean the same line.
func lower(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
