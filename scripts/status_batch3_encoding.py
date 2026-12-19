
#!/usr/bin/env python3
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parent.parent

FILES = [
    "engine/encoding.go",
    "engine/encoding_test.go",
    "internal/encoding/toml/codec.go",
    "internal/encoding/dotenv/codec.go",
    "internal/encoding/json/codec.go",
    "internal/encoding/yaml/codec.go",
    "internal/encoding/toml/codec_test.go",
    "internal/encoding/dotenv/codec_test.go",
    "internal/encoding/json/codec_test.go",
    "internal/encoding/yaml/codec_test.go",
]

def read(path):
    return (ROOT / path).read_text()

def write(path, content):
    (ROOT / path).write_text(content)

def replace_once(source, old, new, label):
    count = source.count(old)
    if count != 1:
        raise RuntimeError(f"{label}: expected 1 match, got {count}")
    return source.replace(old, new, 1)


def replace_count(source, old, new, expected, label):
    count = source.count(old)
    if count != expected:
        raise RuntimeError(
            f"{label}: expected {expected} matches, got {count}"
        )
    return source.replace(old, new)

def migrate_engine_encoding():
    p = "engine/encoding.go"
    s = read(p)

    s = replace_once(
        s,
        '\t"github.com/kumo-go/kconfig/internal/encoding/yaml"\n',
        '\t"github.com/kumo-go/kconfig/internal/encoding/yaml"\n'
        '\t"github.com/kumo-go/status"\n',
        "encoding status import",
    )

    s = replace_once(s, "Encode(v map[string]any) ([]byte, error)",
                     "Encode(v map[string]any) ([]byte, status.Status)", "Encoder")
    s = replace_once(s, "Decode(b []byte, v map[string]any) error",
                     "Decode(b []byte, v map[string]any) status.Status", "Decoder")
    s = replace_count(s, "Encoder(format string) (Encoder, error)",
                      "Encoder(format string) (Encoder, status.Status)",
                      2, "EncoderRegistry and DefaultCodecRegistry")
    s = replace_count(s, "Decoder(format string) (Decoder, error)",
                      "Decoder(format string) (Decoder, status.Status)",
                      2, "DecoderRegistry and DefaultCodecRegistry")
    s = replace_once(s, "RegisterCodec(format string, codec Codec) error",
                     "RegisterCodec(format string, codec Codec) status.Status", "RegisterCodec")

    s = replace_once(s, 'return errors.New("codec format is empty")',
                     'return status.InvalidArgumentErrorf("codec format is empty")',
                     "empty format")
    s = replace_once(s, 'return errors.New("codec is nil")',
                     'return status.InvalidArgumentErrorf("codec is nil")',
                     "nil codec")
    s = replace_once(s, 'return nil\n}\n\n// Encoder implements EncoderRegistry.',
                     'return status.OkStatus()\n}\n\n// Encoder implements EncoderRegistry.',
                     "RegisterCodec success")
    s = replace_once(s, 'return nil, errors.New("encoder not found for this format")',
                     'return nil, status.NotFoundErrorf("encoder not found for format %q", format)',
                     "encoder not found")
    s = replace_once(s, 'return codec, nil\n}\n\n// Decoder implements DecoderRegistry.',
                     'return codec, status.OkStatus()\n}\n\n// Decoder implements DecoderRegistry.',
                     "encoder success")
    s = replace_once(s, 'return nil, errors.New("decoder not found for this format")',
                     'return nil, status.NotFoundErrorf("decoder not found for format %q", format)',
                     "decoder not found")
    s = replace_once(s, 'return codec, nil\n}\n\nfunc (r *DefaultCodecRegistry) codec',
                     'return codec, status.OkStatus()\n}\n\nfunc (r *DefaultCodecRegistry) codec',
                     "decoder success")

    s = s.replace('\t"errors"\n', '')
    s = s.replace(
        'func (c iniCodec) Decode(data []byte, target map[string]any) error {',
        'func (c iniCodec) Decode(data []byte, target map[string]any) status.Status {',
    )
    s = s.replace(
        'return fmt.Errorf("line %d: empty section name", lineNumber)',
        'return status.InvalidArgumentErrorf("line %d: empty section name", lineNumber)',
    )
    s = s.replace(
        'return fmt.Errorf("line %d: invalid INI entry", lineNumber)',
        'return status.InvalidArgumentErrorf("line %d: invalid INI entry", lineNumber)',
    )
    s = s.replace(
        'return fmt.Errorf("line %d: empty key", lineNumber)',
        'return status.InvalidArgumentErrorf("line %d: empty key", lineNumber)',
    )
    s = s.replace(
        'return fmt.Errorf("line %d: %w", lineNumber, err)',
        'return status.InvalidArgumentWrap(fmt.Sprintf("line %d: %v", lineNumber, err), err)',
    )
    s = replace_once(s, 'return err\n\t}\n\n\treturn nil\n}\n\nfunc decodeINIValue',
                     'return status.InternalWrap(err.Error(), err)\n\t}\n\n\treturn status.OkStatus()\n}\n\nfunc decodeINIValue',
                     "INI scanner error and success")

    s = replace_once(
        s,
        'func (c iniCodec) Encode(values map[string]any) ([]byte, error) {',
        'func (c iniCodec) Encode(values map[string]any) ([]byte, status.Status) {',
        "INI Encode signature",
    )
    s = replace_once(s, 'return buf.Bytes(), nil\n}', 'return buf.Bytes(), status.OkStatus()\n}',
                     "INI Encode success")

    write(p, s)
    print("Migrated", p)

