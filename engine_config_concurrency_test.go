package kconfig

import (
	"fmt"
	"sync"
	"testing"

	"github.com/kumo-go/kconfig/engine"
)

func TestEngineConfigConcurrentReadOnlyAccess(t *testing.T) {
	v := engine.New()
	v.Set("server.host", "localhost")
	v.Set("server.port", 8080)
	v.Set("server.enabled", true)

	cfg := newEngineConfig(v, "test")

	const workers = 16
	const iterations = 100

	var wg sync.WaitGroup
	errors := make(chan string, workers*iterations)

	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for i := 0; i < iterations; i++ {
				host, st := cfg.GetString("server.host")
				if !st.Ok() || host != "localhost" {
					errors <- fmt.Sprintf("GetString: value=%q status=%v", host, st)
				}

				port, st := cfg.GetInt("server.port")
				if !st.Ok() || port != 8080 {
					errors <- fmt.Sprintf("GetInt: value=%d status=%v", port, st)
				}

				enabled, st := cfg.GetBool("server.enabled")
				if !st.Ok() || !enabled {
					errors <- fmt.Sprintf("GetBool: value=%v status=%v", enabled, st)
				}

				if !cfg.Exists("server.host") {
					errors <- "Exists returned false for server.host"
				}
			}
		}()
	}

	wg.Wait()
	close(errors)

	for err := range errors {
		t.Error(err)
	}
}
