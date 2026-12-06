"""Embed license notices for every supported desktop platform before building."""
import argparse
import json
import os
from pathlib import Path
import re
import subprocess

ROOT = Path(__file__).resolve().parents[1]
LICENSE_NAME = re.compile(r"(^|[-_.])(licen[cs]e|copying|notice|ofl|patents|copyright)([-_.]|$)", re.I)


def go(*args, env=None):
    return subprocess.check_output(["go", *args], cwd=ROOT, text=True, encoding="utf-8", env=env).strip()


def notices(go_root):
    sections = [("iClipboard / LICENSE", (ROOT / "LICENSE").read_text("utf-8"))]
    for name in ("LICENSE", "AUTHORS", "PATENTS"):
        path = Path(go_root) / name
        if path.is_file():
            sections.append((f"Go standard library / {name}", path.read_text("utf-8", errors="replace")))
    modules = {}
    for platform, arch in (("windows", "amd64"), ("linux", "amd64"),
                           ("darwin", "arm64"), ("darwin", "amd64")):
        env = dict(os.environ, GOOS=platform, GOARCH=arch, CGO_ENABLED="1")
        data = go("list", "-mod=readonly", "-deps", "-json", "./cmd/iclipboard", env=env)
        decoder = json.JSONDecoder()
        while data.strip():
            package, end = decoder.raw_decode(data.lstrip())
            data = data.lstrip()[end:]
            module = package.get("Module")
            if module and not module.get("Main"):
                modules[module["Path"]] = module
    for name, module in sorted(modules.items()):
        effective = module.get("Replace", module)
        directory = Path(effective.get("Dir", module.get("Dir", "")))
        files = sorted((path for path in directory.rglob("*")
                       if path.is_file() and LICENSE_NAME.search(path.name)
                       and path.suffix.lower() not in (".go", ".py", ".json", ".png", ".svg")),
                       key=lambda path: path.relative_to(directory).as_posix())
        if not files:
            raise RuntimeError(f"No license notices found for {name}")
        version = module.get("Version", "local")
        for path in files:
            label = f"{name}@{version} / {path.relative_to(directory).as_posix()}"
            sections.append((label, path.read_text("utf-8", errors="replace")))
    return [{"name": name, "text": text.rstrip() + "\n"} for name, text in sections]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="fail if embedded notices need updating")
    args = parser.parse_args()
    document = (json.dumps(notices(go("env", "GOROOT")), ensure_ascii=False, indent=2) + "\n").encode("utf-8")
    target = ROOT / "internal" / "licenses" / "notices.json"
    if args.check:
        if target.read_bytes() != document:
            raise SystemExit("Embedded licenses need updating: python tools/bundle_licenses.py")
        print("Embedded licenses are up to date for Windows, Linux and Mac (Intel / Apple Silicon).")
    else:
        target.write_bytes(document)
        print("Embedded licenses for Windows, Linux and Mac (Intel / Apple Silicon).")


if __name__ == "__main__":
    main()
