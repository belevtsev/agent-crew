"""Merge release defaults into a private settings snapshot without rewriting it."""

from __future__ import annotations

import json
import os
from pathlib import Path
import sys


TOML_FIELDS = ("model", "model_reasoning_effort")


def skip_chars(source: str, start: int, characters: str) -> int:
    while start < len(source) and source[start] in characters:
        start += 1
    return start


def line_end(source: str, start: int) -> int:
    end = source.find("\n", start)
    return len(source) if end == -1 else end


def toml_string_end(source: str, start: int) -> int:
    quote = source[start]
    multiline = source.startswith(quote * 3, start)
    delimiter = quote * (3 if multiline else 1)
    cursor = start + len(delimiter)
    while cursor < len(source):
        if source.startswith(delimiter, cursor):
            end = cursor + len(delimiter)
            # A multiline closing delimiter can include up to two content quotes.
            return skip_chars(source, end, quote) if multiline else end
        cursor += 2 if quote == '"' and source[cursor] == "\\" else 1
    raise ValueError


def toml_value_end(source: str, start: int) -> int:
    cursor = start
    depth = 0
    while cursor < len(source):
        char = source[cursor]
        if char in "\"'":
            cursor = toml_string_end(source, cursor)
            continue
        if char in "#\n" and depth == 0:
            break
        if char == "#":
            cursor = line_end(source, cursor)
            continue
        if char in "[{":
            depth += 1
        if char in "]}":
            depth -= 1
        cursor += 1
    return cursor


def toml_root_spans(source: str, loads) -> tuple[dict[str, tuple[int, int]], int]:
    """Find the managed scalar spans in validated TOML before the first table."""
    spans = {}
    cursor = 0
    while True:
        start = skip_chars(source, cursor, " \t\r\n")
        if start == len(source):
            return spans, start
        if source[start] == "#":
            cursor = line_end(source, start)
            continue
        if source[start] == "[":
            return spans, source.rfind("\n", 0, start) + 1
        key_end = start
        while key_end < len(source) and source[key_end] != "=":
            if source[key_end] in "\"'":
                key_end = toml_string_end(source, key_end)
            else:
                key_end += 1
        if key_end == len(source):
            raise ValueError
        (key, marker), = loads(source[start:key_end] + " = ''").items()
        value_start = skip_chars(source, key_end + 1, " \t")
        cursor = toml_value_end(source, value_start)
        if key in TOML_FIELDS and marker == "":
            value_end = value_start + len(source[value_start:cursor].rstrip(" \t\r"))
            spans[key] = value_start, value_end
        cursor = line_end(source, cursor)


def merge_codex(template: str, source: str) -> str:
    import tomllib

    # Keep float spellings for the comparison, including valid TOML NaNs.
    desired = tomllib.loads(template)
    original = tomllib.loads(source, parse_float=lambda token: (token,))
    if set(desired) != set(TOML_FIELDS) or any(
        not isinstance(value, str) or not value for value in desired.values()
    ):
        raise ValueError
    found = set(original) & set(TOML_FIELDS)
    if any(not isinstance(original[key], str) for key in found):
        raise ValueError
    spans, insert = toml_root_spans(source, tomllib.loads)
    if spans.keys() != found:
        raise ValueError
    template_spans, _ = toml_root_spans(template, tomllib.loads)
    if template_spans.keys() != desired.keys():
        raise ValueError
    edits = []
    additions = []
    for key in TOML_FIELDS:
        if key in found and original[key] == desired[key]:
            continue
        start, end = template_spans[key]
        value = template[start:end]
        if key in spans:
            edits.append((*spans[key], value))
        else:
            additions.append(f"{key} = {value}")
    if additions:
        first_break = line_end(source, 0)
        newline = "\r\n" if source[first_break - 1:first_break + 1] == "\r\n" else "\n"
        prefix = newline if insert and source[insert - 1] != "\n" else ""
        edits.append((insert, insert, prefix + newline.join(additions) + newline))
    for start, end, value in sorted(edits, reverse=True):
        source = source[:start] + value + source[end:]
    if tomllib.loads(source, parse_float=lambda token: (token,)) != original | desired:
        raise ValueError
    return source


def unique_object(pairs: list[tuple[str, object]]) -> dict[str, object]:
    result = dict(pairs)
    if len(result) != len(pairs):
        raise ValueError
    return result


def reject_constant(_token: str) -> None:
    raise ValueError


