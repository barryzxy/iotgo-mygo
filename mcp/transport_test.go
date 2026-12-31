package mcp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	mcpgo "github.com/modelcontextprotocol/go-sdk/mcp"
)

// fakeEngine is a stand-in Core: it only carries what the transport actually asks of
// an Engine, and counts the calls so a test can assert the transport moved the
// connected-agent bookkeeping rather than just returned a status code.
type fakeEngine struct {
	name       string
	opts       Options
	served     []string
	arrived    int
	left       int
	serverMade int
}

func (f *fakeEngine) Name() string        { return f.name }
func (f *fakeEngine) OptionsNow() Options { return f.opts }
func (f *fakeEngine) Serving(entry string) func() {
	f.served = append(f.served, entry)
	return func() { f.served = nil }
}
func (f *fakeEngine) ClientArrived() { f.arrived++ }
func (f *fakeEngine) ClientLeft()    { f.left++ }
func (f *fakeEngine) Server(version string) *mcpgo.Server {
	f.serverMade++
	return mcpgo.NewServer(&mcpgo.Implementation{Name: f.name, Version: version}, &mcpgo.ServerOptions{})
}

// newTestTransport builds a transport over a fake engine with the given token.
func newTestTransport(token string, port int) (*Transport, *fakeEngine) {
	e := &fakeEngine{name: "iotgo-test", opts: Options{Enabled: true, Port: port, Token: token}}
	return NewTransport(e, "0.0.0-test"), e
}

func TestAuthorizedRefusesEmptyToken(t *testing.T) {
	tr, _ := newTestTransport("", 27681)
	// An empty token refuses everything, even a request carrying a made-up bearer.
	req := httptest.NewRequest(http.MethodGet, Path, nil)
	req.Header.Set("Authorization", "Bearer anything")
	rec := httptest.NewRecorder()
	tr.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("empty token: got %d, want 401", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "no token set") {
		t.Errorf("empty token refusal should say so; got %q", rec.Body.String())
	}
}

func TestAuthorizedRejectsWrongToken(t *testing.T) {
	tr, _ := newTestTransport("secret", 27681)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer wrong")
	rec := httptest.NewRecorder()
	tr.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong token: got %d, want 401", rec.Code)
	}
}

func TestAuthorizedPassesAndBuildsRoutes(t *testing.T) {
	tr, e := newTestTransport("secret", 27681)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()
	tr.ServeHTTP(rec, req)
	// The right token reaches the mux: "/" is the not-found sentence, not a 401.
	if rec.Code != http.StatusNotFound {
		t.Fatalf("good token on /: got %d, want 404", rec.Code)
	}
	// Building the routes is what asks the engine for its server.
	if e.serverMade != 1 {
		t.Errorf("good token should have built the server once, got %d", e.serverMade)
	}
	body := rec.Body.String()
	if !strings.Contains(body, e.name) || !strings.Contains(body, URL(27681)) {
		t.Errorf("404 sentence should name the service and its url; got %q", body)
	}
}

func TestTouchForgetCountOnce(t *testing.T) {
	tr, e := newTestTransport("secret", 27681)
	tr.touch("a")
	tr.touch("a") // the same id must not be counted twice
	if e.arrived != 1 {
		t.Errorf("arrived = %d, want 1", e.arrived)
	}
	tr.forget("a")
	tr.forget("a") // a second give-up must not double-decrement
	if e.left != 1 {
		t.Errorf("left = %d, want 1", e.left)
	}
}

func TestStartStopRegisterAndUnregister(t *testing.T) {
	tr, e := newTestTransport("secret", 0)
	// Port 0 lets the OS pick a free loopback port, so the test never collides.
	if err := tr.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if !tr.Serving() {
		t.Error("Serving() false right after Start")
	}
	if tr.Addr() == "" {
		t.Error("Addr() empty after Start")
	}
	if len(e.served) != 1 {
		t.Errorf("Serving registered %d entries, want 1", len(e.served))
	}
	if err := tr.Stop(); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if tr.Serving() {
		t.Error("Serving() true after Stop")
	}
	if tr.Failure() != "" {
		t.Errorf("Failure() = %q after a clean Stop, want empty", tr.Failure())
	}
}

func TestServeStdioAbortsOnCancelledContext(t *testing.T) {
	// A cancelled context lets Run return without an actual stdin/stdout pipe, so the
	// test exercises the arrive/leave bookkeeping rather than blocking on the transport.
	e := &fakeEngine{name: "iotgo-test", opts: Options{Enabled: true, Port: 27681, Token: "x"}}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	_ = ServeStdio(ctx, e, "0.0.0-test")
	// ServeStdio registers the pipe entry and arrives before the run, then leaves via
	// defer; whether Run returns fast or on cancel, ClientLeft has by now fired.
	if e.arrived != 1 {
		t.Errorf("stdio: arrived = %d, want 1", e.arrived)
	}
	if e.left != 1 {
		t.Errorf("stdio: left = %d, want 1", e.left)
	}
}
