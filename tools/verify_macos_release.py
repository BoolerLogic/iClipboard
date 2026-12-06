"""Verify the shipped Mac bundle and launch it through LaunchServices on a Mac."""
import argparse
import json
import os
from pathlib import Path
import plistlib
import shutil
import socket
import subprocess
import tarfile
import tempfile
import time
from urllib.error import URLError
from urllib.request import build_opener, ProxyHandler, Request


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


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("archive", type=Path)
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="iclipboard-verify-") as temporary:
        directory = Path(temporary)
        with tarfile.open(args.archive, "r:gz") as archive:
            archive.extractall(directory, filter="data")
        apps = list(directory.glob("*/iClipboard.app"))
        if len(apps) != 1:
            raise RuntimeError("Expected exactly one application bundle")
        app = apps[0]
        subprocess.run(["plutil", "-lint", str(app / "Contents/Info.plist")], check=True)
        verify(app)
        signature = subprocess.run(["codesign", "--display", "--verbose=4", str(app)],
                                   check=True, capture_output=True, text=True)
        if "Signature=adhoc" not in signature.stderr:
            raise RuntimeError("Expected the account-free ad-hoc signature")
        # Prove resource sealing is enforced, rather than only testing the executable.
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
        # Browser downloads add this attribute. It must not break signature integrity.
        # Gatekeeper's manual user approval is a separate policy, not a signing test.
        subprocess.run(["xattr", "-w", "com.apple.quarantine", "0083;00000000;iClipboard-CI;", str(app)], check=True)
        verify(app)
        print("Extracted bundle: valid ad-hoc signature, including with quarantine metadata.")


if __name__ == "__main__":
    main()
