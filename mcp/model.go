package mcp

import "time"

// Session is one connection as the agent meets it: what window it belongs to,
// whether the line is up, and who put it there. The fields here are the ones every
// assistant shares; the domain-specific configuration a branch carries alongside a
// session rides in Meta, and the branch's own tool table asserts it back to its
// config type. Mirroring the whole struct per branch is what let two copies drift.
type Session struct {
	// Name is the engine's session name. The agent passes it back to every tool, so a
	// bench with several lines open cannot have a request sent on the wrong one by
	// accident.
	Name string
	// Label is what the operator sees in the window's tab strip.
	Label string
	// Port and Open are the truth of the wire rather than the last thing a page
	// meant to ask for. Port names the address (a serial port, a host:port); the
	// branch decides what it holds.
	Port   string
	Open   bool
	Holder string
	// Meta is the branch's own session configuration, asserted back to its type in
	// that branch's tools. The skeleton never reads it.
	Meta any
}

// Call is one thing the agent asked for, kept for the operator to read back.
// Args is the JSON as it arrived with any secret-shaped value left out, because
// the record's whole point is being able to say what was actually sent. Seq
// numbers the run from one, so a page can say "#37" and an operator reading a
// log file an hour later knows which ask they are looking at.
type Call struct {
	Seq     int64
	At      time.Time
	Tool    string
	Args    string
	Session string
	Origin  string
	OK      bool
	Note    string
	Ms      int64
}

// State is the service as one look sees it: online, and what has been done since
// it came up.
type State struct {
	Running  bool
	Addr     string
	URL      string
	Clients  int
	Started  time.Time
	Options  Options
	Holds    []string
	Calls    int64
	Refused  int64
	Sent     int64
	Bytes    int64
	Pending  *Pending
	LastCall time.Time
	// Operation is the tool that is on the wire right now, which is what the page
	// puts beside the cancel button. Empty means nothing is queued.
	Operation string
}

// Pending is the request that is waiting for a person, with enough about it to
// decide: which session it would go out on, and what it says.
type Pending struct {
	ID      string
	Tool    string
	Session string
	Text    string
	Hex     string
	At      time.Time
}
