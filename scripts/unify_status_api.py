
def migrate_viper_config(source: str) -> str:
    def matching_brace(text: str, open_pos: int) -> int:
        depth = 0
        state = "code"
        i = open_pos

        while i < len(text):
            c = text[i]
            n = text[i + 1] if i + 1 < len(text) else ""

            if state == "line":
                if c == "\n":
                    state = "code"
                i += 1
                continue
            if state == "block":
                if c == "*" and n == "/":
                    state = "code"
                    i += 2
                else:
                    i += 1
                continue
            if state in ("string", "rune"):
                if c == "\\":
                    i += 2
                    continue
                if (state == "string" and c == '"') or (
                    state == "rune" and c == "'"
                ):
                    state = "code"
                i += 1
                continue
            if state == "raw":
                if c == "`":
                    state = "code"
                i += 1
                continue

            if c == "/" and n == "/":
                state = "line"
                i += 2
                continue
            if c == "/" and n == "*":
                state = "block"
                i += 2
                continue
            if c == '"':
                state = "string"
                i += 1
                continue
            if c == "'":
                state = "rune"
                i += 1
                continue
            if c == "`":
                state = "raw"
                i += 1
                continue

            if c == "{":
                depth += 1
            elif c == "}":
                depth -= 1
                if depth == 0:
                    return i
            i += 1

        raise RuntimeError("代码块括号不匹配")

    def migrate_merge_config_map(text: str) -> str:
        marker = "if err := v.MergeConfigMap("
        search_from = 0

        while True:
            start = text.find(marker, search_from)
            if start < 0:
                break

            # 找到 if initializer 的结束位置。
            condition_end = text.find("; err != nil {", start)
            if condition_end < 0:
                raise RuntimeError(
                    "MergeConfigMap 调用缺少 '; err != nil {'："
                    + text[start:start + 180]
                )

            open_brace = condition_end + len("; err != nil ")
            if text[open_brace] != "{":
                raise RuntimeError("MergeConfigMap if 代码块格式异常")

            close_brace = matching_brace(text, open_brace)
            expression = text[
                start + len("if err := "):condition_end
            ]
            body = text[open_brace + 1:close_brace]

            if "panic(err)" in body:
                new_body = body.replace("panic(err)", "panic(st)")
            elif "return status.InternalErrorf(" in body:
                new_body = re.sub(
                    r"return status\.InternalErrorf\([^)]*\)",
                    "return st",
                    body,
                    count=1,
                )
            else:
                raise RuntimeError(
                    "无法识别 MergeConfigMap 错误处理："
                    + body.strip()
                )

            replacement = (
                "if st := " + expression + "; !st.Ok() {"
                + new_body + "}"
            )

            text = text[:start] + replacement + text[close_brace + 1:]
            search_from = start + len(replacement)

        return text

    source = migrate_merge_config_map(source)

    source = re.sub(
        r"if err := c\.v\.ReadInConfig\(\); err != nil \{\s*"
        r'return status\.InternalErrorf\("load configuration file %q: %v", path, err\)\s*\}',
        'if st := c.v.ReadInConfig(); !st.Ok() {\n\t\treturn st\n\t}',
        source,
    )

    source = re.sub(
        r"if err := c\.v\.ReadConfig\(bytes\.NewBufferString\(content\)\); err != nil \{\s*"
        r'return status\.InvalidArgumentErrorf\("load configuration string: %v", err\)\s*\}',
        'if st := c.v.ReadConfig(bytes.NewBufferString(content)); !st.Ok() {\n\t\treturn st\n\t}',
        source,
    )

    source = re.sub(
        r'if err := v\.WriteConfigTo\(&buf\); err != nil \{\s*'
        r'return status\.InternalErrorf\("marshal configuration: %v", err\)\s*\}',
        'if st := v.WriteConfigTo(&buf); !st.Ok() {\n\t\treturn st\n\t}',
        source,
    )

    leftovers = [
        r"if err := v\.MergeConfigMap",
        r"if err := c\.v\.ReadInConfig",
        r"if err := c\.v\.ReadConfig",
        r"if err := v\.WriteConfigTo",
    ]
    for pattern in leftovers:
        match = re.search(pattern, source)
        if match:
            line = source.count("\n", 0, match.start()) + 1
            raise RuntimeError(
                f"viper_config.go 第 {line} 行仍存在未迁移代码：{pattern}"
            )

    return source