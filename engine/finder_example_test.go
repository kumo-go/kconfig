package engine_test

import (
	"fmt"

	"github.com/kumo-go/kconfig/engine"
	"github.com/kumo-go/status"
	"github.com/sagikazarmark/locafero"
	"github.com/spf13/afero"
)

type locaferoFinderAdapter struct {
	finder locafero.Finder
}

func (a locaferoFinderAdapter) Find(fs afero.Fs) ([]string, status.Status) {
	results, err := a.finder.Find(fs)
	if err != nil {
		return results, status.UnknownWrap(err.Error(), err)
	}
	return results, status.OkStatus()
}

func ExampleFinder() {
	fs := afero.NewMemMapFs()

	fs.Mkdir("/home/user", 0o777)

	f, _ := fs.Create("/home/user/myapp.yaml")
	f.WriteString("foo: bar")
	f.Close()

	// HCL will have a "lower" priority in the search order
	fs.Create("/home/user/myapp.hcl")

	finder := locaferoFinderAdapter{finder: locafero.Finder{
		Paths: []string{"/home/user"},
		Names: locafero.NameWithExtensions("myapp", engine.SupportedExts...),
		Type:  locafero.FileTypeFile, // This is important!
	}}

	v := engine.NewWithOptions(engine.WithFinder(finder))
	v.SetFs(fs)
	if st := v.ReadInConfig(); !st.Ok() {
		panic(st)
	}

	value, st := v.GetString("foo")
	if !st.Ok() {
		panic(st)
	}
	fmt.Println(value)

	// Output:
	// bar
}

func ExampleFinders() {
	fs := afero.NewMemMapFs()

	fs.Mkdir("/home/user", 0o777)
	f, _ := fs.Create("/home/user/myapp.yaml")
	f.WriteString("foo: bar")
	f.Close()

	fs.Mkdir("/etc/myapp", 0o777)
	fs.Create("/etc/myapp/config.yaml")

	// Combine multiple finders to search for files in multiple locations with different criteria.
	finder := engine.Finders(
		locaferoFinderAdapter{finder: locafero.Finder{
			Paths: []string{"/home/user"},
			Names: locafero.NameWithExtensions("myapp", engine.SupportedExts...),
			Type:  locafero.FileTypeFile,
		}},
		locaferoFinderAdapter{finder: locafero.Finder{
			Paths: []string{"/etc/myapp"},
			Names: []string{"config.yaml"},
			Type:  locafero.FileTypeFile,
		}},
	)

	v := engine.NewWithOptions(engine.WithFinder(finder))
	v.SetFs(fs)
	if st := v.ReadInConfig(); !st.Ok() {
		panic(st)
	}

	value, st := v.GetString("foo")
	if !st.Ok() {
		panic(st)
	}
	fmt.Println(value)

	// Output:
	// bar
}
