package engine

import (
	"os"
	"os/exec"
	"path"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWatchFile(t *testing.T) {
	if runtime.GOOS == "linux" {

		t.Skip("Skip test on Linux ...")
	}

	t.Run("file content changed", func(t *testing.T) {

		v, configFile := newEngineWithConfigFile(t)
		_, err := os.Stat(configFile)
		require.NoError(t, err)
		t.Logf("test config file: %s\n", configFile)
		wg := sync.WaitGroup{}
		wg.Add(1)
		var wgDoneOnce sync.Once // OnConfigChange is called twice on Windows
		v.OnConfigChange(func(_ fsnotify.Event) {
			t.Logf("config file changed")
			wgDoneOnce.Do(func() {
				wg.Done()
			})
		})
		require.True(t, v.WatchConfig().Ok(), "expected WatchConfig to succeed")

		err = os.WriteFile(configFile, []byte("foo: baz\n"), 0o640)
		wg.Wait()

		require.NoError(t, err)
		assert.Equal(t, "baz", v.Get("foo"))
	})

	t.Run("link to real file changed (à la Kubernetes)", func(t *testing.T) {

		if runtime.GOOS != "linux" {
			t.Skipf("Skipping test as symlink replacements don't work on non-linux environment...")
		}
		v, watchDir, _ := newEngineWithSymlinkedConfigFile(t)
		wg := sync.WaitGroup{}
		v.WatchConfig()
		v.OnConfigChange(func(_ fsnotify.Event) {
			t.Logf("config file changed")
			wg.Done()
		})
		wg.Add(1)

		dataDir2 := path.Join(watchDir, "data2")
		err := os.Mkdir(dataDir2, 0o777)
		require.NoError(t, err)
		configFile2 := path.Join(dataDir2, "config.yaml")
		err = os.WriteFile(configFile2, []byte("foo: baz\n"), 0o640)
		require.NoError(t, err)

		err = exec.Command("ln", "-sfn", dataDir2, path.Join(watchDir, "data")).Run()
		require.NoError(t, err)
		wg.Wait()

		require.NoError(t, err)
		assert.Equal(t, "baz", v.Get("foo"))
	})
}

func TestWatchConfigStartError(t *testing.T) {
	v := New()

	// No config file configured: getConfigFile must fail and WatchConfig
	// must report it instead of exiting the process.
	st := v.WatchConfig()
	require.False(t, st.Ok())
	assert.True(t, st.IsNotFoundError())
}

func TestUnwatchConfig(t *testing.T) {
	v, configFile := newEngineWithConfigFile(t)

	changed := make(chan struct{}, 16)
	v.OnConfigChange(func(_ fsnotify.Event) {
		select {
		case changed <- struct{}{}:
		default:
		}
	})

	require.True(t, v.WatchConfig().Ok())

	// Stop the watcher, then rewrite the file.
	require.True(t, v.UnwatchConfig().Ok())

	err := os.WriteFile(configFile, []byte("foo: stopped\n"), 0o640)
	require.NoError(t, err)

	// Give the (already stopped) filesystem events a moment to prove the
	// callback is not invoked anymore.
	select {
	case <-changed:
		t.Fatal("callback invoked after UnwatchConfig")
	case <-time.After(500 * time.Millisecond):
	}

	// A second stop must be a no-op.
	require.True(t, v.UnwatchConfig().Ok())
}

func TestUnwatchConfigIdempotent(t *testing.T) {
	v, _ := newEngineWithConfigFile(t)

	require.True(t, v.UnwatchConfig().Ok())
	require.True(t, v.UnwatchConfig().Ok())
}

func TestWatchConfigRestart(t *testing.T) {
	v, configFile := newEngineWithConfigFile(t)

	var (
		mu      sync.Mutex
		calls   int
	)
	v.OnConfigChange(func(_ fsnotify.Event) {
		mu.Lock()
		calls++
		mu.Unlock()
	})

	// First watch round: one change.
	require.True(t, v.WatchConfig().Ok())
	require.NoError(t, os.WriteFile(configFile, []byte("foo: first\n"), 0o640))
	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return calls >= 1
	}, 5*time.Second, 50*time.Millisecond, "first round callback not invoked")

	// Restart: the old watcher must be stopped, no duplicate events.
	require.True(t, v.WatchConfig().Ok())
	require.NoError(t, os.WriteFile(configFile, []byte("foo: second\n"), 0o640))
	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return calls >= 2
	}, 5*time.Second, 50*time.Millisecond, "second round callback not invoked")

	// Exactly two callbacks in total: the old watcher delivered no
	// duplicate events for the second write.
	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return calls == 2
	}, 5*time.Second, 50*time.Millisecond, "duplicate callbacks detected")

	require.True(t, v.UnwatchConfig().Ok())
}
