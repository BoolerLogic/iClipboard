"""Check release contents and Mac packaging inputs without requiring a Mac."""
import contextlib
import hashlib
import io
from pathlib import Path
import plistlib
import runpy
import struct
import subprocess
import tempfile
import unittest
from unittest.mock import patch
import package_release
import verify_macos_release
import tarfile

ROOT = package_release.ROOT


class ReleaseArchiveTests(unittest.TestCase):
    @staticmethod
    def fake_sign(app):
        contents = app / "Contents"
        if not (contents / "Info.plist").is_file() or not (contents / "Resources/icon.icns").is_file():
            raise AssertionError("Signing ran before the bundle was complete")
        signature = contents / "_CodeSignature"
        signature.mkdir()
        (signature / "CodeResources").write_bytes(b"signed resource envelope")

    def fake_dmg(self, app, target):
        contents = app / "Contents"
        self.assertEqual((contents / "_CodeSignature/CodeResources").read_bytes(), b"signed resource envelope")
        info = plistlib.loads((contents / "Info.plist").read_bytes())
        self.assertEqual(info["CFBundleExecutable"], "iClipboard")
        self.assertEqual(info["CFBundlePackageType"], "APPL")
        self.assertIs(info["LSUIElement"], True)
        self.assertEqual(info["CFBundleIdentifier"], "app.iclipboard.desktop")
        self.assertEqual(info["CFBundleShortVersionString"], "1.0.0")
        icon = (contents / "Resources/icon.icns").read_bytes()
        self.assertEqual(icon[:4], b"icns")
        self.assertEqual(struct.unpack(">I", icon[4:8])[0], len(icon))
        self.assertEqual(icon[16:], (ROOT / "internal/ui/assets/icon.png").read_bytes())
        self.assertEqual((contents / "MacOS/iClipboard").read_bytes(), b"example executable")
        self.assertEqual(target.suffix, ".dmg")
        target.write_bytes(b"mock disk image")

    def test_signing_failure_prevents_dmg(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            binary = root / "iClipboard"
            binary.write_bytes(b"example executable")
            target = root / "release.dmg"
            with patch.object(package_release, "sign_macos_app", side_effect=subprocess.CalledProcessError(1, "codesign")), \
                    patch.object(package_release, "build_macos_dmg") as build:
                with self.assertRaises(subprocess.CalledProcessError):
                    package_release.package_macos(binary, {"Version": "1.0.0"}, target, "test")
                build.assert_not_called()
            self.assertFalse(target.exists())

    def test_failed_dmg_does_not_replace_existing_download(self):
        def fail(app, target):
            target.write_bytes(b"partial invalid image")
            raise subprocess.CalledProcessError(1, "dmgbuild")
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            binary = root / "iClipboard"
            binary.write_bytes(b"example executable")
            target = root / "release.dmg"
            target.write_bytes(b"previous complete image")
            with patch.object(package_release, "sign_macos_app", side_effect=self.fake_sign), \
                    patch.object(package_release, "build_macos_dmg", side_effect=fail):
                with self.assertRaises(subprocess.CalledProcessError):
                    package_release.package_macos(binary, {"Version": "1.0.0"}, target, "test")
            self.assertEqual(target.read_bytes(), b"previous complete image")
            self.assertEqual(list(root.glob(".dmg-*")), [])

    def test_supported_platforms(self):
        for platform, arch in (("windows", "amd64"), ("linux", "amd64"), ("darwin", "amd64"), ("darwin", "arm64")):
            with self.subTest(platform=platform, arch=arch), tempfile.TemporaryDirectory() as temporary:
                root = Path(temporary)
                (root / "FyneApp.toml").write_text('[Details]\nVersion = "1.0.0"\n', "utf-8")
                executable = "iClipboard.exe" if platform == "windows" else "iClipboard"
                (root / "bin").mkdir()
                (root / "internal/ui/assets").mkdir(parents=True)
                (root / "internal/ui/assets/icon.png").write_bytes((ROOT / "internal/ui/assets/icon.png").read_bytes())
                payload = b"example executable"
                (root / "bin" / executable).write_bytes(payload)
                with patch.object(package_release, "ROOT", root), \
                        patch.object(package_release.subprocess, "check_output", return_value=f"{platform}\n{arch}\n"), \
                        patch("sys.argv", ["package_release.py"]), \
                        patch.object(package_release, "sign_macos_app", side_effect=self.fake_sign) as signing, \
                        patch.object(package_release, "build_macos_dmg", side_effect=self.fake_dmg) as dmg, \
                        contextlib.redirect_stdout(io.StringIO()):
                    package_release.main()
                self.assertEqual(signing.call_count, int(platform == "darwin"))
                self.assertEqual(dmg.call_count, int(platform == "darwin"))
                system = "mac" if platform == "darwin" else platform
                prefix = f"iClipboard-1.0.0-{system}-{arch}"
                extension = {"windows": ".exe", "darwin": ".dmg"}.get(platform, ".tar.gz")
                target = root / "dist/release" / (prefix + extension)
                if platform == "windows":
                    self.assertEqual(target.read_bytes(), payload)
                elif platform == "linux":
                    with tarfile.open(target, "r:gz") as packed:
                        member = prefix + "/iClipboard"
                        self.assertEqual(packed.getnames(), [member])
                        self.assertEqual(packed.getmember(member).mode, 0o755)
                        self.assertEqual(packed.extractfile(member).read(), payload)
                else:
                    self.assertEqual(target.read_bytes(), b"mock disk image")
                self.assertEqual(target.with_name(target.name + ".sha256").read_text("ascii"),
                                 f"{hashlib.sha256(target.read_bytes()).hexdigest()}  {target.name}\n")

    def test_dmg_settings_and_retina_background(self):
        values = runpy.run_path(str(ROOT / "tools/dmg_settings.py"), init_globals={"defines": {"app": "/tmp/iClipboard.app", "background": "background.png"}})
        self.assertEqual(values["files"], [str(Path("/tmp/iClipboard.app"))])
        self.assertEqual(values["symlinks"], {"Applications": "/Applications"})
        self.assertEqual(values["icon_locations"], {"iClipboard.app": (190, 225), "Applications": (570, 225)})
        self.assertEqual(values["format"], "UDZO")
        self.assertFalse(values["show_toolbar"])
        self.assertFalse(values["show_sidebar"])
        self.assertIsNone(values["arrange_by"])
        self.assertEqual(values["hide_extensions"], [], "Do not add FinderInfo to the signed bundle")
        for name, size in (("background.png", (760, 460)), ("background@2x.png", (1520, 920))):
            data = (ROOT / "build/macos" / name).read_bytes()
            self.assertEqual(data[:8], b"\x89PNG\r\n\x1a\n")
            self.assertEqual(struct.unpack(">II", data[16:24]), size)

    def test_dmg_creation_verifies_image(self):
        with patch.object(package_release.subprocess, "run") as run:
            package_release.build_macos_dmg(Path("/tmp/iClipboard.app"), Path("/tmp/output.dmg"))
        self.assertEqual(run.call_count, 2)
        command = run.call_args_list[0].args[0]
        self.assertEqual(command[1:3], ["-m", "dmgbuild"])
        self.assertIn("app=" + str(Path("/tmp/iClipboard.app")), command)
        self.assertEqual(run.call_args_list[1].args[0], ["hdiutil", "verify", str(Path("/tmp/output.dmg"))])

    def test_native_verifier_unmounts_on_error(self):
        with tempfile.TemporaryDirectory() as temporary:
            directory = Path(temporary)
            image = directory / "installer.dmg"
            image.write_bytes(b"mock image")
            commands = []
            def run(command, **kwargs):
                commands.append(command)
                output = b""
                if command[1] == "attach":
                    self.assertIn("-readonly", command)
                    self.assertIn("-nobrowse", command)
                    output = plistlib.dumps({"system-entities": [{"mount-point": str(directory / "mounted")}]})
                return subprocess.CompletedProcess(command, 0, stdout=output, stderr=b"")
            with patch.object(verify_macos_release.subprocess, "run", side_effect=run):
                with self.assertRaisesRegex(RuntimeError, "invalid installer"):
                    with verify_macos_release.mounted_image(image, directory):
                        raise RuntimeError("invalid installer")
            self.assertEqual([command[1] for command in commands], ["verify", "attach", "detach"])


if __name__ == "__main__":
    unittest.main()