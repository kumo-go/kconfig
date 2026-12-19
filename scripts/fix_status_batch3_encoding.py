
#!/usr/bin/env python3
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
TARGET = ROOT / "scripts/status_batch3_encoding.py"

s = TARGET.read_text()

old_helper = '''def replace_once(source, old, new, label):
    count = source.count(old)
    if count != 1:
        raise RuntimeError(f"{label}: expected 1 match, got {count}")
    return source.replace(old, new, 1)
'''

new_helper = old_helper + '''

def replace_count(source, old, new, expected, label):
    count = source.count(old)
    if count != expected:
        raise RuntimeError(
            f"{label}: expected {expected} matches, got {count}"
        )
    return source.replace(old, new)
'''

if s.count(old_helper) != 1:
    raise RuntimeError("replace_once helper does not match expected source")

s = s.replace(old_helper, new_helper, 1)

old_encoder = '''    s = replace_once(s, "Encoder(format string) (Encoder, error)",
                     "Encoder(format string) (Encoder, status.Status)", "EncoderRegistry")
'''
new_encoder = '''    s = replace_count(s, "Encoder(format string) (Encoder, error)",
                      "Encoder(format string) (Encoder, status.Status)",
                      2, "EncoderRegistry and DefaultCodecRegistry")
'''

old_decoder = '''    s = replace_once(s, "Decoder(format string) (Decoder, error)",
                     "Decoder(format string) (Decoder, status.Status)", "DecoderRegistry")
'''
new_decoder = '''    s = replace_count(s, "Decoder(format string) (Decoder, error)",
                      "Decoder(format string) (Decoder, status.Status)",
                      2, "DecoderRegistry and DefaultCodecRegistry")
'''

for old, new, label in (
    (old_encoder, new_encoder, "Encoder signature replacement"),
    (old_decoder, new_decoder, "Decoder signature replacement"),
):
    if s.count(old) != 1:
        raise RuntimeError(f"{label}: expected 1 block, got {s.count(old)}")
    s = s.replace(old, new, 1)

duplicate = '''    s = replace_once(s, "Encoder(format string) (Encoder, error)",
                     "Encoder(format string) (Encoder, status.Status)", "Default Encoder")
    s = replace_once(s, "Decoder(format string) (Decoder, error)",
                     "Decoder(format string) (Decoder, status.Status)", "Default Decoder")
'''

if s.count(duplicate) != 1:
    raise RuntimeError(
        f"duplicate signature block: expected 1 block, got {s.count(duplicate)}"
    )

s = s.replace(duplicate, "", 1)

TARGET.write_text(s)
print("Patched:", TARGET)
