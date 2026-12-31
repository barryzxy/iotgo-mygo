package mcp

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	mcpgo "github.com/modelcontextprotocol/go-sdk/mcp"
)

// sessionHeader is how the streamable transport names a session. The SDK reads it
// off every request and sets it on the initialize response; watching it is the only
// honest way to say "an agent is connected", because a transport connection is not
// one HTTP request.
const sessionHeader = "Mcp-Session-Id"

// sessionIdle is how long a session may go without a request before this transport
// stops counting it. Agents that want to stay attached send a ping; one that closed
// its socket without a DELETE stops being counted here instead of leaving the page
// saying "1 agent" until the program restarts.
const sessionIdle = 30 * time.Minute

// Engine is the narrow view the transport needs of a branch's Core. The transport is
// separate from the core so the operator can move it - change the port, rotate the
// token, put the window to bed and wake it on another port - without the policy, the
// queue and the record having to be rebuilt. A Core implements these six methods by
// bridging to its own engine; the skeleton never names a domain type.
type Engine interface {
	// Name is the identity an agent meets (the branch's ServerName).
	Name() string
	// OptionsNow is the current, already-clamped operating envelope.
	OptionsNow() Options
	// Serving registers an entry (host:port, or stdioEntry) as a way in and returns
	// the function that takes that registration back out.
	Serving(entry string) func()
	// ClientArrived and ClientLeft move the connected-agent count the page reads.
	ClientArrived()
	ClientLeft()
	// Server builds the SDK server for the given version, tools registered.
	Server(version string) *mcpgo.Server
}

// Transport is the HTTP end of the service: the listener on 127.0.0.1, the bearer
// check in front of it, and the session bookkeeping behind it.
//
// Transport is itself an http.Handler, so a test can drive it through
// httptest.NewServer without claiming a port.
type Transport struct {
	e       Engine
	version string

	// OnFailure says the listener stopped serving by itself. The app sets it to wake
	// a window and put the sentence where the operator will see it; leaving it nil
	// means nobody is showing the service, which is the headless case.
	OnFailure func(string)

	// mux is built once: the streamable handler wants one server for the life of the
	// transport, and building it per request would re-register the tools on every
	// call an agent makes.
	once sync.Once
	mux  *http.ServeMux

	mu   sync.Mutex
	ln   net.Listener
	srv  *http.Server
	stop chan struct{}
	done chan struct{}
	// unserve takes this listener's registration out of the core's idea of how the
	// service can be reached. It is nil until Start has bound a port.
	unserve func()
	// sessions maps a live session id to the last request that carried it.
	sessions map[string]time.Time
	// failed is why the listener stopped serving on its own, if it ever did. The
	// page shows it, because a service that quietly stopped is worse than one that
	// refused to start.
	failed error
}

// NewTransport pairs the service with a listener. Call Start to open the port.
func NewTransport(e Engine, version string) *Transport {
	return &Transport{e: e, version: version}
}

// Start opens the local listener. It returns as soon as the port is bound; the
// serving runs on its own goroutine so that a slow hold cannot stall the window.
//
// The address is built with a literal 127.0.0.1, never ":", which would bind every
// interface on the machine. This service sends bytes to hardware and is meant to be
// reachable by an agent on this bench and nobody else.
func (t *Transport) Start() error {
	t.mu.Lock()
	if t.srv != nil {
		t.mu.Unlock()
		return nil
	}
	opts := t.e.OptionsNow()
	addr := "127.0.0.1:" + itoa(opts.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.mu.Unlock()
		return fmt.Errorf("nothing can listen on %s: %w", addr, err)
	}
	t.ln = ln
	t.stop = make(chan struct{})
	t.done = make(chan struct{})
	if t.sessions == nil {
		t.sessions = map[string]time.Time{}
	}
	t.failed = nil
	// ReadHeaderTimeout keeps a held-open connection from parking a goroutine
	// forever; there is deliberately no ReadTimeout, because an agent's POST body and
	// the event stream it waits on are both long-lived by design.
	t.srv = &http.Server{
		Handler:           t,
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	srv := t.srv
	stop, done := t.stop, t.done
	t.mu.Unlock()
	// The bound address is how the service can be reached from this moment on, and it is
	// what a status answer reports: the port in the settings is what was asked for, which
	// is not the same sentence when the operator left it at 0 and the machine picked one.
	unserve := t.e.Serving(ln.Addr().String())
	t.mu.Lock()
	t.unserve = unserve
	t.mu.Unlock()

	go t.serve(srv, ln, done)
	go t.reap(stop, done)
	return nil
}

// serve runs the listener until Shutdown or until the network gives out.
func (t *Transport) serve(srv *http.Server, ln net.Listener, done chan struct{}) {
	defer close(done)
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		t.mu.Lock()
		t.failed = err
		t.mu.Unlock()
		// Nothing is coming in through a listener that died, so the core stops saying
		// something is. An agent reading status after this gets a refusal to act on
		// rather than an address it will spend its retries knocking on.
		t.giveUp()
		// The window is not watching this goroutine, so say it out loud to whoever is.
		if t.OnFailure != nil {
			t.OnFailure(err.Error())
		}
	}
}

