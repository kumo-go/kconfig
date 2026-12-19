package engine

import (
	"github.com/kumo-go/status"
	"github.com/spf13/afero"
)

// WithFinder sets a custom [Finder].
func WithFinder(f Finder) Option {
	return optionFunc(func(v *Engine) {
		if f == nil {
			return
		}

		v.finder = f
	})
}

// Finder looks for files and directories in an [afero.Fs] filesystem.
type Finder interface {
	Find(fsys afero.Fs) ([]string, status.Status)
}

// Finders combines multiple finders into one.
func Finders(finders ...Finder) Finder {
	return &combinedFinder{finders: finders}
}

// combinedFinder is a Finder that combines multiple finders.
type combinedFinder struct {
	finders []Finder
}

// Find implements the [Finder] interface.
func (c *combinedFinder) Find(fsys afero.Fs) ([]string, status.Status) {
	var results []string
	var multi status.MultiStatus

	for _, finder := range c.finders {
		if finder == nil {
			continue
		}

		r, st := finder.Find(fsys)
		if !st.Ok() {
			multi.Append(st)
			continue
		}

		results = append(results, r...)
	}

	if multi.Ok() {
		return results, status.OkStatus()
	}

	_, first, _ := multi.FirstError()
	return results, status.Wrap(first.Code(), multi.Error(), multi)
}
