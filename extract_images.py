#!/usr/bin/env python3
"""Extract base64 data: URI images from a markdown file into real files.

Reference definitions of the form

    [image1]: <data:image/png;base64,iVBORw0...>

are replaced with

    [image1]: assets/image1.png

which keeps the images rendering while removing the enormous single lines
that stop editors from previewing the document.
"""
import base64
import pathlib
import re
import sys

DEF_RE = re.compile(
    r"^(?P<label>\[[^\]]+\]):\s*<?data:image/(?P<ext>[a-zA-Z0-9+]+);base64,"
    r"(?P<payload>[A-Za-z0-9+/=]+)>?\s*$"
)

def main(src_path, assets_dirname="assets"):
    src = pathlib.Path(src_path)
    assets = src.parent / assets_dirname
    lines = src.read_text(encoding="utf-8").split("\n")

    assets.mkdir(exist_ok=True)
    extracted = []

    for i, line in enumerate(lines):
        m = DEF_RE.match(line)
        if not m:
            continue

        label = m.group("label")
        ext = m.group("ext").lower()
        ext = {"jpeg": "jpg", "svg+xml": "svg"}.get(ext, ext)
        name = re.sub(r"[^A-Za-z0-9_.-]", "_", label.strip("[]")) + "." + ext

        data = base64.b64decode(m.group("payload"))
        (assets / name).write_bytes(data)

        lines[i] = f"{label}: {assets_dirname}/{name}"
        extracted.append((label, name, len(line), len(data)))

    src.write_text("\n".join(lines), encoding="utf-8")

    for label, name, was, size in extracted:
        print(f"  {label} -> {assets_dirname}/{name}  "
              f"({was:,} B of markdown -> {size:,} B on disk)")
    print(f"extracted {len(extracted)} image(s)")

if __name__ == "__main__":
    main(sys.argv[1])
