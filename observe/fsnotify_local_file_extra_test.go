package observe

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
)

func newLocalFileTestOption(path string) Option {
	return Option{
		Identity: identity.Identity{
			Url: identity.Uri{
				Type: identity.LocalFileType,
				Path: path,
			},
		},
	}
}

func TestLocalFileObserverRejectsRepeatedBootstrap(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")

	if err := os.WriteFile(path, []byte("v1"), 0600); err != nil {
		t.Fatal(err)
	}

	o := NewLocalFileObserver()
	option := newLocalFileTestOption(path)

	content, st := o.Bootstrap(option)
	if !st.Ok() {
		t.Fatalf("first bootstrap: %v", st)
	}
	if content != "v1" {
		t.Fatalf("content = %q, want %q", content, "v1")
	}

	if _, st := o.Bootstrap(option); st.Ok() {
		t.Fatal("second bootstrap succeeded, want failure")
	}
}

func TestLocalFileObserverBootstrapEmptyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.yaml")

	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}

	o := NewLocalFileObserver()

	content, st := o.Bootstrap(newLocalFileTestOption(path))
	if !st.Ok() {
		t.Fatalf("bootstrap empty file: %v", st)
	}

	if content != "" {
		t.Fatalf("content = %q, want empty string", content)
	}

	if st := o.ApplyStandard(Item{
		Standard:  "",
		NewConfig: "",
	}); !st.Ok() {
		t.Fatalf("apply empty standard: %v", st)
	}
}

func TestLocalFileObserverRejectsNilReceiver(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")

	if err := os.WriteFile(path, []byte("v1"), 0600); err != nil {
		t.Fatal(err)
	}

	o := NewLocalFileObserver()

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
		t.Fatal("Start(nil) succeeded, want failure")
	}
}

func TestLocalFileObserverDoesNotNotifyUnchangedContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")

	if err := os.WriteFile(path, []byte("v1"), 0600); err != nil {
		t.Fatal(err)
	}

	o := NewLocalFileObserver()

	if _, st := o.Bootstrap(newLocalFileTestOption(path)); !st.Ok() {
		t.Fatalf("bootstrap: %v", st)
	}

	if st := o.ApplyStandard(Item{
		Standard:  "",
		NewConfig: "v1",
	}); !st.Ok() {
		t.Fatalf("apply standard: %v", st)
	}

	var calls atomic.Int32

	r := &testReceiver{
		receive: func(Item) status.Status {
			calls.Add(1)
			return status.OkStatus()
		},
	}

	if st := o.Start(r); !st.Ok() {
		t.Fatalf("start: %v", st)
	}
	defer o.Stop()

	// Give the initial poll time to finish.
	time.Sleep(100 * time.Millisecond)

	// Writing the same content should not produce a configuration update.
	if err := os.WriteFile(path, []byte("v1"), 0600); err != nil {
		t.Fatal(err)
	}

	time.Sleep(200 * time.Millisecond)

	if got := calls.Load(); got != 0 {
		t.Fatalf("receiver called %d times, want 0", got)
	}
}

func TestLocalFileObserverRecoversAfterFileDeletion(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	if err := os.WriteFile(path, []byte("v1"), 0600); err != nil {
		t.Fatal(err)
	}

	o := NewLocalFileObserver()

	if _, st := o.Bootstrap(newLocalFileTestOption(path)); !st.Ok() {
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

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	waitFor(t, time.Second, func() bool {
		_, err := os.Stat(path)
		return os.IsNotExist(err)
	})

	// Write to a temporary file first, then atomically replace the target.
	tmpPath := filepath.Join(dir, "config.yaml.tmp")

	if err := os.WriteFile(tmpPath, []byte("v2"), 0600); err != nil {
		t.Fatal(err)
	}

	if err := os.Rename(tmpPath, path); err != nil {
		t.Fatal(err)
	}

	select {
	case item := <-received:
		if item.Standard != "v1" {
			t.Fatalf("Standard = %q, want %q", item.Standard, "v1")
		}
		if item.NewConfig != "v2" {
			t.Fatalf("NewConfig = %q, want %q", item.NewConfig, "v2")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("observer did not detect configuration after file recreation")
	}

	waitFor(t, time.Second, func() bool {
		return o.Standard() == "v2"
	})
}

func TestLocalFileObserverRejectsSecondStart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")

	if err := os.WriteFile(path, []byte("v1"), 0600); err != nil {
		t.Fatal(err)
	}

	o := NewLocalFileObserver()

	if _, st := o.Bootstrap(newLocalFileTestOption(path)); !st.Ok() {
		t.Fatalf("bootstrap: %v", st)
	}

	if st := o.ApplyStandard(Item{
		Standard:  "",
		NewConfig: "v1",
	}); !st.Ok() {
		t.Fatalf("apply standard: %v", st)
	}

	r := &testReceiver{
		receive: func(Item) status.Status {
			return status.OkStatus()
		},
	}

	if st := o.Start(r); !st.Ok() {
		t.Fatalf("first start: %v", st)
	}
	defer o.Stop()

	if st := o.Start(r); st.Ok() {
		t.Fatal("second Start succeeded, want failure")
	}
}
