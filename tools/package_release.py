"""Package the desktop executable or Mac application bundle with embedded license notices."""
import argparse
import hashlib
import io
from pathlib import Path
import re
import plistlib
import struct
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
    details = tomllib.loads((ROOT / "FyneApp.toml").read_text("utf-8"))["Details"]
    version = details["Version"]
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
            if platform == "darwin":
                app = prefix + "/iClipboard.app/Contents/"
                info_plist = plistlib.dumps({
                    "CFBundleName": "iClipboard",
                    "CFBundleDisplayName": "iClipboard",
                    "CFBundleIdentifier": details.get("ID", "app.iclipboard.desktop"),
                    "CFBundleExecutable": "iClipboard",
                    "CFBundlePackageType": "APPL",
                    "CFBundleInfoDictionaryVersion": "6.0",
                    "CFBundleShortVersionString": version,
                    "CFBundleVersion": str(details.get("Build", 1)),
                    "CFBundleIconFile": "icon.icns",
                    "NSHighResolutionCapable": True,
                    "NSPrincipalClass": "NSApplication",
                })
                png = (ROOT / "internal/ui/assets/icon.png").read_bytes()
                icon = b"icns" + struct.pack(">I", len(png)+16) + b"ic09" + struct.pack(">I", len(png)+8) + png
                for name, data, mode in (("Info.plist", info_plist, 0o644),
                                          ("Resources/icon.icns", icon, 0o644),
                                          ("MacOS/iClipboard", binary.read_bytes(), 0o755)):
                    info = tarfile.TarInfo(app + name)
                    info.mode, info.size = mode, len(data)
                    archive.addfile(info, io.BytesIO(data))
            else:
                info = archive.gettarinfo(str(binary), arcname=prefix + "/" + executable)
                info.mode = 0o755
                with binary.open("rb") as source:
                    archive.addfile(info, source)
    digest = hashlib.sha256(target.read_bytes()).hexdigest()
    target.with_name(target.name + ".sha256").write_bytes(f"{digest}  {target.name}\n".encode("ascii"))
    print(f"Created {target.name} containing " + ("iClipboard.app." if platform == "darwin" else executable + "."))


if __name__ == "__main__":
    main()
