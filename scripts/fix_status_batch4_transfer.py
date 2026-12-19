#!/usr/bin/env python3
from pathlib import Path

path = Path("scripts/status_batch4_transfer.py")
source = path.read_text()

start = source.index("    # Unmarshal and UnmarshalExact experimental struct-key branches.")
end = source.index("    # mapstructure wrapper.", start)

replacement = '''    # Unmarshal and UnmarshalExact experimental struct-key branches.
    old = """\\t\\tstructKeys, err := v.decodeStructKeys(rawVal, opts...)
\\t\\tif err != nil {
\\t\\t\\treturn err
\\t\\t}"""
    new = """\\t\\tstructKeys, st := v.decodeStructKeys(rawVal, opts...)
\\t\\tif !st.Ok() {
\\t\\t\\treturn st
\\t\\t}"""
    count = source.count(old)
    if count != 2:
        fail(f"decodeStructKeys branches: expected 2 occurrences, found {count}")
    source = source.replace(old, new)

'''

source = source[:start] + replacement + source[end:]
path.write_text(source)

print(f"Fixed duplicate matching in {path}")
