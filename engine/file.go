package engine

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
	"github.com/sagikazarmark/locafero"
	"github.com/spf13/afero"
)

// ExperimentalFinder tells Engine to use the new Finder interface for finding configuration files.
func ExperimentalFinder() Option {
	return optionFunc(func(v *Engine) {
		v.experimentalFinder = true
	})
}

// locaferoFinderStatusAdapter adapts locafero.Finder to the Status-based Finder interface.
type locaferoFinderStatusAdapter struct {
	finder locafero.Finder
}

func (a locaferoFinderStatusAdapter) Find(fsys afero.Fs) ([]string, status.Status) {
	results, err := a.finder.Find(fsys)
	if err != nil {
		return nil, status.UnknownWrap(err.Error(), err)
	}

	return results, status.OkStatus()
}

// Search for a config file.
func (v *Engine) findConfigFile() (string, status.Status) {
	finder := v.finder

	if finder == nil && v.experimentalFinder {
		var names []string

		if v.configType != identity.AutoDetectType {
			names = locafero.NameWithOptionalExtensions(v.configName, SupportedExts...)
		} else {
			names = locafero.NameWithExtensions(v.configName, SupportedExts...)
		}

		finder = locaferoFinderStatusAdapter{
			finder: locafero.Finder{
				Paths: v.configPaths,
				Names: names,
				Type:  locafero.FileTypeFile,
			},
		}
	}

	if finder != nil {
		return v.findConfigFileWithFinder(finder)
	}

	return v.findConfigFileOld()
}

func (v *Engine) findConfigFileWithFinder(finder Finder) (string, status.Status) {
	results, st := finder.Find(v.fs)
	if !st.Ok() {
		return "", st
	}

	if len(results) == 0 {
		return "", ConfigFileNotFoundError(v.configName, fmt.Sprintf("%s", v.configPaths))
	}

	// We call clean on the final result to ensure that the path is in its canonical form.
	// This is mostly for consistent path handling and to make sure tests pass.
	return results[0], status.OkStatus()
}

// Search all configPaths for any config file.
// Returns the first path that exists (and is a config file).
func (v *Engine) findConfigFileOld() (string, status.Status) {
	v.logger.Info("searching for config in paths", "paths", v.configPaths)

	for _, cp := range v.configPaths {
		file := v.searchInPath(cp)
		if file != "" {
			return file, status.OkStatus()
		}
	}

	return "", ConfigFileNotFoundError(v.configName, fmt.Sprintf("%s", v.configPaths))
}

func (v *Engine) searchInPath(in string) (filename string) {
	v.logger.Debug("searching for config in path", "path", in)
	for _, ext := range SupportedExts {
		candidate := filepath.Join(in, v.configName+"."+ext)
		v.logger.Debug("checking if file exists", "file", candidate)
		if b, st := exists(v.fs, candidate); b {
			v.logger.Debug("found file", "file", candidate)
			return candidate
		} else if !st.Ok() {
			v.logger.Warn("failed to stat candidate config file", "file", candidate, "status", st.Error())
		}
	}

	if v.configType != identity.AutoDetectType {
		if b, st := exists(v.fs, filepath.Join(in, v.configName)); b {
			return filepath.Join(in, v.configName)
		} else if !st.Ok() {
			v.logger.Warn("failed to stat candidate config file", "file", filepath.Join(in, v.configName), "status", st.Error())
		}
	}

	return ""
}

// exists checks if file exists.
func exists(fs afero.Fs, path string) (bool, status.Status) {
	stat, err := fs.Stat(path)
	if err == nil {
		return !stat.IsDir(), status.OkStatus()
	}
	if os.IsNotExist(err) {
		return false, status.OkStatus()
	}
	return false, status.InternalWrap(err.Error(), err)
}
