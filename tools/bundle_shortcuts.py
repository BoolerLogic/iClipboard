"""Copy all eight signed language variants into the Go embed assets for a release."""
import argparse
from pathlib import Path
import tempfile


ROOT = Path(__file__).resolve().parents[1]
LANGUAGES = ("en", "es")
SHORTCUTS = ("send", "receive", "save_pc", "save_iphone")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, default=ROOT / "shortcuts" / "signed")
    args = parser.parse_args()
    source = args.source.resolve()
    files = {}
    for language in LANGUAGES:
        for shortcut in SHORTCUTS:
            path = source / language / (shortcut + ".shortcut")
            if not path.is_file():
                raise SystemExit(f"Missing signed shortcut: {language}/{shortcut}.shortcut")
            if path.stat().st_size > 10 * 1024 * 1024:
                raise SystemExit(f"Shortcut exceeds the 10 MiB release limit: {path.name}")
            data = path.read_bytes()
            if len(data) <= 4 or not data.startswith(b"AEA1"):
                raise SystemExit(f"{path} is not an Apple-signed shortcut container.")
            files[(language, shortcut)] = data

    destination = ROOT / "internal" / "shortcuts" / "assets"
    staged = {}
    try:
        for (language, shortcut), data in files.items():
            target_dir = destination / language
            target_dir.mkdir(parents=True, exist_ok=True)
            with tempfile.NamedTemporaryFile(dir=target_dir, prefix=".shortcut-", delete=False) as handle:
                handle.write(data)
                staged[(language, shortcut)] = Path(handle.name)
        for (language, shortcut), temporary in staged.items():
            temporary.replace(destination / language / (shortcut + ".shortcut"))
    finally:
        for temporary in staged.values():
            temporary.unlink(missing_ok=True)
    for legacy in destination.glob("*.shortcut"):
        legacy.unlink()
    print("Embedded all 8 signed shortcuts (4 English and 4 Spanish).")


if __name__ == "__main__":
    main()
