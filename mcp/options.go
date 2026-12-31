package mcp

// Options is what the operator has said about the agent's reach. The zero value
// is the inert one rather than the guarded one: the service is off and there is no
// token, so nothing gets answered at all, while read-only and approval sit off with
// it - the door is the bearer, not a switch nobody turned on. The two limits go to
// the shortest thing a person would set by hand, and Clamp raises an unset one back
// to the engine's own.
type Options struct {
	// Enabled is the switch on the settings page. Off, the listener still answers
	// nothing: the tools refuse, and the UI says the service is off.
	Enabled bool
	// Port is what the listener asks for. 0 means the branch's default row.
	Port int
	// Token is the bearer string an agent must present. Empty means the service
	// refuses every HTTP request rather than running without a check: a debug
	// assistant that any page in the browser can reach is not a debug assistant.
	Token string
	// ReadOnly lets the agent look but never touch the wire: reading answers, while
	// opening a session and sending both hit ErrReadOnly.
	ReadOnly bool
	// Paused is the person's "stop the agent" - held until they let go again.
	Paused bool
	// Takeover is the stronger switch: the bench is a person's, and the agent may
	// not touch the wire at all until it is released.
	Takeover bool
	// NeedApproval makes every outgoing request wait for a click.
	NeedApproval bool
	// MaxWaitMS bounds how long one send-and-wait may hold the queue.
	MaxWaitMS int
	// MinSendGapMS is the smallest spacing between two frames the agent sends.
	MinSendGapMS int
	// CloseOnDisconnect gives up sessions the agent opened when its last client goes
	// away. Left off, a session the agent opened stays where the operator can read
	// it - which is what a night run of a device log wants.
	CloseOnDisconnect bool
}

// WaitBounds is the range a branch's own engine holds its queue to, in the unit the
// tools speak (milliseconds). The skeleton does not invent these: a branch passes
// the numbers it derives from its engine so an agent asking for a wait gets the same
// hold a step of that engine's send queue would get. A second ceiling invented here
// would be a second rule to keep in step with the first.
type WaitBounds struct {
	Default int
	Least   int
	Most    int
}

// NewDefaults are the settings a first run has: the service is on, so the skill can
// be tried without hunting through the settings page, and the wait is the engine's
// own. What keeps a bench safe is the bearer rather than the guards: the token is
// empty here, an empty token refuses every request, and only the window makes one -
// so no agent reaches the wire before a person has copied the string out of
// Settings. Approval stays opt-in, because a run with no window has no click to wait
// on. port is the branch's default row; a branch wanting a different first-run gate
// edits the returned Options.
func NewDefaults(port int, wait WaitBounds) Options {
	return Options{
		Enabled:      true,
		Port:         port,
		MaxWaitMS:    wait.Default,
		MinSendGapMS: 20,
	}
}

// Clamp returns the options as the service can honour them. A port outside the
// usable range goes back to the branch default rather than to "no listener": a
// settings file edited by hand should not make the feature silently unusable.
func Clamp(o Options, port int, wait WaitBounds) Options {
	if o.Port <= 0 || o.Port > 65535 {
		o.Port = port
	}
	if o.MaxWaitMS <= 0 {
		o.MaxWaitMS = wait.Default
	}
	o.MaxWaitMS = ClampMS(o.MaxWaitMS, wait)
	if o.MinSendGapMS < 0 {
		o.MinSendGapMS = 0
	}
	if o.MinSendGapMS > wait.Most {
		o.MinSendGapMS = wait.Most
	}
	return o
}

// ClampMS bounds a wait the agent asked for inside what the engine will hold a
// queue for. One function rather than a repeated expression, since both the options
// and every send-and-wait argument go through it, and a wait past the ceiling is a
// hang with a name.
func ClampMS(ms int, wait WaitBounds) int {
	if ms < wait.Least {
		return wait.Least
	}
	if ms > wait.Most {
		return wait.Most
	}
	return ms
}
