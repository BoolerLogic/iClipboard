"""Package only the current platform's executable; license notices are embedded in it."""
import argparse
import hashlib
from pathlib import Path
import re
import subprocess
import tarfile
import tomllib
import zipfile

ROOT = Path(__file__).resolve().parents[1]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path)
    args = parser.parse_args()
    platform, arch = subprocess.check_output(
        ["go", "env", "GOOS", "GOARCH"], cwd=ROOT, text=True, encoding="utf-8").splitlines()
    version = tomllib.loads((ROOT / "FyneApp.toml").read_text("utf-8"))["Details"]["Version"]
    if not re.fullmatch(r"\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?", version):
        raise ValueError("Invalid release version")
    executable = "iClipboard.exe" if platform == "windows" else "iClipboard"
    binary = args.binary or ROOT / "bin" / executable
    if not binary.is_file():
        raise FileNotFoundError(binary)
    system = "mac" if platform == "darwin" else platform
    prefix = f"iClipboard-{version}-{system}-{arch}"
    destination = ROOT / "dist" / "release"
    destination.mkdir(parents=True, exist_ok=True)
    if platform == "windows":
        target = destination / (prefix + ".zip")
        with zipfile.ZipFile(target, "w", zipfile.ZIP_DEFLATED) as archive:
            archive.write(binary, prefix + "/" + executable)
    else:
        target = destination / (prefix + ".tar.gz")
        with tarfile.open(target, "w:gz") as archive:
            info = archive.gettarinfo(str(binary), arcname=prefix + "/" + executable)
            info.mode = 0o755
            with binary.open("rb") as source:
                archive.addfile(info, source)
    digest = hashlib.sha256(target.read_bytes()).hexdigest()
    target.with_name(target.name + ".sha256").write_bytes(f"{digest}  {target.name}\n".encode("ascii"))
    print(f"Created {target.name} containing only {executable}.")


if __name__ == "__main__":
    main()
