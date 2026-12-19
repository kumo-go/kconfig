package observe

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
)

func httpTestIdentity(t *testing.T, rawURL string) identity.Identity {
	t.Helper()

	id, err := identity.NewIdentity(rawURL)
	if err != nil {
		t.Fatalf("NewIdentity(%q): %v", rawURL, err)
	}
	return *id
}

func TestHTTPObserverBootstrapAndApplyStandard(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("v1"))
	}))
	defer server.Close()

	o := NewHTTPObserver()
	content, st := o.Bootstrap(Option{
		Identity: httpTestIdentity(t, server.URL),
	})
	if !st.Ok() {
		t.Fatalf("Bootstrap: %v", st)
	}
	if content != "v1" {
		t.Fatalf("content = %q, want v1", content)
	}
	if got := o.Standard(); got != "" {
		t.Fatalf("Standard before ApplyStandard = %q, want empty", got)
	}

	if st := o.ApplyStandard(Item{Standard: "", NewConfig: content}); !st.Ok() {
		t.Fatalf("ApplyStandard: %v", st)
	}
	if got := o.Standard(); got != "v1" {
		t.Fatalf("Standard = %q, want v1", got)
	}
}

func TestHTTPObserverBootstrapRequiresHTTPIdentity(t *testing.T) {
	o := NewHTTPObserver()

	_, st := o.Bootstrap(Option{})
	if st.Ok() {
		t.Fatal("Bootstrap unexpectedly accepted an empty identity")
	}
}

func TestHTTPObserverBootstrapRejectsBadResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	o := NewHTTPObserver()
	_, st := o.Bootstrap(Option{
		Identity: httpTestIdentity(t, server.URL),
	})
	if st.Ok() {
		t.Fatal("Bootstrap unexpectedly accepted HTTP 503")
	}
}

func TestHTTPObserverSendsHeadersAndBasicAuth(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Config-Token"); got != "test-token" {
			http.Error(w, "missing custom header", http.StatusUnauthorized)
			return
		}

		username, password, ok := r.BasicAuth()
		if !ok || username != "config-user" || password != "config-pass" {
			http.Error(w, "invalid basic auth", http.StatusUnauthorized)
			return
		}

		_, _ = w.Write([]byte("v1"))
	}))
	defer server.Close()

	id := httpTestIdentity(t, server.URL)
	id.Url.Userinfo = url.UserPassword("config-user", "config-pass")

	o := NewHTTPObserver()
	content, st := o.Bootstrap(Option{
		Identity: id,
		HTTP: HTTPOption{
			Headers: http.Header{
				"X-Config-Token": []string{"test-token"},
			},
		},
	})
	if !st.Ok() {
		t.Fatalf("Bootstrap: %v", st)
	}
	if content != "v1" {
		t.Fatalf("content = %q, want v1", content)
	}
}

func TestHTTPObserverRejectsTLSOptionForHTTP(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("v1"))
	}))
	defer server.Close()

	o := NewHTTPObserver()
	_, st := o.Bootstrap(Option{
		Identity: httpTestIdentity(t, server.URL),
		HTTP: HTTPOption{
			TLS: &tls.Config{},
		},
	})
	if st.Ok() {
		t.Fatal("Bootstrap unexpectedly accepted TLS config for HTTP")
	}
}

func TestHTTPObserverDetectsUpdate(t *testing.T) {
	var current atomic.Value
	current.Store("v1")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(current.Load().(string)))
	}))
	defer server.Close()

	o := NewHTTPObserver()
	content, st := o.Bootstrap(Option{
		Identity: httpTestIdentity(t, server.URL),
		Interval: 500 * time.Millisecond,
	})
	if !st.Ok() {
		t.Fatalf("Bootstrap: %v", st)
	}
	if st := o.ApplyStandard(Item{Standard: "", NewConfig: content}); !st.Ok() {
		t.Fatalf("ApplyStandard: %v", st)
	}

	received := make(chan Item, 4)
	receiver := &testReceiver{
		receive: func(item Item) status.Status {
			received <- item
			return status.OkStatus()
		},
	}

	if st := o.Start(receiver); !st.Ok() {
		t.Fatalf("Start: %v", st)
	}
	defer o.Stop()

	current.Store("v2")

	select {
	case item := <-received:
		if item.NewConfig != "v2" {
			t.Fatalf("NewConfig = %q, want v2", item.NewConfig)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("HTTP observer did not detect configuration update")
	}

	waitFor(t, time.Second, func() bool {
		return o.Standard() == "v2"
	})
}

func TestHTTPObserverResumeAfterStop(t *testing.T) {
	var current atomic.Value
	current.Store("v1")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(current.Load().(string)))
	}))
	defer server.Close()

	o := NewHTTPObserver()
	content, st := o.Bootstrap(Option{
		Identity: httpTestIdentity(t, server.URL),
		Interval: 500 * time.Millisecond,
	})
	if !st.Ok() {
		t.Fatalf("Bootstrap: %v", st)
	}
	if st := o.ApplyStandard(Item{Standard: "", NewConfig: content}); !st.Ok() {
		t.Fatalf("ApplyStandard: %v", st)
	}

	received := make(chan Item, 4)
	receiver := &testReceiver{
		receive: func(item Item) status.Status {
			received <- item
			return status.OkStatus()
		},
	}

	if st := o.Start(receiver); !st.Ok() {
		t.Fatalf("Start: %v", st)
	}
	if st := o.Stop(); !st.Ok() {
		t.Fatalf("Stop: %v", st)
	}

	current.Store("v2")

	if st := o.Start(receiver); !st.Ok() {
		t.Fatalf("Start after Stop: %v", st)
	}
	defer o.Stop()

	select {
	case item := <-received:
		if item.NewConfig != "v2" {
			t.Fatalf("NewConfig = %q, want v2", item.NewConfig)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("HTTP observer did not detect change after restart")
	}
}
