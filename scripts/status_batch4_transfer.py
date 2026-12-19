#!/usr/bin/env python3
"""Migrate engine/transfer.go from error to status.Status."""

from pathlib import Path
import re
import subprocess
import sys


EXPECTED_BRANCH = "feat/viper_merge_dev"
TARGET = Path("engine/transfer.go")


def fail(message: str) -> None:
    print(f"ERROR: {message}", file=sys.stderr)
    raise SystemExit(1)


def replace_n(source: str, old: str, new: str, expected: int, label: str) -> str:
    count = source.count(old)
    if count != expected:
        fail(f"{label}: expected {expected} occurrences, found {count}")
    return source.replace(old, new)


def replace_once(source: str, old: str, new: str, label: str) -> str:
    return replace_n(source, old, new, 1, label)


def main() -> None:
    root = Path(
        subprocess.check_output(
            ["git", "rev-parse", "--show-toplevel"], text=True
        ).strip()
    )
    branch = subprocess.check_output(
        ["git", "branch", "--show-current"], cwd=root, text=True
    ).strip()

    print(f"Repository: {root.name}")
    print(f"Branch: {branch}")

    if branch != EXPECTED_BRANCH:
        fail(f"expected branch {EXPECTED_BRANCH}")

    path = root / TARGET
    if not path.is_file():
        fail(f"missing {TARGET}")

    source = path.read_text()

    if '"github.com/kumo-go/status"' in source:
        fail("status import already exists; inspect current file before rerunning")

    required = [
        "func UnmarshalKey(key string, rawVal any, opts ...DecoderConfigOption) error {",
        "func (v *Engine) UnmarshalKey(key string, rawVal any, opts ...DecoderConfigOption) error {",
        "func Unmarshal(rawVal any, opts ...DecoderConfigOption) error {",
        "func (v *Engine) Unmarshal(rawVal any, opts ...DecoderConfigOption) error {",
        "func (v *Engine) decodeStructKeys(input any, opts ...DecoderConfigOption) ([]string, error) {",
        "func decode(input any, config *mapstructure.DecoderConfig) error {",
        "func UnmarshalExact(rawVal any, opts ...DecoderConfigOption) error {",
        "func (v *Engine) UnmarshalExact(rawVal any, opts ...DecoderConfigOption) error {",
        "func ReadInConfig() error { return v.ReadInConfig() }",
        "func (v *Engine) ReadInConfig() error {",
        "func MergeInConfig() error { return v.MergeInConfig() }",
        "func (v *Engine) MergeInConfig() error {",
        "func ReadConfig(in io.Reader) error { return v.ReadConfig(in) }",
        "func (v *Engine) ReadConfig(in io.Reader) error {",
        "func MergeConfig(in io.Reader) error { return v.MergeConfig(in) }",
        "func (v *Engine) MergeConfig(in io.Reader) error {",
        "func MergeConfigMap(cfg map[string]any) error { return v.MergeConfigMap(cfg) }",
        "func (v *Engine) MergeConfigMap(cfg map[string]any) error {",
        "func WriteConfig() error { return v.WriteConfig() }",
        "func (v *Engine) WriteConfig() error {",
        "func SafeWriteConfig() error { return v.SafeWriteConfig() }",
        "func (v *Engine) SafeWriteConfig() error {",
        "func WriteConfigAs(filename string) error { return v.WriteConfigAs(filename) }",
        "func (v *Engine) WriteConfigAs(filename string) error {",
        "func WriteConfigTo(w io.Writer) error { return v.WriteConfigTo(w) }",
        "func (v *Engine) WriteConfigTo(w io.Writer) error {",
        "func SafeWriteConfigAs(filename string) error { return v.SafeWriteConfigAs(filename) }",
        "func (v *Engine) SafeWriteConfigAs(filename string) error {",
        "func (v *Engine) writeConfig(filename string, force bool) error {",
        "func (v *Engine) unmarshalReader(in io.Reader, c map[string]any) error {",
        "func (v *Engine) marshalWriter(w io.Writer, configType string) error {",
        "func (v *Engine) getConfigFile() (string, error) {",
    ]

    for item in required:
        if source.count(item) != 1:
            fail(f"preflight: expected exactly one declaration: {item}")

    # Import.
    source = replace_once(
        source,
        '"github.com/spf13/afero"\n)',
        '"github.com/spf13/afero"\n\n\t"github.com/kumo-go/status"\n)',
        "add status import",
    )

    # Public API and internal Status signatures.
    signatures = [
        ("func UnmarshalKey(key string, rawVal any, opts ...DecoderConfigOption) error {",
         "func UnmarshalKey(key string, rawVal any, opts ...DecoderConfigOption) status.Status {"),
        ("func (v *Engine) UnmarshalKey(key string, rawVal any, opts ...DecoderConfigOption) error {",
         "func (v *Engine) UnmarshalKey(key string, rawVal any, opts ...DecoderConfigOption) status.Status {"),
        ("func Unmarshal(rawVal any, opts ...DecoderConfigOption) error {",
         "func Unmarshal(rawVal any, opts ...DecoderConfigOption) status.Status {"),
        ("func (v *Engine) Unmarshal(rawVal any, opts ...DecoderConfigOption) error {",
         "func (v *Engine) Unmarshal(rawVal any, opts ...DecoderConfigOption) status.Status {"),
        ("func (v *Engine) decodeStructKeys(input any, opts ...DecoderConfigOption) ([]string, error) {",
         "func (v *Engine) decodeStructKeys(input any, opts ...DecoderConfigOption) ([]string, status.Status) {"),
        ("func decode(input any, config *mapstructure.DecoderConfig) error {",
         "func decode(input any, config *mapstructure.DecoderConfig) status.Status {"),
        ("func UnmarshalExact(rawVal any, opts ...DecoderConfigOption) error {",
         "func UnmarshalExact(rawVal any, opts ...DecoderConfigOption) status.Status {"),
        ("func (v *Engine) UnmarshalExact(rawVal any, opts ...DecoderConfigOption) error {",
         "func (v *Engine) UnmarshalExact(rawVal any, opts ...DecoderConfigOption) status.Status {"),
        ("func ReadInConfig() error { return v.ReadInConfig() }",
         "func ReadInConfig() status.Status { return v.ReadInConfig() }"),
        ("func (v *Engine) ReadInConfig() error {",
         "func (v *Engine) ReadInConfig() status.Status {"),
        ("func MergeInConfig() error { return v.MergeInConfig() }",
         "func MergeInConfig() status.Status { return v.MergeInConfig() }"),
        ("func (v *Engine) MergeInConfig() error {",
         "func (v *Engine) MergeInConfig() status.Status {"),
        ("func ReadConfig(in io.Reader) error { return v.ReadConfig(in) }",
         "func ReadConfig(in io.Reader) status.Status { return v.ReadConfig(in) }"),
        ("func (v *Engine) ReadConfig(in io.Reader) error {",
         "func (v *Engine) ReadConfig(in io.Reader) status.Status {"),
        ("func MergeConfig(in io.Reader) error { return v.MergeConfig(in) }",
         "func MergeConfig(in io.Reader) status.Status { return v.MergeConfig(in) }"),
        ("func (v *Engine) MergeConfig(in io.Reader) error {",
         "func (v *Engine) MergeConfig(in io.Reader) status.Status {"),
        ("func MergeConfigMap(cfg map[string]any) error { return v.MergeConfigMap(cfg) }",
         "func MergeConfigMap(cfg map[string]any) status.Status { return v.MergeConfigMap(cfg) }"),
        ("func (v *Engine) MergeConfigMap(cfg map[string]any) error {",
         "func (v *Engine) MergeConfigMap(cfg map[string]any) status.Status {"),
        ("func WriteConfig() error { return v.WriteConfig() }",
         "func WriteConfig() status.Status { return v.WriteConfig() }"),
        ("func (v *Engine) WriteConfig() error {",
         "func (v *Engine) WriteConfig() status.Status {"),
        ("func SafeWriteConfig() error { return v.SafeWriteConfig() }",
         "func SafeWriteConfig() status.Status { return v.SafeWriteConfig() }"),
        ("func (v *Engine) SafeWriteConfig() error {",
         "func (v *Engine) SafeWriteConfig() status.Status {"),
        ("func WriteConfigAs(filename string) error { return v.WriteConfigAs(filename) }",
         "func WriteConfigAs(filename string) status.Status { return v.WriteConfigAs(filename) }"),
        ("func (v *Engine) WriteConfigAs(filename string) error {",
         "func (v *Engine) WriteConfigAs(filename string) status.Status {"),
        ("func WriteConfigTo(w io.Writer) error { return v.WriteConfigTo(w) }",
         "func WriteConfigTo(w io.Writer) status.Status { return v.WriteConfigTo(w) }"),
        ("func (v *Engine) WriteConfigTo(w io.Writer) error {",
         "func (v *Engine) WriteConfigTo(w io.Writer) status.Status {"),
        ("func SafeWriteConfigAs(filename string) error { return v.SafeWriteConfigAs(filename) }",
         "func SafeWriteConfigAs(filename string) status.Status { return v.SafeWriteConfigAs(filename) }"),
        ("func (v *Engine) SafeWriteConfigAs(filename string) error {",
         "func (v *Engine) SafeWriteConfigAs(filename string) status.Status {"),
        ("func (v *Engine) writeConfig(filename string, force bool) error {",
         "func (v *Engine) writeConfig(filename string, force bool) status.Status {"),
        ("func (v *Engine) unmarshalReader(in io.Reader, c map[string]any) error {",
         "func (v *Engine) unmarshalReader(in io.Reader, c map[string]any) status.Status {"),
        ("func (v *Engine) marshalWriter(w io.Writer, configType string) error {",
         "func (v *Engine) marshalWriter(w io.Writer, configType string) status.Status {"),
        ("func (v *Engine) getConfigFile() (string, error) {",
         "func (v *Engine) getConfigFile() (string, status.Status) {"),
    ]

    for old, new in signatures:
        source = replace_once(source, old, new, f"signature: {old}")

    # decodeStructKeys is used by both Unmarshal and UnmarshalExact.
    source = replace_n(
        source,
        """\t\tstructKeys, err := v.decodeStructKeys(rawVal, opts...)
\t\tif err != nil {
\t\t\treturn err
\t\t}""",
        """\t\tstructKeys, st := v.decodeStructKeys(rawVal, opts...)
\t\tif !st.Ok() {
\t\t\treturn st
\t\t}""",
        2,
        "Unmarshal / UnmarshalExact struct keys",
    )

    source = replace_once(
        source,
        """\t\terr := decode(input, v.defaultDecoderConfig(&structKeyMap, opts...))
\t\tif err != nil {
\t\t\treturn nil, err
\t\t}""",
        """\t\tst := decode(input, v.defaultDecoderConfig(&structKeyMap, opts...))
\t\tif !st.Ok() {
\t\t\treturn nil, st
\t\t}""",
        "decodeStructKeys decode result",
    )
    source = replace_once(
        source,
        "\treturn r, nil\n}",
        "\treturn r, status.OkStatus()\n}",
        "decodeStructKeys success",
    )

    # mapstructure boundary.
    source = replace_once(
        source,
        """\tdecoder, err := mapstructure.NewDecoder(config)
\tif err != nil {
\t\treturn err
\t}
\treturn decoder.Decode(input)""",
        """\tdecoder, err := mapstructure.NewDecoder(config)
\tif err != nil {
\t\treturn status.InvalidArgumentWrap(err.Error(), err)
\t}
\tif err := decoder.Decode(input); err != nil {
\t\treturn status.InvalidArgumentWrap(err.Error(), err)
\t}
\treturn status.OkStatus()""",
        "decode implementation",
    )

    # getConfigFile is called by both ReadInConfig and MergeInConfig.
    source = replace_n(
        source,
        """\tfilename, err := v.getConfigFile()
\tif err != nil {
\t\treturn err
\t}""",
        """\tfilename, st := v.getConfigFile()
\tif !st.Ok() {
\t\treturn st
\t}""",
        2,
        "ReadInConfig / MergeInConfig getConfigFile",
    )

    # ReadConfig file loading.
    source = replace_n(
        source,
        """\tfile, err := afero.ReadFile(v.fs, filename)
\tif err != nil {
\t\treturn err
\t}""",
        """\tfile, err := afero.ReadFile(v.fs, filename)
\tif err != nil {
\t\treturn status.InternalWrap("failed to read configuration file", err)
\t}""",
        2,
        "ReadInConfig / MergeInConfig file read",
    )

    source = replace_once(
        source,
        """\terr = v.unmarshalReader(bytes.NewReader(file), config)
\tif err != nil {
\t\treturn err
\t}""",
        """\tst = v.unmarshalReader(bytes.NewReader(file), config)
\tif !st.Ok() {
\t\treturn st
\t}""",
        "ReadInConfig decode",
    )

    source = replace_once(
        source,
        "\tv.config = config\n\treturn nil\n}",
        "\tv.config = config\n\treturn status.OkStatus()\n}",
        "ReadInConfig success",
    )

    source = replace_once(
        source,
        """\terr := v.unmarshalReader(in, config)
\tif err != nil {
\t\treturn err
\t}""",
        """\tst := v.unmarshalReader(in, config)
\tif !st.Ok() {
\t\treturn st
\t}""",
        "ReadConfig decode",
    )

    source = replace_once(
        source,
        "\tv.config = config\n\n\treturn nil\n}",
        "\tv.config = config\n\n\treturn status.OkStatus()\n}",
        "ReadConfig success",
    )

    source = replace_once(
        source,
        """\tif err := v.unmarshalReader(in, config); err != nil {
\t\treturn err
\t}""",
        """\tif st := v.unmarshalReader(in, config); !st.Ok() {
\t\treturn st
\t}""",
        "MergeConfig decode",
    )

    source = replace_once(
        source,
        "\tmergeMaps(cfg, v.config, nil)\n\treturn nil\n}",
        "\tmergeMaps(cfg, v.config, nil)\n\treturn status.OkStatus()\n}",
        "MergeConfigMap success",
    )

    # SafeWriteConfig.
    source = replace_once(
        source,
        """\tif len(v.configPaths) < 1 {
\t\treturn errors.New("missing configuration for 'configPath'")
\t}""",
        """\tif len(v.configPaths) < 1 {
\t\treturn status.InvalidArgumentErrorf("missing configuration for 'configPath'")
\t}""",
        "SafeWriteConfig missing path",
    )

    source = replace_once(
        source,
        """\talreadyExists, err := afero.Exists(v.fs, filename)
\tif alreadyExists && err == nil {
\t\treturn ConfigFileAlreadyExistsError(filename)
\t}
\treturn v.writeConfig(filename, false)""",
        """\talreadyExists, err := afero.Exists(v.fs, filename)
\tif err != nil {
\t\treturn status.InternalWrap("failed to check configuration file", err)
\t}
\tif alreadyExists {
\t\treturn ConfigFileAlreadyExistsError(filename)
\t}
\treturn v.writeConfig(filename, false)""",
        "SafeWriteConfigAs",
    )

    # writeConfig.
    source = replace_once(
        source,
        '\t\treturn fmt.Errorf("config type could not be determined for %s", filename)',
        """\t\treturn status.InvalidArgumentErrorf(
\t\t\t"config type could not be determined for %s", filename,
\t\t)""",
        "writeConfig unknown type",
    )

    source = replace_once(
        source,
        """\tf, err := v.fs.OpenFile(filename, flags, v.configPermissions)
\tif err != nil {
\t\treturn err
\t}""",
        """\tf, err := v.fs.OpenFile(filename, flags, v.configPermissions)
\tif err != nil {
\t\treturn status.InternalWrap("failed to open configuration file", err)
\t}""",
        "writeConfig open file",
    )

    source = replace_once(
        source,
        """\tif err := v.marshalWriter(f, configType); err != nil {
\t\treturn err
\t}

\treturn f.Sync()""",
        """\tif st := v.marshalWriter(f, configType); !st.Ok() {
\t\treturn st
\t}
\tif err := f.Sync(); err != nil {
\t\treturn status.InternalWrap("failed to sync configuration file", err)
\t}
\treturn status.OkStatus()""",
        "writeConfig marshal and sync",
    )

    # unmarshalReader.
    source = replace_once(
        source,
        """\tif format == "" {
\t\treturn errors.New("cannot decode configuration: unable to determine config type")
\t}""",
        """\tif format == "" {
\t\treturn status.InvalidArgumentErrorf(
\t\t\t"cannot decode configuration: unable to determine config type",
\t\t)
\t}""",
        "unmarshalReader unknown format",
    )

    source = replace_once(
        source,
        """\t_, err := buf.ReadFrom(in)
\tif err != nil {
\t\treturn fmt.Errorf("failed to read configuration from input: %w", err)
\t}""",
        """\tif _, err := buf.ReadFrom(in); err != nil {
\t\treturn status.InternalWrap(
\t\t\t"failed to read configuration from input", err,
\t\t)
\t}""",
        "unmarshalReader input read",
    )

    source = replace_once(
        source,
        """\tdecoder, err := v.decoderRegistry.Decoder(format)
\tif err != nil {
\t\treturn ConfigParseError{err}
\t}

\terr = decoder.Decode(buf.Bytes(), c)
\tif err != nil {
\t\treturn ConfigParseError{err}
\t}

\tinsensitiviseMap(c)
\treturn nil""",
        """\tdecoder, st := v.decoderRegistry.Decoder(format)
\tif !st.Ok() {
\t\treturn st
\t}

\tif st := decoder.Decode(buf.Bytes(), c); !st.Ok() {
\t\treturn st
\t}

\tinsensitiviseMap(c)
\treturn status.OkStatus()""",
        "unmarshalReader registry and decode",
    )

    # marshalWriter.
    source = replace_once(
        source,
        """\tencoder, err := v.encoderRegistry.Encoder(configType)
\tif err != nil {
\t\treturn ConfigMarshalError{err}
\t}

\tb, err := encoder.Encode(c)
\tif err != nil {
\t\treturn ConfigMarshalError{err}
\t}

\t_, err = w.Write(b)
\tif err != nil {
\t\treturn ConfigMarshalError{err}
\t}

\treturn nil""",
        """\tencoder, st := v.encoderRegistry.Encoder(configType)
\tif !st.Ok() {
\t\treturn st
\t}

\tb, st := encoder.Encode(c)
\tif !st.Ok() {
\t\treturn st
\t}

\tif _, err := w.Write(b); err != nil {
\t\treturn status.InternalWrap("failed to write configuration", err)
\t}

\treturn status.OkStatus()""",
        "marshalWriter",
    )

    # getConfigFile.
    source = replace_once(
        source,
        """\t\tcf, err := v.findConfigFile()
\t\tif err != nil {
\t\t\treturn "", err
\t\t}
\t\tv.configFile = cf
\t}
\treturn v.configFile, nil""",
        """\t\tcf, st := v.findConfigFile()
\t\tif !st.Ok() {
\t\t\treturn "", st
\t\t}
\t\tv.configFile = cf
\t}
\treturn v.configFile, status.OkStatus()""",
        "getConfigFile",
    )

    # Remove imports only when no references remain.
    for package in ("errors", "fmt"):
        if not re.search(rf"\b{package}\.", source):
            source = re.sub(
                rf'^\s*"{package}"\n',
                "",
                source,
                count=1,
                flags=re.MULTILINE,
            )

    # Validate that migrated functions no longer expose native error returns.
    migrated_declarations = [
        r"func (?:\(v \*Engine\) )?UnmarshalKey\(.*\) error",
        r"func (?:\(v \*Engine\) )?Unmarshal\(.*\) error",
        r"func (?:\(v \*Engine\) )?UnmarshalExact\(.*\) error",
        r"func (?:\(v \*Engine\) )?(?:ReadInConfig|MergeInConfig)\(.*\) error",
        r"func (?:\(v \*Engine\) )?(?:ReadConfig|MergeConfig)\(.*\) error",
        r"func (?:\(v \*Engine\) )?MergeConfigMap\(.*\) error",
        r"func (?:\(v \*Engine\) )?(?:WriteConfig|SafeWriteConfig)\(.*\) error",
        r"func (?:\(v \*Engine\) )?(?:WriteConfigAs|WriteConfigTo|SafeWriteConfigAs)\(.*\) error",
        r"func \(v \*Engine\) (?:decodeStructKeys|writeConfig|unmarshalReader|marshalWriter|getConfigFile)\(.*\) .*error",
    ]

    for pattern in migrated_declarations:
        match = re.search(pattern, source, re.MULTILINE)
        if match:
            fail(f"native error signature remains: {match.group(0)}")

    # Write only after all source transformations and validations pass.
    path.write_text(source)

    result = subprocess.run(
        ["gofmt", "-w", str(path)],
        cwd=root,
        text=True,
        capture_output=True,
    )
    if result.returncode:
        fail(f"gofmt failed:\n{result.stderr}")

    print("\n===== MIGRATION SUMMARY =====")
    print(f"Updated: {TARGET}")
    print("Public Transfer APIs: status.Status")
    print("Internal Status chain: migrated")
    print("Codec / Registry Status: passed through unchanged")
    print("Third-party callback and I/O interfaces: preserved")
    print("Remote APIs: untouched")

    print("\n===== REMAINING ERROR SIGNATURES =====")
    check = subprocess.run(
        [
            "grep", "-nE",
            r"^func .*\\) error|^func .*\\(.*\\) \\([^)]*error",
            str(TARGET),
        ],
        cwd=root,
        text=True,
        capture_output=True,
    )
    print(check.stdout if check.stdout else "(none)")

    print("\n===== DIFF STAT =====")
    subprocess.run(
        ["git", "diff", "--stat", "--", str(TARGET)],
        cwd=root,
        check=False,
    )

    print("\nMigration script completed. Tests were not run.")


if __name__ == "__main__":
    main()