# Keep number spellings rather than converting unrelated values to floats or ints.
JSON_DECODER = json.JSONDecoder(
    object_pairs_hook=unique_object,
    parse_int=lambda token: (token,),
    parse_float=lambda token: (token,),
    parse_constant=reject_constant,
)
JSON_SPACE = " \t\r\n"


def json_members(source: str, start: int) -> tuple[dict[str, tuple[int, int]], int]:
    """Read value spans from a validated object and return its insertion point."""
    if source[start] != "{":
        raise ValueError
    members = {}
    end = start + 1
    cursor = skip_chars(source, end, JSON_SPACE)
    while source[cursor] != "}":
        key, key_end = JSON_DECODER.raw_decode(source, cursor)
        colon = skip_chars(source, key_end, JSON_SPACE)
        value_start = skip_chars(source, colon + 1, JSON_SPACE)
        _, end = JSON_DECODER.raw_decode(source, value_start)
        members[key] = value_start, end
        cursor = skip_chars(source, end, JSON_SPACE)
        if source[cursor] == ",":
            cursor = skip_chars(source, cursor + 1, JSON_SPACE)
    return members, end


def patch_json(source: str, path: tuple[str, ...], value: str) -> str:
    start = skip_chars(source, 0, JSON_SPACE)
    for index, key in enumerate(path):
        members, insert = json_members(source, start)
        if key not in members:
            addition: str | dict = value
            for child in reversed(path[index + 1:]):
                addition = {child: addition}
            separator = ", " if members else ""
            text = separator + json.dumps(key) + ": " + json.dumps(addition)
            return source[:insert] + text + source[insert:]
        start, end = members[key]
    current, _ = JSON_DECODER.raw_decode(source, start)
    if not isinstance(current, str):
        raise ValueError
    if current == value:
        return source
    return source[:start] + json.dumps(value) + source[end:]


def merge_claude(template: str, source: str) -> str:
    desired = JSON_DECODER.decode(template)
    if not isinstance(desired, dict) or set(desired) != {"model", "modelSettings"}:
        raise ValueError
    model = desired["model"]
    settings = desired["modelSettings"]
    if (
        not isinstance(model, str) or not model
        or not isinstance(settings, dict) or set(settings) != {model}
    ):
        raise ValueError
    entry = settings[model]
    if not isinstance(entry, dict) or set(entry) != {"effortLevel"}:
        raise ValueError
    effort = entry["effortLevel"]
    if not isinstance(effort, str) or not effort:
        raise ValueError

    original = JSON_DECODER.decode(source)
    if not isinstance(original, dict):
        raise ValueError
    merged = patch_json(source, ("model",), model)
    merged = patch_json(merged, ("modelSettings", model, "effortLevel"), effort)
    original["model"] = model
    original.setdefault("modelSettings", {}).setdefault(model, {})["effortLevel"] = effort
    if JSON_DECODER.decode(merged) != original:
        raise ValueError
    return merged


def merge_gemini(template: str, source: str) -> str:
    desired = JSON_DECODER.decode(template)
    if not isinstance(desired, dict) or set(desired) != {"model"}:
        raise ValueError
    model_section = desired["model"]
    if not isinstance(model_section, dict) or set(model_section) != {"name"}:
        raise ValueError
    model = model_section["name"]
    if not isinstance(model, str) or not model:
        raise ValueError

    original = JSON_DECODER.decode(source)
    if not isinstance(original, dict):
        raise ValueError
    if "model" in original and not isinstance(original["model"], dict):
        raise ValueError
    merged = patch_json(source, ("model", "name"), model)
    original.setdefault("model", {})["name"] = model
    if JSON_DECODER.decode(merged) != original:
        raise ValueError
    return merged


def write_output(path: Path, data: bytes) -> None:
    fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
    try:
        with os.fdopen(fd, "wb") as output:
            output.write(data)
    except OSError:
        path.unlink()
        raise


def main(args: list[str]) -> int:
    mergers = {"codex": merge_codex, "claude": merge_claude, "gemini": merge_gemini}
    try:
        if sys.version_info < (3, 11) or len(args) != 4 or args[0] not in mergers:
            raise ValueError
        target, template, snapshot, output = args
        contents = mergers[target](
            Path(template).read_bytes().decode(), Path(snapshot).read_bytes().decode()
        )
        write_output(Path(output), contents.encode())
    except (OSError, ValueError, RecursionError):
        print("agent-crew installer: could not merge settings", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
