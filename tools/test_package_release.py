"""Check release archive names, contents, checksums and Unix executable permissions."""
import contextlib
import hashlib
import io
from pathlib import Path
import tarfile
import tempfile
import unittest
from unittest.mock import patch
import zipfile

import package_release


class ReleaseArchiveTests(unittest.TestCase):
    def test_supported_platforms(self):
        for platform, arch in (("windows", "amd64"), ("linux", "amd64"),
                               ("darwin", "amd64"), ("darwin", "arm64")):
            with self.subTest(platform=platform, arch=arch), tempfile.TemporaryDirectory() as temporary:
                root = Path(temporary)
                (root / "FyneApp.toml").write_text('[Details]\nVersion = "1.0.0"\n', "utf-8")
                executable = "iClipboard.exe" if platform == "windows" else "iClipboard"
                (root / "bin").mkdir()
                payload = b"example executable"
                (root / "bin" / executable).write_bytes(payload)
                with patch.object(package_release, "ROOT", root), \
                        patch.object(package_release.subprocess, "check_output", return_value=f"{platform}\n{arch}\n"), \
                        patch("sys.argv", ["package_release.py"]), contextlib.redirect_stdout(io.StringIO()):
                    package_release.main()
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
                        self.assertEqual(packed.getnames(), [member])
                        self.assertEqual(packed.getmember(member).mode, 0o755)
                        self.assertEqual(packed.extractfile(member).read(), payload)
                checksum = archive.with_name(archive.name + ".sha256").read_text("ascii")
                self.assertEqual(checksum, f"{hashlib.sha256(archive.read_bytes()).hexdigest()}  {archive.name}\n")


if __name__ == "__main__":
    unittest.main()
