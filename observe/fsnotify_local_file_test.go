package observe

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
)

func TestLocalFileObserverBootstrap(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("version: 1"), 0600); err != nil {
		t.Fatal(err)
	}

	o := NewLocalFileObserver()

	content, st := o.Bootstrap(Option{
		Identity: identity.Identity{
			Url: identity.Uri{
				Type: identity.LocalFileType,
				Path: path,
			},
		},
	})
	if !st.Ok() {
		t.Fatalf("Bootstrap: %v", st)
	}
	if content != "version: 1" {
		t.Fatalf("Bootstrap content = %q", content)
	}
	if got := o.Standard(); got != "" {
		t.Fatalf("Standard before ApplyStandard = %q, want empty", got)
	}

	if st := o.ApplyStandard(Item{Standard: "", NewConfig: content}); !st.Ok() {
		t.Fatalf("ApplyStandard: %v", st)
	}
	if got := o.Standard(); got != content {
		t.Fatalf("Standard = %q, want %q", got, content)
	}
}

func TestLocalFileObserverBootstrapErrors(t *testing.T) {
	t.Run("wrong URI type", func(t *testing.T) {
		o := NewLocalFileObserver()
		_, st := o.Bootstrap(Option{})
		if st.Ok() {
			t.Fatal("Bootstrap unexpectedly succeeded")
		}
	})

	t.Run("missing file", func(t *testing.T) {
		o := NewLocalFileObserver()
		_, st := o.Bootstrap(Option{
			Identity: identity.Identity{
				Url: identity.Uri{
					Type: identity.LocalFileType,
					Path: filepath.Join(t.TempDir(), "missing.yaml"),
				},
			},
		})
		if st.Ok() {
			t.Fatal("Bootstrap unexpectedly succeeded")
		}
	})
}

func TestLocalFileObserverStartRequiresInitialization(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("v1"), 0600); err != nil {
		t.Fatal(err)
	}

	o := NewLocalFileObserver()
	_, st := o.Bootstrap(Option{
		Identity: identity.Identity{
			Url: identity.Uri{Type: identity.LocalFileType, Path: path},
		},
	})
	if !st.Ok() {
		t.Fatalf("Bootstrap: %v", st)
	}

	receiver := &testReceiver{
		receive: func(Item) status.Status { return status.OkStatus() },
	}
	if st := o.Start(receiver); st.Ok() {
		t.Fatal("Start succeeded before ApplyStandard")
	}
}

func TestLocalFileObserverDetectsWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("v1"), 0600); err != nil {
		t.Fatal(err)
	}

	o := NewLocalFileObserver()
	content, st := o.Bootstrap(Option{
		Identity: identity.Identity{
			Url: identity.Uri{Type: identity.LocalFileType, Path: path},
		},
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

	if err := os.WriteFile(path, []byte("v2"), 0600); err != nil {
		t.Fatal(err)
	}

	select {
	case item := <-received:
		if item.NewConfig != "v2" {
			t.Fatalf("NewConfig = %q, want v2", item.NewConfig)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("file update was not observed")
	}

	waitFor(t, time.Second, func() bool {
		return o.Standard() == "v2"
	})
}

func TestLocalFileObserverDetectsAtomicReplacement(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("v1"), 0600); err != nil {
		t.Fatal(err)
	}

	o := NewLocalFileObserver()
	content, st := o.Bootstrap(Option{
		Identity: identity.Identity{
			Url: identity.Uri{Type: identity.LocalFileType, Path: path},
		},
	})
	if !st.Ok() {
		t.Fatalf("Bootstrap: %v", st)
	}
	if st := o.ApplyStandard(Item{Standard: "", NewConfig: content}); !st.Ok() {
		t.Fatalf("ApplyStandard: %v", st)
	}

	received := make(chan Item, 4)
	if st := o.Start(&testReceiver{
		receive: func(item Item) status.Status {
			received <- item
			return status.OkStatus()
		},
	}); !st.Ok() {
		t.Fatalf("Start: %v", st)
	}
	defer o.Stop()

	tmp := filepath.Join(dir, "config.tmp")
	if err := os.WriteFile(tmp, []byte("v2"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, path); err != nil {
		t.Fatal(err)
	}

	select {
	case item := <-received:
		if item.NewConfig != "v2" {
			t.Fatalf("NewConfig = %q, want v2", item.NewConfig)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("atomic replacement was not observed")
	}
}

func TestLocalFileObserverResumeAfterStop(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("v1"), 0600); err != nil {
		t.Fatal(err)
	}

	o := NewLocalFileObserver()
	content, st := o.Bootstrap(Option{
		Identity: identity.Identity{
			Url: identity.Uri{Type: identity.LocalFileType, Path: path},
		},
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