// Stop closes the listener and forgets every session, which is what makes the page
// say "no agent connected" the moment the switch is thrown rather than after the
// idle expiry. Calling it twice, or on a transport that never started, is fine.
func (t *Transport) Stop() error {
	t.mu.Lock()
	srv, stop, done := t.srv, t.stop, t.done
	var ids []string
	for id := range t.sessions {
		ids = append(ids, id)
	}
	t.srv, t.ln = nil, nil
	t.stop, t.done = nil, nil
	t.sessions = map[string]time.Time{}
	t.mu.Unlock()
	// Said before the socket is closed, so no request can land on a service that has
	// already stopped calling itself online.
	t.giveUp()

	if stop != nil {
		close(stop)
	}
	var err error
	if srv != nil {
		// Give in-flight calls a moment to answer, then pull the socket: an agent
		// holding a five-second wait is not worth keeping a closed service alive for.
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		if graceful := srv.Shutdown(ctx); graceful != nil {
			err = graceful
		}
		cancel()
		_ = srv.Close()
	}
	if done != nil {
		<-done
	}
	// Reported after the socket is gone, so a disconnect-triggered release never
	// races a request that is still on its way to the wire.
	for range ids {
		t.e.ClientLeft()
	}
	return err
}

// giveUp takes this listener out of the core's answer about how the service is reached.
// It covers the case the operator's switch does not: the network stopped under a listener
// that was asked to stay up, so the registration has to go with it rather than outlive it.
func (t *Transport) giveUp() {
	t.mu.Lock()
	giveUp := t.unserve
	t.unserve = nil
	t.mu.Unlock()
	if giveUp != nil {
		giveUp()
	}
}

// Serving says whether the port is open.
func (t *Transport) Serving() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.srv != nil
}

// Addr is where the listener actually is, which differs from what was asked for
// when the operator left the port at 0 - the case a test and a "give me any free
// port" setting both use.
func (t *Transport) Addr() string {
	t.mu.Lock()
	ln := t.ln
	t.mu.Unlock()
	if ln == nil {
		return ""
	}
	return ln.Addr().String()
}

// Failure is the error that took the listener down by itself, or empty.
func (t *Transport) Failure() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.failed == nil {
		return ""
	}
	return t.failed.Error()
}

// ServeHTTP is the whole front door: check the token, count the session, hand the
// message to the SDK.
func (t *Transport) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !t.authorized(w, r) {
		return
	}
	t.muxOnce().ServeHTTP(w, r)
}

// muxOnce builds the routes the first time something arrives, so that building the
// transport does not require the tool set to be registered yet.
func (t *Transport) muxOnce() *http.ServeMux {
	t.once.Do(func() {
		// One server for every session: the tool set is registered once, and the SDK
		// is explicit that handing the same server back repeatedly is the normal shape.
		srv := t.e.Server(t.version)
		stream := mcpgo.NewStreamableHTTPHandler(
			func(*http.Request) *mcpgo.Server { return srv },
			&mcpgo.StreamableHTTPOptions{
				// Idle sessions are dropped by the SDK on the same clock this
				// transport expires them from, so the two never disagree about
				// who is connected for longer than a request.
				SessionTimeout: sessionIdle,
			},
		)
		mux := http.NewServeMux()
		mux.Handle(Path, t.count(stream))
		// Everything else gets a sentence rather than a bare 404: the number one
		// thing somebody pasting this address into a browser wants to know is
		// whether the service is there at all.
		name := t.e.Name()
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, "%s MCP endpoint: %s\n", name, URL(t.e.OptionsNow().Port))
		})
		t.mux = mux
	})
	return t.mux
}

