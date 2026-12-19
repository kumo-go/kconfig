package engine

import (
	"errors"
	"os"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// errorFs wraps an afero filesystem and makes Stat fail with a fixed error.
type errorFs struct {
	afero.Fs
	statErr error
}

func (fs *errorFs) Stat(_ string) (os.FileInfo, error) {
	return nil, fs.statErr
}

func TestExists(t *testing.T) {
	t.Run("FileExists", func(t *testing.T) {
		fs := afero.NewMemMapFs()
		require.NoError(t, afero.WriteFile(fs, "/config.yaml", []byte("foo: bar"), 0o644))

		b, st := exists(fs, "/config.yaml")
		require.True(t, st.Ok(), "unexpected status: %v", st)
		assert.True(t, b)
	})

	t.Run("DirectoryIsNotAFile", func(t *testing.T) {
		fs := afero.NewMemMapFs()
		require.NoError(t, fs.Mkdir("/dir", 0o755))

		b, st := exists(fs, "/dir")
		require.True(t, st.Ok(), "unexpected status: %v", st)
		assert.False(t, b)
	})

	t.Run("FileMissing", func(t *testing.T) {
		fs := afero.NewMemMapFs()

		b, st := exists(fs, "/missing.yaml")
		require.True(t, st.Ok(), "unexpected status: %v", st)
		assert.False(t, b)
	})

	t.Run("StatError", func(t *testing.T) {
		cause := errors.New("boom")
		fs := &errorFs{Fs: afero.NewMemMapFs(), statErr: cause}

		b, st := exists(fs, "/config.yaml")
		require.False(t, st.Ok())
		assert.True(t, st.IsInternalError())
		assert.Contains(t, st.Error(), "boom")
		assert.False(t, b)
	})
}
