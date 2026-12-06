"""Check release archive names, contents, checksums and Unix executable permissions."""
import contextlib
import hashlib
import io
from pathlib import Path
import tarfile
import tempfile
import plistlib
import struct
import subprocess
import unittest
from unittest.mock import patch
import zipfile

import package_release


class ReleaseArchiveTests(unittest.TestCase):
    @staticmethod
    def fake_sign(app):
        contents = app / "Contents"
        if not (contents / "Info.plist").is_file() or not (contents / "Resources/icon.icns").is_file():
            raise AssertionError("Signing ran before the bundle was complete")
        signature = contents / "_CodeSignature"
        signature.mkdir()
        (signature / "CodeResources").write_bytes(b"signed resource envelope")

    def test_signing_failure_prevents_archive(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            binary = root / "iClipboard"
            binary.write_bytes(b"example executable")
            target = root / "release.tar.gz"
            with patch.object(package_release, "sign_macos_app", side_effect=subprocess.CalledProcessError(1, "codesign")):
                with self.assertRaises(subprocess.CalledProcessError):
                    package_release.package_macos(binary, {"Version": "1.0.0"}, target, "test")
            self.assertFalse(target.exists(), "An unsigned archive must not be published")

    def test_supported_platforms(self):
        for platform, arch in (("windows", "amd64"), ("linux", "amd64"),
                               ("darwin", "amd64"), ("darwin", "arm64")):
            with self.subTest(platform=platform, arch=arch), tempfile.TemporaryDirectory() as temporary:
                root = Path(temporary)
                (root / "FyneApp.toml").write_text('[Details]\nVersion = "1.0.0"\n', "utf-8")
                executable = "iClipboard.exe" if platform == "windows" else "iClipboard"
                (root / "bin").mkdir()
                (root / "internal/ui/assets").mkdir(parents=True)
                icon = (package_release.ROOT / "internal/ui/assets/icon.png").read_bytes()
                (root / "internal/ui/assets/icon.png").write_bytes(icon)
                payload = b"example executable"
                (root / "bin" / executable).write_bytes(payload)
                with patch.object(package_release, "ROOT", root), \
                        patch.object(package_release.subprocess, "check_output", return_value=f"{platform}\n{arch}\n"), \
                        patch("sys.argv", ["package_release.py"]), \
                        patch.object(package_release, "sign_macos_app", side_effect=self.fake_sign) as signing, \
                        contextlib.redirect_stdout(io.StringIO()):
                    package_release.main()
                self.assertEqual(signing.call_count, 1 if platform == "darwin" else 0)
                system = "mac" if platform == "darwin" else platform
                prefix = f"iClipboard-1.0.0-{system}-{arch}"
                extension = ".zip" if platform == "windows" else ".tar.gz"
                archive = root / "dist" / "release" / (prefix + extension)
                member = prefix + "/" + executable
                if platform == "windows":
                    with zipfile.ZipFile(archive) as packed:
                        self.assertEqual(packed.namelist(), [member])
                        self.assertEqual(packed.read(member), payload)
                else:
                    with tarfile.open(archive, "r:gz") as packed:
                        if platform == "darwin":
                            app = prefix + "/iClipboard.app/Contents/"
                            files = {member.name for member in packed.getmembers() if member.isfile()}
                            self.assertEqual(files, {app+"Info.plist", app+"Resources/icon.icns", app+"MacOS/iClipboard", app+"_CodeSignature/CodeResources"})
                            self.assertEqual(packed.extractfile(app+"_CodeSignature/CodeResources").read(), b"signed resource envelope")
                            info = plistlib.loads(packed.extractfile(app+"Info.plist").read())
                            self.assertEqual(info["CFBundleExecutable"], "iClipboard")
                            self.assertEqual(info["CFBundlePackageType"], "APPL")
                            self.assertIs(info["LSUIElement"], True)
                            self.assertEqual(info["CFBundleIdentifier"], "app.iclipboard.desktop")
                            self.assertEqual(info["CFBundleShortVersionString"], "1.0.0")
                            icns = packed.extractfile(app+"Resources/icon.icns").read()
                            self.assertEqual(icns[:4], b"icns")
                            self.assertEqual(struct.unpack(">I", icns[4:8])[0], len(icns))
                            self.assertEqual(icns[16:], icon)
                            member = app+"MacOS/iClipboard"
                        else:
                            self.assertEqual(packed.getnames(), [member])
                        self.assertEqual(packed.getmember(member).mode, 0o755)
                        self.assertEqual(packed.extractfile(member).read(), payload)
                checksum = archive.with_name(archive.name + ".sha256").read_text("ascii")
                self.assertEqual(checksum, f"{hashlib.sha256(archive.read_bytes()).hexdigest()}  {archive.name}\n")


if __name__ == "__main__":
    unittest.main()
