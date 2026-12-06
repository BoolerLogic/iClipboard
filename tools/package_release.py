"""Package the desktop executable or locally signed Mac application bundle."""
import argparse
import hashlib
from pathlib import Path
import plistlib
import re
import shutil
import struct
import subprocess
import tarfile
import tempfile
import tomllib
import zipfile

ROOT = Path(__file__).resolve().parents[1]


def sign_macos_app(app):
    # Replace Go's executable-only signature after all bundle resources exist.
    # '-' is an ad-hoc identity: no account, certificate, keychain or network access.
    subprocess.run(["codesign", "--force", "--sign", "-", "--timestamp=none", str(app)], check=True)
    subprocess.run(["codesign", "--verify", "--deep", "--strict", "--verbose=2", str(app)], check=True)


def package_macos(binary, details, target, prefix):
    with tempfile.TemporaryDirectory(prefix="iclipboard-package-") as temporary:
        app = Path(temporary) / "iClipboard.app"
        contents = app / "Contents"
        (contents / "MacOS").mkdir(parents=True)
        (contents / "Resources").mkdir()
        executable = contents / "MacOS" / "iClipboard"
        shutil.copyfile(binary, executable)
        executable.chmod(0o755)
        (contents / "Info.plist").write_bytes(plistlib.dumps({
            "CFBundleName": "iClipboard",
            "CFBundleDisplayName": "iClipboard",
            "CFBundleIdentifier": details.get("ID", "app.iclipboard.desktop"),
            "CFBundleExecutable": "iClipboard",
            "CFBundlePackageType": "APPL",
            "CFBundleInfoDictionaryVersion": "6.0",
            "CFBundleShortVersionString": details["Version"],
            "CFBundleVersion": str(details.get("Build", 1)),
            "CFBundleIconFile": "icon.icns",
            "NSHighResolutionCapable": True,
            "NSPrincipalClass": "NSApplication",
            "LSUIElement": True,
        }))
        png = (ROOT / "internal/ui/assets/icon.png").read_bytes()
        icon = b"icns" + struct.pack(">I", len(png)+16) + b"ic09" + struct.pack(">I", len(png)+8) + png
        (contents / "Resources" / "icon.icns").write_bytes(icon)
        sign_macos_app(app)
        # Archive the signed files as they are; do not rebuild or edit the bundle.
        def permissions(info):
            info.mode = 0o755 if info.isdir() or info.name.endswith("/Contents/MacOS/iClipboard") else 0o644
            return info

        with tarfile.open(target, "w:gz") as archive:
            archive.add(app, arcname=prefix + "/iClipboard.app", filter=permissions)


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
    target = destination / (prefix + (".zip" if platform == "windows" else ".tar.gz"))
    if platform == "windows":
        with zipfile.ZipFile(target, "w", zipfile.ZIP_DEFLATED) as archive:
            archive.write(binary, prefix + "/" + executable)
    elif platform == "darwin":
        package_macos(binary, details, target, prefix)
    else:
        with tarfile.open(target, "w:gz") as archive:
            info = archive.gettarinfo(str(binary), arcname=prefix + "/" + executable)
            info.mode = 0o755
            with binary.open("rb") as source:
                archive.addfile(info, source)
    digest = hashlib.sha256(target.read_bytes()).hexdigest()
    target.with_name(target.name + ".sha256").write_bytes(f"{digest}  {target.name}\n".encode("ascii"))
    print(f"Created {target.name} containing " + ("locally signed iClipboard.app." if platform == "darwin" else executable + "."))


if __name__ == "__main__":
    main()
