package espn

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// testClient returns a Client that talks to a server on this PC instead of
// ESPN.
func testClient(t *testing.T, answer http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(answer)
	t.Cleanup(srv.Close)
	c := NewClient()
	c.url = srv.URL
	return c
}

var christmas = time.Date(2025, time.December, 25, 23, 0, 0, 0, time.FixedZone("Eastern", -5*60*60))

func TestGames(t *testing.T) {
	body := sample(t, "overtime.json")
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.RawQuery != "dates=20251225" {
			t.Errorf("got %s %q", r.Method, r.URL.RawQuery)
		}
		for name := range r.Header {
			if name != "User-Agent" && name != "Accept-Encoding" && name != "Connection" {
				t.Errorf("sent an unexpected header, %s", name)
			}
		}
		w.Write(body)
	})
	list, skipped, err := c.Games(context.Background(), christmas)
	if len(list) != 5 || skipped != 0 || err != nil {
		t.Errorf("got %d games, %d skipped, error %v; want 5 games", len(list), skipped, err)
	}
}

func TestGamesBadStatus(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"events":[]}`, http.StatusServiceUnavailable)
	})
	if _, _, err := c.Games(context.Background(), christmas); err == nil {
		t.Error("no error for a 503")
	}
}

func TestGamesDoesNotFollowRedirects(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/elsewhere" {
			t.Error("followed the redirect")
		}
		http.Redirect(w, r, "/elsewhere", http.StatusFound)
	})
	if _, _, err := c.Games(context.Background(), christmas); err == nil {
		t.Error("no error for a redirect")
	}
}

// Over HTTP/2, which the feed uses, a dead connection would keep being reused.
func TestGamesConnectsEachTime(t *testing.T) {
	var from []string
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ProtoMajor != 2 {
			t.Errorf("got %s, want HTTP/2", r.Proto)
		}
		from = append(from, r.RemoteAddr)
		w.Write([]byte(`{"events":[]}`))
	}))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()

	c := NewClient()
	c.url = srv.URL
	// Trust the test server's certificate.
	c.http.Transport.(*http.Transport).TLSClientConfig = srv.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	for range 2 {
		if _, _, err := c.Games(context.Background(), christmas); err != nil {
			t.Fatal(err)
		}
	}
	if len(from) != 2 || from[0] == from[1] {
		t.Errorf("requests came from %v, want two connections", from)
	}
}

func TestGamesTimesOut(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done() // never answers
	})
	if c.http.Timeout != timeout {
		t.Errorf("NewClient's timeout is %v", c.http.Timeout)
	}
	c.http.Timeout = 50 * time.Millisecond
	if _, _, err := c.Games(context.Background(), christmas); err == nil {
		t.Error("no error for a server that never answers")
	}
}