// authorized is the bearer check. The comparison is constant-time and the token is
// read per request, so rotating it from the settings page takes effect on the next
// call without the listener being moved.
//
// An empty token refuses everything on purpose: the service is not open just because
// nobody thought to set a value, and the message says what to do about it.
func (t *Transport) authorized(w http.ResponseWriter, r *http.Request) bool {
	name := t.e.Name()
	want := t.e.OptionsNow().Token
	got := ""
	if head := r.Header.Get("Authorization"); head != "" {
		if scheme, rest, ok := strings.Cut(head, " "); ok && strings.EqualFold(scheme, "bearer") {
			got = strings.TrimSpace(rest)
		}
	}
	if want == "" || subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
		w.Header().Set("WWW-Authenticate", fmt.Sprintf(`Bearer realm=%q, error="invalid_token"`, name))
		if want == "" {
			http.Error(w, name+": the MCP service has no token set; the operator has to put one on the agent page",
				http.StatusUnauthorized)
		} else {
			http.Error(w, name+": the bearer token does not match the one the operator set",
				http.StatusUnauthorized)
		}
		return false
	}
	return true
}

// count keeps the "who is connected" answer honest. A session is counted when an id
// first appears - either carried in a request this transport had not seen, or handed
// out by the initialize response - and given up when the client deletes it.
func (t *Transport) count(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		in := r.Header.Get(sessionHeader)
		if in != "" {
			t.touch(in)
		}
		rec := &probe{ResponseWriter: w, code: http.StatusOK}
		next.ServeHTTP(rec, r)
		if in != "" && r.Method == http.MethodDelete && rec.code < http.StatusBadRequest {
			// The client is done with the session. It is given up only once the handler
			// has agreed, so a refused DELETE does not drop an agent that is still there.
			t.forget(in)
		}
		// Header values survive WriteHeader, so the id the SDK handed out on the
		// initialize response is still readable here.
		if out := w.Header().Get(sessionHeader); out != "" {
			t.touch(out)
		}
	})
}

// probe remembers the status that went out, which is all the session bookkeeping
// needs from the response. Flush is passed through because the streamable transport
// holds a request open writing events: a wrapper that loses the Flusher interface
// turns a working agent connection into one that only answers at the end.
type probe struct {
	http.ResponseWriter
	code int
}

func (p *probe) WriteHeader(code int) {
	p.code = code
	p.ResponseWriter.WriteHeader(code)
}

func (p *probe) Flush() {
	if f, ok := p.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap lets http.NewResponseController reach the real writer for deadlines and
// hijacking, which the wrapper would otherwise hide.
func (p *probe) Unwrap() http.ResponseWriter { return p.ResponseWriter }

// touch records a request for a session, saying whether it was the first one.
func (t *Transport) touch(id string) {
	t.mu.Lock()
	_, had := t.sessions[id]
	if t.sessions == nil {
		t.sessions = map[string]time.Time{}
	}
	t.sessions[id] = time.Now()
	t.mu.Unlock()
	if !had {
		t.e.ClientArrived()
	}
}

// forget drops one session, which is what may trigger the release of the sessions the
// agent opened when the operator asked for that.
func (t *Transport) forget(id string) {
	t.mu.Lock()
	_, had := t.sessions[id]
	delete(t.sessions, id)
	t.mu.Unlock()
	if had {
		t.e.ClientLeft()
	}
}

// reap expires sessions that went quiet. Without it, an agent that is killed rather
// than closed leaves the window claiming somebody is connected, and - worse for the
// CloseOnDisconnect promise - the bench never gets given back.
func (t *Transport) reap(stop <-chan struct{}, done <-chan struct{}) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-stop:
			return
		case <-done:
			return
		case <-tick.C:
			deadline := time.Now().Add(-sessionIdle)
			t.mu.Lock()
			var stale []string
			for id, at := range t.sessions {
				if at.Before(deadline) {
					stale = append(stale, id)
				}
			}
			t.mu.Unlock()
			for _, id := range stale {
				t.forget(id)
			}
		}
	}
}

// ServeStdio serves one agent over stdin and stdout, which is the mode a CI job or a
// tool that spawns its own MCP subprocess uses. It is deliberately not what the
// running window offers: a subprocess cannot be "the instance I already started".
//
// Nothing here checks Options.Enabled - whoever passes --mcp has asked for the
// service by name, and the caller builds the core with the switches it wants. What
// the guards still apply, the tools apply: a core built read-only refuses a send
// over stdio exactly as it does over HTTP.
func ServeStdio(ctx context.Context, e Engine, version string) error {
	// The pipe is the entry, and it has no address: a status answer from this run says
	// online with an empty url, rather than pointing the agent at a port this process
	// never bound.
	unserve := e.Serving(stdioEntry)
	defer unserve()
	e.ClientArrived()
	defer e.ClientLeft()
	return e.Server(version).Run(ctx, &mcpgo.StdioTransport{})
}
