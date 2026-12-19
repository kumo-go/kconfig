package observe

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kumo-go/status"
)

func TestHTTPObserverDropsFailedUpdateAndContinues(t *testing.T) {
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

	if st := o.ApplyStandard(Item{
		Standard:  "",
		NewConfig: content,
	}); !st.Ok() {
		t.Fatalf("ApplyStandard: %v", st)
	}

	var calls atomic.Int32
	received := make(chan Item, 2)

	receiver := &testReceiver{
		receive: func(item Item) status.Status {
			if calls.Add(1) == 1 {
				return status.AbortedErrorf("reject update")
			}

			received <- item
			return status.OkStatus()
		},
	}

	if st := o.Start(receiver); !st.Ok() {
		t.Fatalf("Start: %v", st)
	}
	defer o.Stop()

	current.Store("v2")

	waitFor(t, 3*time.Second, func() bool {
		return calls.Load() == 1
	})

	// A failed update must not change the committed standard.
	if got := o.Standard(); got != "v1" {
		t.Fatalf("Standard after failed update = %q, want v1", got)
	}

	// The failed event must not be retried.
	time.Sleep(1200 * time.Millisecond)

	if got := calls.Load(); got != 1 {
		t.Fatalf("ReceiveItem calls = %d, want 1; failed event was retried", got)
	}

	// A new source update must still be processed.
	current.Store("v3")

	select {
	case item := <-received:
		if item.Standard != "v1" {
			t.Fatalf("Standard = %q, want v1", item.Standard)
		}
		if item.NewConfig != "v3" {
			t.Fatalf("NewConfig = %q, want v3", item.NewConfig)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("HTTP observer did not process the next configuration update")
	}

	waitFor(t, time.Second, func() bool {
		return o.Standard() == "v3"
	})

	if got := calls.Load(); got != 2 {
		t.Fatalf("ReceiveItem calls = %d, want 2", got)
	}
}
