"""Package the current platform's executable and license notices for a release."""
import argparse
import hashlib
import io
import json
from pathlib import Path
import re
import subprocess
import tarfile
import tomllib
import zipfile

ROOT = Path(__file__).resolve().parents[1]
LICENSE_NAME = re.compile(r"(^|[-_.])(licen[cs]e|copying|notice|ofl|patents|copyright)([-_.]|$)", re.I)


def go(*args):
    return subprocess.check_output(["go", *args], cwd=ROOT, text=True, encoding="utf-8").strip()


def notices(go_root):
    sections = []
    for name in ("LICENSE", "AUTHORS", "PATENTS"):
        path = Path(go_root) / name
        if path.is_file():
            sections.append((f"Go standard library / {name}", path.read_text("utf-8", errors="replace")))
    data = go("list", "-mod=readonly", "-deps", "-json", "./cmd/iclipboard")
    decoder = json.JSONDecoder()
    modules = {}
    while data.strip():
        package, end = decoder.raw_decode(data.lstrip())
        data = data.lstrip()[end:]
        module = package.get("Module")
        if module and not module.get("Main"):
            modules[module["Path"]] = module
    for name, module in sorted(modules.items()):
        effective = module.get("Replace", module)
        directory = Path(effective.get("Dir", module.get("Dir", "")))
        files = sorted(path for path in directory.rglob("*")
                       if path.is_file() and LICENSE_NAME.search(path.name)
                       and path.suffix.lower() not in (".go", ".py", ".json", ".png", ".svg"))
        if not files:
            raise RuntimeError(f"No license notices found for {name}")
        version = module.get("Version", "local")
        for path in files:
            label = f"{name}@{version} / {path.relative_to(directory).as_posix()}"
            sections.append((label, path.read_text("utf-8", errors="replace")))
    heading = "Third-party license and copyright notices\n\nDependencies retain their original licenses.\n"
    return (heading + "".join(f"\n{'=' * 72}\n{name}\n{'=' * 72}\n\n{text.rstrip()}\n"
                              for name, text in sections)).encode("utf-8")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path)
    args = parser.parse_args()
    platform, arch, go_root = go("env", "GOOS", "GOARCH", "GOROOT").splitlines()
    version = tomllib.loads((ROOT / "FyneApp.toml").read_text("utf-8"))["Details"]["Version"]
    if not re.fullmatch(r"\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?", version):
        raise ValueError("Invalid release version")
    executable = "iClipboard.exe" if platform == "windows" else "iclipboard"
    binary = args.binary or ROOT / "bin" / executable
    if not binary.is_file():
        raise FileNotFoundError(binary)
    prefix = f"iClipboard-{version}-{platform}-{arch}"
    destination = ROOT / "dist" / "release"
    destination.mkdir(parents=True, exist_ok=True)
    files = {
        "LICENSE": (ROOT / "LICENSE").read_bytes(),
        "THIRD_PARTY_LICENSES.txt": notices(go_root),
    }
    if platform == "windows":
        target = destination / (prefix + ".zip")
        with zipfile.ZipFile(target, "w", zipfile.ZIP_DEFLATED) as archive:
            archive.write(binary, prefix + "/" + executable)
            for name, data in files.items():
                archive.writestr(prefix + "/" + name, data)
    else:
        target = destination / (prefix + ".tar.gz")
        with tarfile.open(target, "w:gz") as archive:
            archive.add(binary, arcname=prefix + "/" + executable, recursive=False)
            for name, data in files.items():
                info = tarfile.TarInfo(prefix + "/" + name)
                info.mode = 0o644
                info.size = len(data)
                archive.addfile(info, io.BytesIO(data))
    digest = hashlib.sha256(target.read_bytes()).hexdigest()
    target.with_name(target.name + ".sha256").write_bytes(f"{digest}  {target.name}\n".encode("ascii"))
    print(f"Created {target.name} with the executable and license notices.")


if __name__ == "__main__":
    main()
