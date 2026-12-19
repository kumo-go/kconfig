package engine

import (
	"testing"

	"github.com/kumo-go/status"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type finderStub struct {
	results []string
	status  status.Status
}

func (f finderStub) Find(_ afero.Fs) ([]string, status.Status) {
	return f.results, f.status
}

func TestFinders(t *testing.T) {
	finder := Finders(
		finderStub{
			results: []string{
				"/home/user/.viper.yaml",
			},
		},
		finderStub{
			results: []string{
				"/etc/viper/config.yaml",
			},
		},
	)

	results, st := finder.Find(afero.NewMemMapFs())
	require.True(t, st.Ok(), "unexpected status: %v", st)

	expected := []string{
		"/home/user/.viper.yaml",
		"/etc/viper/config.yaml",
	}

	assert.Equal(t, expected, results)
}

func TestFindersAggregatesErrorsAndKeepsSuccessfulResults(t *testing.T) {
	first := status.NotFoundErrorf("first finder failed")
	second := status.InvalidArgumentErrorf("second finder failed")

	finder := Finders(
		finderStub{
			results: []string{"/first"},
			status:  first,
		},
		finderStub{
			results: []string{"/successful"},
			status:  status.OkStatus(),
		},
		finderStub{
			results: []string{"/second"},
			status:  second,
		},
	)

	results, st := finder.Find(afero.NewMemMapFs())

	require.False(t, st.Ok())
	require.Equal(t, first.Code(), st.Code())
	require.Equal(t, []string{"/successful"}, results)

	cause, ok := st.Unwrap().(status.MultiStatus)
	require.True(t, ok, "expected MultiStatus cause")
	require.Equal(t, 2, cause.Len())

	_, firstFailure, found := cause.FirstError()
	require.True(t, found)
	require.Equal(t, first.Code(), firstFailure.Code())
}

func TestFindersWithoutErrors(t *testing.T) {
	finder := Finders(
		finderStub{results: []string{"/one"}},
		finderStub{results: []string{"/two"}},
	)

	results, st := finder.Find(afero.NewMemMapFs())

	require.True(t, st.Ok(), "unexpected status: %v", st)
	assert.Equal(t, []string{"/one", "/two"}, results)
}

func TestFindersWithNoFinders(t *testing.T) {
	results, st := Finders().Find(afero.NewMemMapFs())

	require.True(t, st.Ok(), "unexpected status: %v", st)
	assert.Empty(t, results)
}
