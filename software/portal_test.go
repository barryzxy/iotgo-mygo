package software

// The shelf's reader for a release service, tested against a server that answers
// the way the platform does. What is being checked is the sending: which address a
// call goes to, what rides along with it, and what a refusal is taken to mean - all
// of which a host would otherwise get subtly wrong on its own.

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// portalProbe is a release service that records what it was asked for and answers
// each path with what the test wrote. The answers are canned bodies rather than
// parsed values because the point is the wire: an envelope this reader does not
// unwrap correctly is a shelf that shows nothing and says nothing about why.
type portalProbe struct {
	mu      sync.Mutex
	asked   []string
	tokened []bool
	bodies  map[string]string
	status  int
}

func (p *portalProbe) serve(w http.ResponseWriter, r *http.Request) {
	body := p.bodies[r.URL.Path]
	p.mu.Lock()
	p.asked = append(p.asked, r.Method+" "+r.URL.RequestURI())
	p.tokened = append(p.tokened, r.Header.Get("Authorization") != "")
	status := p.status
	p.mu.Unlock()
	if status != 0 && status != http.StatusOK {
		w.WriteHeader(status)
	}
	_, _ = w.Write([]byte(body))
}

func (p *portalProbe) calls() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.asked...)
}

func (p *portalProbe) sawToken() []bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]bool(nil), p.tokened...)
}

// newProbe starts the recorded service and returns a Portal aimed at it. The base
// address is handed over as a closure rather than a string, because that is the
// shape the host's settings give it and a test must be able to move it.
func newProbe(t *testing.T, p *portalProbe, token string) *Portal {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(p.serve))
	t.Cleanup(srv.Close)
	return NewPortal(PortalOptions{
		BaseURL:  func() string { return srv.URL },
		LoggedIn: func() bool { return token != "" },
		Token:    func() string { return token },
	})
}

// The reads go to the service's own paths, under the session, and hand back what
// is inside the envelope rather than the envelope - the shelf parses the data, and
// a wrapper left on would make every answer read as empty.
func TestPortalReadsTheEnvelopeInside(t *testing.T) {
	p := &portalProbe{bodies: map[string]string{
		portalAppsPath:    `{"code":0,"message":"success","data":{"apps":[{"app":"a"}]}}`,
		portalCatalogPath: `{"code":0,"data":{"items":[],"total":0}}`,
	}}
	sw := newProbe(t, p, "tok")
	data, err := sw.Apps()
	if err != nil {
		t.Fatalf("apps: %v", err)
	}
	apps, _, perr := ParseApps(data)
	if perr != nil {
		t.Fatalf("the reader left something the shelf cannot parse: %s", data)
	}
	if len(apps) != 1 || apps[0].Name != "a" {
		t.Errorf("apps = %+v, want the one the service named", apps)
	}
	if _, err := sw.Catalog("a", "windows-amd64", 2, 50); err != nil {
		t.Fatalf("catalog: %v", err)
	}
	calls := p.calls()
	if len(calls) != 2 {
		t.Fatalf("the service heard %v, want one read for each question", calls)
	}
	if calls[1] != "GET "+portalCatalogPath+"?app=a&page=2&pageSize=50&target=windows-amd64" {
		t.Errorf("the filters went out as %q, spelled as the service reads them", calls[1])
	}
	for i, tok := range p.sawToken() {
		if !tok {
			t.Errorf("call %d left the session at home, so a signed-in operator reads less", i)
		}
	}
}

// The two reads are the platform's open pages: they answer with nobody signed in,
// and a service that answers with an empty data section is read as "no releases"
// rather than as a shelf that broke. An answer that is nothing at all has to stay
// parseable, because the shelf shows the stream before the first release lands on
// the service.
func TestPortalReadsWithoutASessionAndWithNothing(t *testing.T) {
	p := &portalProbe{bodies: map[string]string{
		portalAppsPath:    `{"code":0,"data":{}}`,
		portalCatalogPath: `{"code":0,"data":null}`,
	}}
	sw := newProbe(t, p, "")
	if sw.IsLoggedIn() {
		t.Error("a portal with no token claimed there was a session to send")
	}
	data, err := sw.Apps()
	if err != nil {
		t.Fatalf("an unsigned read: %v", err)
	}
	if apps, total, perr := ParseApps(data); perr != nil || len(apps) != 0 || total != 0 {
		t.Errorf("an empty answer read as %+v / %d (%v)", apps, total, perr)
	}
	if _, err := sw.Catalog("", "", 0, 0); err != nil {
		t.Fatalf("a null stream: %v", err)
	}
	for i, tok := range p.sawToken() {
		if tok {
			t.Errorf("call %d carried a session nobody offered", i)
		}
	}
}

