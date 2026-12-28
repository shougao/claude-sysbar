#!/usr/bin/env python3
"""Check a repository's READMEs against the readme-standard skill."""
import re
import sys
from pathlib import Path

LANGS = [
    ("README.md", "English"),
    ("README.zh-CN.md", "简体中文"),
    ("README.ja.md", "日本語"),
    ("README.ko.md", "한국어"),
    ("README.de.md", "Deutsch"),
    ("README.pt-BR.md", "Português"),
    ("README.es.md", "Español"),
]
MAX_LINES = 300
MAX_BADGES = 4
FENCE = re.compile(r"^(```|~~~).*?^\1[ \t]*$", re.M | re.S)


def check(root):
    errors = []
    parsed = {}
    for name, _ in LANGS:
        path = root / name
        if not path.is_file():
            errors.append(f"{name}: missing")
            continue
        text = path.read_text(encoding="utf-8")
        blocks = [m.group(0) for m in FENCE.finditer(text)]
        prose = FENCE.sub("", text)
        images = re.findall(r"!\[([^\]]*)\]\(([^)\s]+)", prose)
        heads = [(len(h), t.strip()) for h, t in re.findall(r"^(#{1,6})\s+(.+)$", prose, re.M)]
        parsed[name] = ([level for level, _ in heads], blocks, [src for _, src in images])

        def bad(message):
            errors.append(f"{name}: {message}")

        want = " | ".join(t if f == name else f"[{t}]({f})" for f, t in LANGS)
        if want not in prose:
            bad(f"language switch must be: {want}")
        if [level for level, _ in heads].count(1) != 1:
            bad("needs exactly one level-1 heading")
        lines = len(text.splitlines())
        if lines > MAX_LINES:
            bad(f"{lines} lines, over {MAX_LINES}; move detail to docs/")
        badges = len(re.findall(r"\[!\[[^\]]*\]\([^)]*\)\]\(", prose))
        if badges > MAX_BADGES:
            bad(f"{badges} badges, over {MAX_BADGES}")
        for alt, src in images:
            if not alt.strip():
                bad(f"image without alt text: {src}")
        for target in re.findall(r"\]\(([^)\s]+)", prose):
            if re.match(r"[a-z][a-z0-9+.-]*:|#|//", target, re.I):
                continue
            if not (root / target.split("#")[0]).exists():
                bad(f"broken link: {target}")
        if name == "README.md":
            titles = [t.lower() for level, t in heads if level == 2]
            for section in ("install", "usage", "license"):
                if not any(t.startswith(section) for t in titles):
                    bad(f"missing section: {section}")
            if titles and not titles[-1].startswith("license"):
                bad("License must be the last section")

    if "README.md" in parsed:
        base = parsed["README.md"]
        for name, value in parsed.items():
            for label, a, b in zip(("heading structure", "code blocks", "images"), base, value):
                if a != b:
                    errors.append(f"{name}: {label} differ from README.md")
    if not any(root.glob("LICENSE*")):
        errors.append("LICENSE: missing")
    return errors


def main():
    root = Path(sys.argv[1] if len(sys.argv) > 1 else ".")
    errors = check(root)
    for e in errors:
        print(e)
    print("README check:", f"{len(errors)} problem(s)" if errors else "ok")
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main())
