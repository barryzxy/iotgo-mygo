package mcp

import "errors"

// The refusals the policy answers with. They are values rather than free text
// because the agent reads them: each one says what to do next, and the UI shows
// the same words beside the call that got them.
//
// The wording is family-neutral on purpose: it names a session, an operation and
// the wire rather than a frame, a port or a line, so both assistants answer from
// one source instead of each keeping a paraphrase that can drift. A branch that
// genuinely needs its own phrasing overrides it with errors.New outside this
// package; the default is here.
var (
	// ErrDisabled says the operator has not turned the service on.
	ErrDisabled = errors.New("the MCP service is off; ask the operator to enable it in Settings")
	// ErrNotListening says the switch is up and nothing is carrying the service, which
	// is what a port another program already took looks like from inside this one.
	ErrNotListening = errors.New("the MCP service is enabled but nothing is listening on its port; ask the operator to check the port")
	// ErrPaused says a person took the bench over and stopped the agent.
	ErrPaused = errors.New("the agent is paused; a person has taken over the bench")
	// ErrTakenOver is the weaker hold: the bench is a person's to talk on, but the
	// agent may still read, which is what lets it watch a session it did not open.
	ErrTakenOver = errors.New("a person has taken the bench: the agent may read but not write until it is released")
	// ErrReadOnly says the mode allows looking but not touching the wire. The guard is
	// write-side, and opening counts as a write: some devices reset when their line is
	// dialed, so "read only" cannot mean "open it, then only look at it".
	ErrReadOnly = errors.New("the service is in read-only mode: reading what is already open is allowed, opening a session and sending are not")
	// ErrBusy says the queue is holding the wire for somebody else's operation.
	ErrBusy = errors.New("the session is busy with another operation")
	// ErrThrottled says the send that was asked for is too close to the last one.
	ErrThrottled = errors.New("sending faster than the rate the operator allowed")
	// ErrApproval says a person has to say yes before the request goes out.
	ErrApproval = errors.New("the request is waiting for a person to approve it")
	// ErrDenied says a person said no.
	ErrDenied = errors.New("a person refused this request")
	// ErrNoSession says the connection the agent named does not exist.
	ErrNoSession = errors.New("there is no such session; call list_sessions")
	// ErrNotOpen is the middle state the design keeps apart: the tool reached the
	// service, the service has the session, and the wire is still not up. Saying "no
	// answer" over that would blame the device.
	ErrNotOpen = errors.New("the session is not open yet; open it before sending")
)
