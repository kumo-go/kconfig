package observe

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
)

func TestPeriodLocalObserverBootstrap(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("v1"), 0600); err != nil {
		t.Fatal(err)
	}

	o := NewPeriodLocalObserver()
	content, st := o.Bootstrap(Option{
		Identity: identity.Identity{
			Url: identity.Uri{Type: identity.LocalFileType, Path: path},
		},
		Interval: 500 * time.Millisecond,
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

func TestPeriodLocalObserverBootstrapErrors(t *testing.T) {
	t.Run("wrong URI type", func(t *testing.T) {
		o := NewPeriodLocalObserver()
		_, st := o.Bootstrap(Option{})
		if st.Ok() {
			t.Fatal("Bootstrap unexpectedly succeeded")
		}
	})

	t.Run("missing file", func(t *testing.T) {
		o := NewPeriodLocalObserver()
		_, st := o.Bootstrap(Option{
			Identity: identity.Identity{
				Url: identity.Uri{
					Type: identity.LocalFileType,
					Path: filepath.Join(t.TempDir(), "missing.yaml"),
				},
			},
			Interval: 500 * time.Millisecond,
		})
		if st.Ok() {
			t.Fatal("Bootstrap unexpectedly succeeded")
		}
	})

	t.Run("interval below minimum", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.yaml")
		if err := os.WriteFile(path, []byte("v1"), 0600); err != nil {
			t.Fatal(err)
		}

		o := NewPeriodLocalObserver()
		_, st := o.Bootstrap(Option{
			Identity: identity.Identity{
				Url: identity.Uri{Type: identity.LocalFileType, Path: path},
			},
			Interval: 100 * time.Millisecond,
		})
		if st.Ok() {
			t.Fatal("Bootstrap unexpectedly accepted an interval below the minimum")
		}
	})
}

func TestPeriodLocalObserverDetectsUpdate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("v1"), 0600); err != nil {
		t.Fatal(err)
	}

	o := NewPeriodLocalObserver()
	content, st := o.Bootstrap(Option{
		Identity: identity.Identity{
			Url: identity.Uri{Type: identity.LocalFileType, Path: path},
		},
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
			t.Fatalf("NewConfig = %q, want v2", item.NewConfig)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("periodic observer did not detect file update")
	}

	waitFor(t, time.Second, func() bool {
		return o.Standard() == "v2"
	})
}

func TestPeriodLocalObserverResumeAfterStop(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("v1"), 0600); err != nil {
		t.Fatal(err)
	}

	o := NewPeriodLocalObserver()
	content, st := o.Bootstrap(Option{
		Identity: identity.Identity{
			Url: identity.Uri{Type: identity.LocalFileType, Path: path},
		},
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

	if err := os.WriteFile(path, []byte("v2"), 0600); err != nil {
		t.Fatal(err)
	}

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
		t.Fatal("change made while stopped was not detected after restart")
	}
}
