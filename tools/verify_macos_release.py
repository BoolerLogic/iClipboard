"""Verify the shipped Mac bundle and launch it through LaunchServices on a Mac."""
import argparse
from contextlib import contextmanager
import json
import os
from pathlib import Path
import plistlib
import platform
import runpy
import shutil
import socket
import struct
import subprocess
import tempfile
import time
import tomllib
from urllib.error import URLError
from urllib.request import build_opener, ProxyHandler, Request


def verify_payload(app):
    root = Path(__file__).resolve().parents[1]
    details = tomllib.loads((root / "FyneApp.toml").read_text("utf-8"))["Details"]
    info = plistlib.loads((app / "Contents/Info.plist").read_bytes())
    if (info.get("CFBundleShortVersionString") != details["Version"]
            or info.get("CFBundleVersion") != str(details["Build"])
            or info.get("CFBundleIdentifier") != details["ID"]
            or info.get("CFBundleExecutable") != "iClipboard"
            or info.get("LSUIElement") is not True):
        raise RuntimeError("The shipped application has incorrect bundle metadata")
    executable = app / "Contents/MacOS/iClipboard"
    binary = executable.read_bytes()
    expected_cpu = {"arm64": 0x100000c, "x86_64": 0x1000007}.get(platform.machine())
    if (binary[:4] != b"\xcf\xfa\xed\xfe" or len(binary) < 32
            or struct.unpack_from("<I", binary, 4)[0] != expected_cpu):
        raise RuntimeError("The shipped executable has the wrong architecture")
    if b"iClipboard \xc2\xb7 " + details["Version"].encode("ascii") not in binary:
        raise RuntimeError("The UI version does not match the release")
    if (root / "internal/licenses/notices.json").read_bytes() not in binary:
        raise RuntimeError("Required internal license notices are missing")
    for language in ("en", "es"):
        for mode in ("send", "receive", "save_pc", "save_iphone"):
            shortcut = root / "shortcuts/signed" / language / (mode + ".shortcut")
            if shortcut.read_bytes() not in binary:
                raise RuntimeError("A signed shortcut is missing from the shipped executable")
    revision = os.environ.get("GITHUB_SHA")
    if revision and (b"vcs.revision=" + revision.encode("ascii") not in binary or b"vcs.modified=false" not in binary):
        raise RuntimeError("The shipped executable does not match the clean CI source commit")
    print("Shipped payload verified: version, architecture, source commit, internal notices and all signed shortcuts.")


def verify(app):
    subprocess.run(["codesign", "--verify", "--deep", "--strict", "--verbose=2", str(app)], check=True)


def launch(app, directory):
    with socket.socket() as available:
        available.bind(("127.0.0.1", 0))
        port = available.getsockname()[1]
    config = directory / "config.json"
    config.write_text(json.dumps({"listen_host": "127.0.0.1", "port": port,
                                 "language": "en", "mdns": False, "autostart": False,
                                 "notifications": "off", "download_dir": str(directory)}), "utf-8")
    control = config.with_name(config.name + ".control.json")
    http = build_opener(ProxyHandler({}))
    # open uses LaunchServices, the same mechanism Finder uses. -W waits for exit.
    stdout = directory / "app-stdout.log"
    stderr = directory / "app-stderr.log"
    opened = subprocess.Popen(["open", "-n", "-W", "--stdout", str(stdout), "--stderr", str(stderr),
                               str(app), "--args", "--config", str(config), "--no-autostart"])
    record = None
    ready = False
    try:
        deadline = time.monotonic() + 40
        while time.monotonic() < deadline:
            if opened.poll() is not None:
                raise RuntimeError(f"LaunchServices exited before the app was ready: {opened.returncode}")
            try:
                if control.exists():
                    record = json.loads(control.read_text("utf-8"))
                with http.open(f"http://127.0.0.1:{port}/v1/health", timeout=1) as response:
                    if response.status == 200 and record:
                        break
            except (URLError, OSError, json.JSONDecodeError):
                pass
            time.sleep(0.2)
        else:
            raise RuntimeError("The Mac application did not start its HTTP server")
        if Path(record["executable"]).resolve() != (app / "Contents/MacOS/iClipboard").resolve():
            raise RuntimeError("The running executable does not belong to this bundle")
        request = Request(f'http://127.0.0.1:{record["port"]}/show', method="POST",
                          headers={"Authorization": "Bearer " + record["secret"]})
        with http.open(request, timeout=5) as response:
            if response.status != 204:
                raise RuntimeError("The graphical window did not respond")
        ready = True
        print("Finder-style launch: HTTP server ready and graphical window responsive.")
    except Exception:
        # Hosted Mac VMs may have no OpenGL pixel formats. This is a documented
        # GUI-test limitation, not signature or Gatekeeper approval. Never waive
        # signature failures, or any other startup error, on these runners.
        diagnostic = stderr.read_text("utf-8", errors="replace") if stderr.exists() else ""
        no_graphics = "FormatUnavailable: NSGL: Failed to find a suitable pixel format" in diagnostic
        if not ready and os.environ.get("GITHUB_ACTIONS") == "true" and no_graphics:
            print("::warning::GUI smoke unavailable: this hosted Mac has no usable OpenGL pixel format. Signature checks remain mandatory.", flush=True)
            return False
        for path in (stdout, stderr, directory / "iclipboard.log"):
            if path.exists():
                print(f"Application diagnostic ({path.name}):\n" + path.read_text("utf-8", errors="replace")[-16000:], flush=True)
        reports = Path.home() / "Library/Logs/DiagnosticReports"
        for path in sorted(reports.glob("iClipboard*"))[-2:]:
            print(f"Crash report ({path.name}):\n" + path.read_text("utf-8", errors="replace")[:12000], flush=True)
        raise
    finally:
        if record and opened.poll() is None:
            request = Request(f'http://127.0.0.1:{record["port"]}/quit', method="POST",
                              headers={"Authorization": "Bearer " + record["secret"]})
            with http.open(request, timeout=5) as response:
                if response.status != 204:
                    raise RuntimeError("The application rejected the quit request")
        try:
            opened.wait(timeout=12)
        except subprocess.TimeoutExpired:
            opened.kill()
            opened.wait()
            raise RuntimeError("The app did not terminate after the quit request")
        if ready:
            if control.exists():
                raise RuntimeError("The app left its control file after exiting")
            print("Application exited cleanly.")


