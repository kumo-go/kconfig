package observe

import (
	"sync"
	"testing"
	"time"

	"github.com/kumo-go/status"
)

type testReceiver struct {
	receive func(Item) status.Status
}

func (r *testReceiver) ReceiveItem(item Item) status.Status {
	return r.receive(item)
}

func waitFor(t *testing.T, timeout time.Duration, fn func() bool) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if fn() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}

	t.Fatal("condition was not met before timeout")
}

func TestWorkerReceiveAndCommit(t *testing.T) {
	w := newWorker()

	if st := w.applyStandard(Item{Standard: "", NewConfig: "v1"}); !st.Ok() {
		t.Fatalf("apply initial standard: %v", st)
	}

	received := make(chan Item, 1)
	r := &testReceiver{
		receive: func(item Item) status.Status {
			received <- item
			return status.OkStatus()
		},
	}

	if st := w.start(r); !st.Ok() {
		t.Fatalf("start worker: %v", st)
	}
	defer w.stop()

	if st := w.enqueue(Item{
		Standard:  "ignored-by-worker",
		NewConfig: "v2",
		Version:   1,
	}); !st.Ok() {
		t.Fatalf("enqueue: %v", st)
	}

	select {
	case item := <-received:
		if item.Standard != "v1" {
			t.Fatalf("received Standard = %q, want %q", item.Standard, "v1")
		}
		if item.NewConfig != "v2" {
			t.Fatalf("received NewConfig = %q, want %q", item.NewConfig, "v2")
		}
		if item.Version != 1 {
			t.Fatalf("received Version = %d, want 1", item.Version)
		}
	case <-time.After(time.Second):
		t.Fatal("receiver was not called")
	}

	waitFor(t, time.Second, func() bool {
		return w.getStandard() == "v2"
	})
}

func TestWorkerReceiverFailureDoesNotCommit(t *testing.T) {
	w := newWorker()

	if st := w.applyStandard(Item{Standard: "", NewConfig: "v1"}); !st.Ok() {
		t.Fatalf("apply initial standard: %v", st)
	}

	received := make(chan struct{}, 1)
	r := &testReceiver{
		receive: func(Item) status.Status {
			received <- struct{}{}
			return status.AbortedErrorf("reject update")
		},
	}

	if st := w.start(r); !st.Ok() {
		t.Fatalf("start worker: %v", st)
	}
	defer w.stop()

	if st := w.enqueue(Item{NewConfig: "v2"}); !st.Ok() {
		t.Fatalf("enqueue: %v", st)
	}

	select {
	case <-received:
	case <-time.After(time.Second):
		t.Fatal("receiver was not called")
	}

	time.Sleep(50 * time.Millisecond)

	if got := w.getStandard(); got != "v1" {
		t.Fatalf("Standard = %q, want %q after receiver failure", got, "v1")
	}
}

func TestWorkerApplyStandardDuringReceive(t *testing.T) {
	w := newWorker()

	if st := w.applyStandard(Item{Standard: "", NewConfig: "v1"}); !st.Ok() {
		t.Fatalf("apply initial standard: %v", st)
	}

	enteredFirst := make(chan struct{})
	releaseFirst := make(chan struct{})
	enteredSecond := make(chan struct{})
	releaseSecond := make(chan struct{})

	var releaseFirstOnce sync.Once
	var releaseSecondOnce sync.Once

	defer releaseFirstOnce.Do(func() {
		close(releaseFirst)
	})
	defer releaseSecondOnce.Do(func() {
		close(releaseSecond)
	})

	var calls int

	r := &testReceiver{
		receive: func(Item) status.Status {
			calls++

			switch calls {
			case 1:
				close(enteredFirst)
				<-releaseFirst
			case 2:
				close(enteredSecond)
				<-releaseSecond
			}

			return status.OkStatus()
		},
	}

	if st := w.start(r); !st.Ok() {
		t.Fatalf("start worker: %v", st)
	}
	defer w.stop()

	if st := w.enqueue(Item{NewConfig: "event-update"}); !st.Ok() {
		t.Fatalf("enqueue first event: %v", st)
	}

	select {
	case <-enteredFirst:
	case <-time.After(time.Second):
		t.Fatal("first receiver did not start")
	}

	if st := w.applyStandard(Item{
		Standard:  "v1",
		NewConfig: "manual-update",
	}); !st.Ok() {
		t.Fatalf("apply concurrent standard: %v", st)
	}

	// Queue a second event as a synchronization barrier.
	// The worker cannot process it until the first event has completed.
	if st := w.enqueue(Item{NewConfig: "verification-update"}); !st.Ok() {
		t.Fatalf("enqueue second event: %v", st)
	}

	releaseFirstOnce.Do(func() {
		close(releaseFirst)
	})

	select {
	case <-enteredSecond:
	case <-time.After(time.Second):
		t.Fatal("second receiver did not start")
	}

	// The first event has now completed. Its stale result must not
	// overwrite the manually committed standard.
	if got := w.getStandard(); got != "manual-update" {
		t.Fatalf(
			"Standard = %q, want %q; worker overwrote a newer standard",
			got,
			"manual-update",
		)
	}

	releaseSecondOnce.Do(func() {
		close(releaseSecond)
	})
}

func TestWorkerStopAndRestart(t *testing.T) {
	w := newWorker()

	if st := w.applyStandard(Item{Standard: "", NewConfig: "v1"}); !st.Ok() {
		t.Fatalf("apply initial standard: %v", st)
	}

	var mu sync.Mutex
	var received []Item

	newReceiver := func() *testReceiver {
		return &testReceiver{
			receive: func(item Item) status.Status {
				mu.Lock()
				received = append(received, item)
				mu.Unlock()
				return status.OkStatus()
			},
		}
	}

	if st := w.start(newReceiver()); !st.Ok() {
		t.Fatalf("start worker: %v", st)
	}

	if st := w.enqueue(Item{NewConfig: "v2"}); !st.Ok() {
		t.Fatalf("enqueue first update: %v", st)
	}

	waitFor(t, time.Second, func() bool {
		return w.getStandard() == "v2"
	})

	if st := w.stop(); !st.Ok() {
		t.Fatalf("stop worker: %v", st)
	}

	if st := w.start(newReceiver()); !st.Ok() {
		t.Fatalf("restart worker: %v", st)
	}
	defer w.stop()

	if st := w.enqueue(Item{NewConfig: "v3"}); !st.Ok() {
		t.Fatalf("enqueue second update: %v", st)
	}

	waitFor(t, time.Second, func() bool {
		return w.getStandard() == "v3"
	})

	mu.Lock()
	defer mu.Unlock()

	if len(received) != 2 {
		t.Fatalf("receiver called %d times, want 2", len(received))
	}
}