def migrate_codec(path, encode_body, decode_body):
    s = read(path)
    s = replace_once(s, "Encode(v map[string]any) ([]byte, error)",
                     "Encode(v map[string]any) ([]byte, status.Status)", path + " Encode")
    s = replace_once(s, "Decode(b []byte, v map[string]any) error",
                     "Decode(b []byte, v map[string]any) status.Status", path + " Decode")
    s = s.replace("import (", 'import (\n\t"github.com/kumo-go/status"\n', 1)

    if encode_body:
        s = replace_once(s, encode_body[0], encode_body[1], path + " Encode body")
    if decode_body:
        s = replace_once(s, decode_body[0], decode_body[1], path + " Decode body")

    write(path, s)
    print("Migrated", path)

def migrate_standard_codecs():
    migrate_codec(
        "internal/encoding/json/codec.go",
        (
            'return json.MarshalIndent(v, "", "  ")',
            'b, err := json.MarshalIndent(v, "", "  ")\n'
            '\tif err != nil {\n\t\treturn nil, status.InternalWrap(err.Error(), err)\n\t}\n'
            '\treturn b, status.OkStatus()',
        ),
        (
            'return json.Unmarshal(b, &v)',
            'if err := json.Unmarshal(b, &v); err != nil {\n'
            '\t\treturn status.InvalidArgumentWrap(err.Error(), err)\n\t}\n'
            '\treturn status.OkStatus()',
        ),
    )
    migrate_codec(
        "internal/encoding/yaml/codec.go",
        (
            'return yaml.Marshal(v)',
            'b, err := yaml.Marshal(v)\n'
            '\tif err != nil {\n\t\treturn nil, status.InternalWrap(err.Error(), err)\n\t}\n'
            '\treturn b, status.OkStatus()',
        ),
        (
            'return yaml.Unmarshal(b, &v)',
            'if err := yaml.Unmarshal(b, &v); err != nil {\n'
            '\t\treturn status.InvalidArgumentWrap(err.Error(), err)\n\t}\n'
            '\treturn status.OkStatus()',
        ),
    )
    migrate_codec(
        "internal/encoding/toml/codec.go",
        (
            'return toml.Marshal(v)',
            'b, err := toml.Marshal(v)\n'
            '\tif err != nil {\n\t\treturn nil, status.InternalWrap(err.Error(), err)\n\t}\n'
            '\treturn b, status.OkStatus()',
        ),
        (
            'return toml.Unmarshal(b, &v)',
            'if err := toml.Unmarshal(b, &v); err != nil {\n'
            '\t\treturn status.InvalidArgumentWrap(err.Error(), err)\n\t}\n'
            '\treturn status.OkStatus()',
        ),
    )

    p = "internal/encoding/dotenv/codec.go"
    s = read(p)
    s = replace_once(s, "Encode(v map[string]any) ([]byte, error)",
                     "Encode(v map[string]any) ([]byte, status.Status)", "dotenv Encode")
    s = replace_once(s, "Decode(b []byte, v map[string]any) error",
                     "Decode(b []byte, v map[string]any) status.Status", "dotenv Decode")
    s = s.replace('import (', 'import (\n\t"github.com/kumo-go/status"\n', 1)
    s = replace_once(s, 'return nil, err\n\t\t}', 'return nil, status.InternalWrap(err.Error(), err)\n\t\t}',
                     "dotenv Encode write")
    s = replace_once(s, 'return buf.Bytes(), nil', 'return buf.Bytes(), status.OkStatus()',
                     "dotenv Encode success")
    s = replace_once(s, 'return err\n\t}\n\n\tenv, err := gotenv.StrictParse(&buf)',
                     'return status.InternalWrap(err.Error(), err)\n\t}\n\n\tenv, err := gotenv.StrictParse(&buf)',
                     "dotenv Decode buffer")
    s = replace_once(s, 'return err\n\t}\n\n\tfor key, value := range env',
                     'return status.InvalidArgumentWrap(err.Error(), err)\n\t}\n\n\tfor key, value := range env',
                     "dotenv Decode parse")
    s = replace_once(s, '\treturn nil\n}', '\treturn status.OkStatus()\n}', "dotenv Decode success")
    write(p, s)
    print("Migrated", p)