@contextmanager
def mounted_image(image, directory):
    mount = directory / "mounted"
    mount.mkdir()
    subprocess.run(["hdiutil", "verify", str(image)], check=True)
    attached = subprocess.run(["hdiutil", "attach", "-readonly", "-nobrowse", "-plist",
                               "-mountpoint", str(mount), str(image.resolve())],
                              check=True, capture_output=True)
    try:
        result = plistlib.loads(attached.stdout)
        if not any(entity.get("mount-point") and Path(entity["mount-point"]).resolve() == mount.resolve()
                   for entity in result.get("system-entities", [])):
            raise RuntimeError("The disk image was not mounted at the requested location")
        yield mount
    finally:
        for attempt in range(3):
            detached = subprocess.run(["hdiutil", "detach", str(mount)], capture_output=True)
            if detached.returncode == 0:
                break
            if attempt < 2:
                time.sleep(1)
        else:
            subprocess.run(["hdiutil", "detach", "-force", str(mount)], check=True)


def verify_layout(volume):
    from ds_store import DSStore

    app = volume / "iClipboard.app"
    applications = volume / "Applications"
    if not app.is_dir() or not applications.is_symlink() or os.readlink(applications) != "/Applications":
        raise RuntimeError("The DMG must contain iClipboard.app and a link to /Applications")
    if {p.name for p in volume.iterdir() if not p.name.startswith(".")} != {"iClipboard.app", "Applications"}:
        raise RuntimeError("Unexpected visible items in the installer")
    backgrounds = list(volume.glob(".background.*"))
    if len(backgrounds) != 1 or backgrounds[0].stat().st_size == 0:
        raise RuntimeError("Missing installer background")
    settings = runpy.run_path(str(Path(__file__).with_name("dmg_settings.py")),
                             init_globals={"defines": {"app": str(app), "background": str(backgrounds[0])}})
    with DSStore.open(str(volume / ".DS_Store"), "r") as store:
        for name, position in settings["icon_locations"].items():
            if tuple(store[name]["Iloc"]) != position:
                raise RuntimeError("Incorrect installer icon placement: " + name)
        window = store["."]["bwsp"]
        view = store["."]["icvp"]
        width, height = settings["window_rect"][1]
        if (str(width) + ", " + str(height)) not in window["WindowBounds"]:
            raise RuntimeError("Incorrect installer window size")
        if window["ShowToolbar"] or window["ShowSidebar"] or view["backgroundType"] != 2:
            raise RuntimeError("Incorrect installer view or missing background alias")
    verify(app)
    verify_payload(app)
    print("DMG verified: read-only image, signed app, Applications shortcut, background and icon layout.")
    return app


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("archive", type=Path)
    args = parser.parse_args()
    if args.archive.suffix != ".dmg":
        parser.error("Expected a .dmg installer")
    with tempfile.TemporaryDirectory(prefix="iclipboard-verify-") as temporary:
        directory = Path(temporary)
        with mounted_image(args.archive, directory) as volume:
            source = verify_layout(volume)
            # Test the installed copy, as after dragging to Applications; never
            # launch or change files on the read-only installation volume.
            app = directory / "installed/iClipboard.app"
            shutil.copytree(source, app, symlinks=True)
        subprocess.run(["plutil", "-lint", str(app / "Contents/Info.plist")], check=True)
        verify(app)
        signature = subprocess.run(["codesign", "--display", "--verbose=4", str(app)],
                                   check=True, capture_output=True, text=True)
        if "Signature=adhoc" not in signature.stderr:
            raise RuntimeError("Expected the account-free ad-hoc signature")
        tampered = directory / "tampered.app"
        shutil.copytree(app, tampered)
        info = tampered / "Contents/Info.plist"
        document = plistlib.loads(info.read_bytes())
        document["CFBundleDisplayName"] = "Tampered"
        info.write_bytes(plistlib.dumps(document))
        invalid = subprocess.run(["codesign", "--verify", "--deep", "--strict", str(tampered)],
                                 capture_output=True, text=True)
        if invalid.returncode == 0:
            raise RuntimeError("A modified bundle incorrectly passed signature verification")
        print("Modified bundle correctly rejected by codesign.")
        launch(app, directory)
        subprocess.run(["xattr", "-w", "com.apple.quarantine", "0083;00000000;iClipboard-CI;", str(app)], check=True)
        verify(app)
        print("Installed bundle: valid ad-hoc signature, including with quarantine metadata.")


if __name__ == "__main__":
    main()
