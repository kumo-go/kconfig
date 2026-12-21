package observe

import "testing"

func TestNoopObserverStoresContent(t *testing.T) {
	o := NewNoopObserver("v1")

	if got := o.Standard(); got != "" {
		t.Fatalf("Standard before Bootstrap = %q, want empty", got)
	}

	content, st := o.Bootstrap(Option{})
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

	if st := o.ApplyStandard(Item{Standard: "stale", NewConfig: "v2"}); st.Ok() {
		t.Fatal("ApplyStandard accepted a stale standard")
	}
	if got := o.Standard(); got != "v1" {
		t.Fatalf("Standard after stale update = %q, want v1", got)
	}

	if st := o.ApplyStandard(Item{Standard: "v1", NewConfig: "v2"}); !st.Ok() {
		t.Fatalf("second ApplyStandard: %v", st)
	}
	if got := o.Standard(); got != "v2" {
		t.Fatalf("Standard = %q, want v2", got)
	}

	if st := o.Start(nil); !st.Ok() {
		t.Fatalf("Start: %v", st)
	}
	if st := o.Stop(); !st.Ok() {
		t.Fatalf("Stop: %v", st)
	}
}

func TestNoopObserverBootstrapOnce(t *testing.T) {
	o := NewNoopObserver("v1")

	if _, st := o.Bootstrap(Option{}); !st.Ok() {
		t.Fatalf("Bootstrap: %v", st)
	}
	if _, st := o.Bootstrap(Option{}); st.Ok() {
		t.Fatal("second Bootstrap succeeded")
	}

	if st := o.Start(nil); st.Ok() {
		t.Fatal("Start succeeded before ApplyStandard")
	}
}
