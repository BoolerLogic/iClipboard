"""Build a portable macOS package containing all eight unsigned drafts and the signing script."""
from pathlib import Path
import plistlib
import zipfile


ROOT = Path(__file__).resolve().parents[1]
MODES = ("send", "receive", "save_pc", "save_iphone")
LANGUAGES = ("en", "es")
README = """iClipboard Apple Shortcuts

This package contains four English and four Spanish shortcut drafts. Apple signing is
required before they can be imported on an iPhone or iPad.

Sign the drafts
1. Extract this archive on a Mac with Apple Shortcuts installed.
2. Run prepare-shortcuts.command. If macOS blocks it, open Terminal, type sh and a
   space, drag the command file into the Terminal window, then press Return.
3. The script asks Apple's Shortcuts command-line tool to sign all eight drafts.
   Signed files are written to signed/en and signed/es. Logs are saved in signed/Logs.
4. To publish the signed files with the iClipboard source, copy them into the matching
   shortcuts/signed/en and shortcuts/signed/es folders in the repository. Then run
   python3 tools/bundle_shortcuts.py and build the app to include them on its QR page.
   You can also attach a ZIP of the signed folders to a GitHub Release.
5. Open the signed shortcuts from the appropriate language folder and add them to
   Apple Shortcuts. Test each one before distributing a release.

Configure the shortcuts
Each shortcut asks for the computer's IP address or mDNS name, followed by the
iClipboard server port. The iPhone or iPad must have Wi-Fi enabled and be connected
to the same local network as the computer. For an IPv6 address, include brackets.

All eight variants are stored as editable shortcut drafts, with names and setup
questions localized in each file. The generator applies the shared Wi-Fi preflight
to every draft. Send to PC and Save on PC compare the clipboard type with the type
of a reference URL created locally (it is never opened or downloaded). URL addresses
are explicitly converted to text before Base64 encoding; other content keeps its
existing encoding path. The type comparison does not depend on the device language.
The text-save shortcut stores plain text as a .txt file in Files. Changing the iPhone
language does not change the language of an installed shortcut.

Apple signing can fail temporarily. The script retries Apple's HTTP 500 response up
to three times, records a log for every draft and continues with the remaining files.
A signed file still needs to be tested on a device before distribution.
"""


def main():
    target = ROOT / "dist" / "iClipboard-Shortcuts-Mac.zip"
    target.parent.mkdir(parents=True, exist_ok=True)
    prefix = "iClipboard-Shortcuts/"
    drafts = []
    for language in LANGUAGES:
        for mode in MODES:
            path = ROOT / "shortcuts" / "unsigned" / language / (mode + ".shortcut")
            if not path.is_file():
                raise SystemExit(f"Missing unsigned draft: {language}/{mode}.shortcut")
            plistlib.loads(path.read_bytes())
            drafts.append((f"unsigned/{language}/{mode}.shortcut", path))

    def add(archive, name, data, executable=False):
        info = zipfile.ZipInfo(prefix + name)
        info.create_system = 3
        info.external_attr = (0o100755 if executable else 0o100644) << 16
        info.compress_type = zipfile.ZIP_DEFLATED
        archive.writestr(info, data)

    with zipfile.ZipFile(target, "w") as archive:
        add(archive, "prepare-shortcuts.command",
            (ROOT / "scripts" / "prepare-shortcuts.command").read_bytes(), True)
        add(archive, "README.txt", README.encode("utf-8"))
        for name, path in drafts:
            add(archive, name, path.read_bytes())

    with zipfile.ZipFile(target) as archive:
        if archive.testzip() is not None:
            raise RuntimeError("Shortcut package integrity check failed")
    legacy = ROOT / "dist" / "iClipboard-Atajos-Mac.zip"
    legacy.unlink(missing_ok=True)
    print(f"Created {target.name} with {len(drafts)} unsigned drafts and the macOS signing script.")


if __name__ == "__main__":
    main()