// A refusal is about the token, not about the answer: these pages are open to
// anybody, so the retry goes out with nothing attached rather than being reported
// as a failure - and it must not keep sending the token that was just turned down.
func TestPortalAsksAgainWithoutTheSession(t *testing.T) {
	p := &portalProbe{
		bodies: map[string]string{
			portalAppsPath: `{"code":0,"data":{"apps":[{"app":"a"}]}}`,
		},
		status: http.StatusUnauthorized,
	}
	// The first answer is refused by status; the retry has to be accepted, so the
	// server turns polite once it sees there is no token in the request.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		n := len(p.asked)
		p.asked = append(p.asked, r.URL.Path)
		p.tokened = append(p.tokened, r.Header.Get("Authorization") != "")
		p.mu.Unlock()
		if n == 0 {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":401,"message":"token expired"}`))
			return
		}
		_, _ = w.Write([]byte(`{"code":0,"data":{"apps":[{"app":"a"}]}}`))
	}))
	defer srv.Close()
	sw := NewPortal(PortalOptions{
		BaseURL: func() string { return srv.URL },
		Token:   func() string { return "stale" },
	})
	if _, err := sw.Apps(); err != nil {
		t.Fatalf("a refused session was reported as the shelf having no answer: %v", err)
	}
	if got := p.sawToken(); len(got) != 2 || got[0] != true || got[1] != false {
		t.Errorf("the session was sent %v, want once and then not again", got)
	}
}

// Nothing is sent when there is no service to send to. An empty address would
// otherwise reach the HTTP layer as a request against a host nobody chose, and a
// session could end up somewhere it was never meant to go.
func TestPortalWithoutAnAddressSendsNothing(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits++ }))
	defer srv.Close()
	sw := NewPortal(PortalOptions{
		BaseURL: func() string { return "" },
		Token:   func() string { return "tok" },
	})
	if _, err := sw.Apps(); err == nil {
		t.Error("a shelf with no release service pretended it had one")
	}
	if _, err := sw.Catalog("", "", 0, 0); err == nil {
		t.Error("the stream was read from nowhere")
	}
	if _, err := sw.Ticket("a", 3); err == nil {
		t.Error("a ticket was bought from nowhere")
	}
	// A configured address is asked; a page that is not an envelope at all is said
	// as an error rather than parsed into an empty shelf.
	bare := NewPortal(PortalOptions{BaseURL: func() string { return srv.URL }})
	if _, err := bare.Apps(); err == nil {
		t.Error("an HTML error page read as an answer")
	}
	if hits != 1 {
		t.Errorf("the service was asked %d times, want only the one read that had an address", hits)
	}
}

// The ticket is the one call that cannot be made anonymously, and the one answer
// the shelf cannot use when it is empty: an address the service did not name is not
// a package it agreed to hand over.
func TestPortalTicketNeedsASessionAndAnAddress(t *testing.T) {
	p := &portalProbe{bodies: map[string]string{portalTicketPath: `{"code":0,"data":{"url":"https://u.test/f?sig=1"}}`}}
	noToken := newProbe(t, p, "")
	if _, err := noToken.Ticket("a", 0); err == nil {
		t.Error("a ticket was asked for an artifact with no id")
	}

	anonymous := NewPortal(PortalOptions{
		BaseURL: func() string { return "https://u.test" },
	})
	if _, err := anonymous.Ticket("a", 7); err == nil {
		t.Error("a guarded package was ticketed without a session")
	}

	signed := newProbe(t, p, "tok")
	got, err := signed.Ticket("a", 7)
	if err != nil || got != "https://u.test/f?sig=1" {
		t.Errorf("ticket = %q (%v), want the address the service named", got, err)
	}

	silent := newProbe(t, &portalProbe{bodies: map[string]string{portalTicketPath: `{"code":0,"data":{}}`}}, "tok")
	if _, err := silent.Ticket("a", 7); err == nil {
		t.Error("a service that named no address was accepted as though it had")
	}
}

// The envelope's failure words are the operator's, not this package's: a service
// that says a package was withdrawn should be quoted rather than replaced with a
// generic read error.
func TestPortalQuotesTheService(t *testing.T) {
	p := &portalProbe{bodies: map[string]string{
		portalAppsPath: `{"code":403,"message":"this application was withdrawn"}`,
	}}
	sw := newProbe(t, p, "tok")
	_, err := sw.Apps()
	if err == nil {
		t.Fatal("a failed envelope was read as a success")
	}
	if !contains([]string{err.Error()}, "this application was withdrawn") {
		t.Errorf("the shelf said %q, want the service's own reason", err)
	}
}
