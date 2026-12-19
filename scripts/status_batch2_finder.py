#!/usr/bin/env python3

from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parent.parent
TARGET = ROOT / "engine" / "finder_example_test.go"

def main():
    branch = subprocess.check_output(
        ["git", "branch", "--show-current"],
        cwd=ROOT,
        text=True,
    ).strip()

    if branch != "feat/viper_merge_dev":
        sys.exit(f"错误分支：{branch}")

    source = TARGET.read_text()

    start = source.find("func ExampleFinders() {")
    if start < 0:
        sys.exit("找不到 ExampleFinders")

    replacement = '''func ExampleFinders() {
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
        v.ReadInConfig()

        value, st := v.GetString("foo")
        if !st.Ok() {
                panic(st)
        }
        fmt.Println(value)

        // Output:
        // bar
}
'''

    source = source[:start] + replacement
    TARGET.write_text(source)

    subprocess.run(["gofmt", "-w", str(TARGET)], check=True)

    print("Fixed engine/finder_example_test.go")
    print("gofmt: PASS")

if __name__ == "__main__":
    main()