def migrate_engine_tests():
    p = "engine/encoding_test.go"
    s = read(p)
    s = s.replace('import (\n\t"testing"', 'import (\n\t"testing"\n\n\t"github.com/kumo-go/status"')
    s = s.replace('Encode(_ map[string]any) ([]byte, error)', 'Encode(_ map[string]any) ([]byte, status.Status)')
    s = s.replace('Decode(_ []byte, _ map[string]any) error', 'Decode(_ []byte, _ map[string]any) status.Status')
    s = s.replace('return nil, nil', 'return nil, status.OkStatus()')
    s = s.replace('return nil\n}', 'return status.OkStatus()\n}')
    s = s.replace('err := registry.RegisterCodec(', 'st := registry.RegisterCodec(')
    s = s.replace('require.NoError(t, err)', 'require.True(t, st.Ok(), "unexpected status: %v", st)')
    s = s.replace('encoder, err := registry.Encoder(', 'encoder, st := registry.Encoder(')
    s = s.replace('decoder, err := registry.Decoder(', 'decoder, st := registry.Decoder(')
    s = s.replace('_, err := registry.Encoder(', '_, st := registry.Encoder(')
    s = s.replace('_, err = registry.Decoder(', '_, st = registry.Decoder(')
    s = s.replace('encoder, err := registry.Encoder(', 'encoder, st := registry.Encoder(')
    s = s.replace('decoder, err := registry.Decoder(', 'decoder, st := registry.Decoder(')
    s = s.replace('encoder, err := registry.Encoder(', 'encoder, st := registry.Encoder(')
    s = s.replace('decoder, err := registry.Decoder(', 'decoder, st := registry.Decoder(')
    s = s.replace('require.Error(t, err)', 'require.False(t, st.Ok())')
    write(p, s)
    print("Migrated", p)

def migrate_codec_tests():
    for p in [
        "internal/encoding/toml/codec_test.go",
        "internal/encoding/dotenv/codec_test.go",
        "internal/encoding/json/codec_test.go",
        "internal/encoding/yaml/codec_test.go",
    ]:
        s = read(p)
        s = s.replace('b, err := codec.Encode(data)', 'b, st := codec.Encode(data)')
        s = s.replace('require.NoError(t, err)', 'require.True(t, st.Ok(), "unexpected status: %v", st)')
        s = s.replace('err := codec.Decode(', 'st := codec.Decode(')
        s = s.replace('require.Error(t, err)', 'require.False(t, st.Ok())')
        s = s.replace('t.Logf("decoding failed as expected: %s", err)',
                      't.Logf("decoding failed as expected: %s", st)')
        write(p, s)
        print("Migrated", p)

def main():
    branch = subprocess.check_output(
        ["git", "branch", "--show-current"], cwd=ROOT, text=True
    ).strip()
    if branch != "feat/viper_merge_dev":
        sys.exit(f"错误分支：{branch}")

    # Ensure batch 2 is already migrated.
    finder = read("engine/finder.go")
    if "Find(fsys afero.Fs) ([]string, status.Status)" not in finder:
        sys.exit("Finder migration prerequisite missing")

    # Preflight all files before changing any file.
    missing = [p for p in FILES if not (ROOT / p).is_file()]
    if missing:
        sys.exit("Missing files:\n" + "\n".join(missing))

    migrate_engine_encoding()
    migrate_standard_codecs()
    migrate_engine_tests()
    migrate_codec_tests()

    targets = [str(ROOT / p) for p in FILES]
    subprocess.run(["gofmt", "-w", *targets], check=True)

    print("\nBatch 3 source migration complete.")
    print("gofmt: PASS")
    print("Tests intentionally not run; later batches update Engine call sites.")

if __name__ == "__main__":
    main()