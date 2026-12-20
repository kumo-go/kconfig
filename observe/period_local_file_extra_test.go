package observe

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kumo-go/status"
)

func TestPeriodLocalObserverRejectsShortInterval(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("v1"), 0600); err != nil {
		t.Fatal(err)
	}

	o := NewPeriodLocalObserver()

	_, st := o.Bootstrap(Option{
		Identity: newLocalFileTestOption(path).Identity,
		Interval: 100 * time.Millisecond,
	})
	if st.Ok() {
		t.Fatal("Bootstrap succeeded with an interval below the minimum")
	}
}

func TestPeriodLocalObserverBootstrapEmptyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}

	o := NewPeriodLocalObserver()

	content, st := o.Bootstrap(newLocalFileTestOption(path))
	if !st.Ok() {
		t.Fatalf("bootstrap: %v", st)
	}
	if content != "" {
		t.Fatalf("Bootstrap content = %q, want empty", content)
	}
}

func TestPeriodLocalObserverRejectsNilReceiver(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("v1"), 0600); err != nil {
		t.Fatal(err)
	}

	o := NewPeriodLocalObserver()

	if _, st := o.Bootstrap(newLocalFileTestOption(path)); !st.Ok() {
		t.Fatalf("bootstrap: %v", st)
	}

	if st := o.ApplyStandard(Item{
		Standard:  "",
		NewConfig: "v1",
	}); !st.Ok() {
		t.Fatalf("apply standard: %v", st)
	}

	if st := o.Start(nil); st.Ok() {
		t.Fatal("Start succeeded with a nil receiver")
	}
}

func TestPeriodLocalObserverDoesNotNotifyUnchangedContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("v1"), 0600); err != nil {
		t.Fatal(err)
	}

	o := NewPeriodLocalObserver()

	if _, st := o.Bootstrap(Option{
		Identity: newLocalFileTestOption(path).Identity,
		Interval: 500 * time.Millisecond,
	}); !st.Ok() {
		t.Fatalf("bootstrap: %v", st)
	}

	if st := o.ApplyStandard(Item{
		Standard:  "",
		NewConfig: "v1",
	}); !st.Ok() {
		t.Fatalf("apply standard: %v", st)
	}

	received := make(chan Item, 4)
	r := &testReceiver{
		receive: func(item Item) status.Status {
			received <- item
			return status.OkStatus()
		},
	}

	if st := o.Start(r); !st.Ok() {
		t.Fatalf("start: %v", st)
	}
	defer o.Stop()

	select {
	case item := <-received:
		t.Fatalf("unexpected notification: %+v", item)
	case <-time.After(1200 * time.Millisecond):
	}
}

func TestPeriodLocalObserverDropsFailedUpdateAndContinues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("v1"), 0600); err != nil {
		t.Fatal(err)
	}

	o := NewPeriodLocalObserver()

	if _, st := o.Bootstrap(Option{
		Identity: newLocalFileTestOption(path).Identity,
		Interval: 500 * time.Millisecond,
	}); !st.Ok() {
		t.Fatalf("bootstrap: %v", st)
	}

	if st := o.ApplyStandard(Item{
		Standard:  "",
		NewConfig: "v1",
	}); !st.Ok() {
		t.Fatalf("apply standard: %v", st)
	}

	received := make(chan Item, 4)
	var calls atomic.Int32

	r := &testReceiver{
		receive: func(item Item) status.Status {
			received <- item

			if calls.Add(1) == 1 {
				return status.AbortedErrorf("reject update")
			}

			return status.OkStatus()
		},
	}

	if st := o.Start(r); !st.Ok() {
		t.Fatalf("start: %v", st)
	}
	defer o.Stop()

	// The first update is rejected by the receiver.
	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, []byte("v2"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		t.Fatal(err)
	}

	select {
	case item := <-received:
		if item.NewConfig != "v2" {
			t.Fatalf("NewConfig = %q, want %q", item.NewConfig, "v2")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("observer did not deliver the first update")
	}

	if got := o.Standard(); got != "v1" {
		t.Fatalf("Standard = %q after failed update, want %q", got, "v1")
	}

	// A failed update is discarded; it must not be retried.
	select {
	case item := <-received:
		t.Fatalf("failed update was retried: %+v", item)
	case <-time.After(1200 * time.Millisecond):
	}

	// A subsequent, different update is still delivered.
	if err := os.WriteFile(path, []byte("v3"), 0600); err != nil {
		t.Fatal(err)
	}

	select {
	case item := <-received:
		if item.Standard != "v1" {
			t.Fatalf("Standard = %q, want %q", item.Standard, "v1")
		}
		if item.NewConfig != "v3" {
			t.Fatalf("NewConfig = %q, want %q", item.NewConfig, "v3")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("observer did not deliver the subsequent update")
	}

	waitFor(t, time.Second, func() bool {
		return o.Standard() == "v3"
	})

	if got := calls.Load(); got != 2 {
		t.Fatalf("receiver calls = %d, want 2", got)
	}
}
