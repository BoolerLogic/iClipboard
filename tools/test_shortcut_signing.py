# Exercise the POSIX signing wrapper without contacting Apple.
import os
from pathlib import Path
import subprocess
import tempfile

if os.name != "posix":
    print("Signing wrapper checks need a POSIX shell; run them on macOS, Linux or WSL.")
    raise SystemExit(0)

ROOT = Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory(prefix="iclipboard-signing-") as temp:
    root = Path(temp)
    bundle = root / "iClipboard-Shortcuts"
    source = bundle / "unsigned"
    binaries = root / "bin"
    binaries.mkdir()
    state = root / "state"
    state.mkdir()
    signed = bundle / "signed"
    (signed / "en").mkdir(parents=True)
    previous = signed / "en" / "send.shortcut"
    previous.write_bytes(b"AEA1previous-complete-set")

    for language in ("en", "es"):
        (source / language).mkdir(parents=True)
        for name in ("send", "receive", "save_pc", "save_iphone"):
            (source / language / (name + ".shortcut")).write_text("test input")

    script = bundle / "prepare-shortcuts.command"
    script.write_bytes((ROOT / "scripts" / "prepare-shortcuts.command").read_bytes())

    def executable(name, body):
        path = binaries / name
        path.write_text(body)
        path.chmod(0o755)

    executable("shortcuts", '''#!/usr/bin/env python3
import os,sys
from pathlib import Path
args=sys.argv
source=Path(args[args.index('--input')+1])
target=Path(args[args.index('--output')+1])
key=source.parent.name+'-'+source.stem
counter=Path(os.environ['SIGN_TEST_STATE'])/key
attempt=int(counter.read_text())+1 if counter.exists() else 1
counter.write_text(str(attempt))
if key=='en-send' and attempt==1:
    print('Error: The operation couldn?t be completed. (NSURLErrorDomain error 500.)')
    sys.exit(1)
if key=='en-receive':
    print('Error: The operation couldn?t be completed. (NSURLErrorDomain error 500.)')
    sys.exit(1)
if key=='en-save_pc':
    print('Error: invalid workflow')
    sys.exit(1)
target.write_bytes(b'AEA1fake-container-for-wrapper-test')
''')
    executable("plutil", r'''#!/bin/sh
case "$*" in *en/save_iphone*) echo 'Invalid plist'; exit 1 ;; esac
exit 0
''')
    executable("sleep", "#!/bin/sh\nexit 0\n")
    executable("open", "#!/bin/sh\nexit 0\n")
    env = dict(os.environ, PATH=str(binaries) + os.pathsep + os.environ["PATH"], SIGN_TEST_STATE=str(state))
    result = subprocess.run(["sh", str(script)], input="\n", text=True, capture_output=True, env=env, timeout=15)
    assert result.returncode == 1, result.stdout + result.stderr
    counts = {key: int((state / key).read_text()) if (state / key).exists() else 0
              for key in ("en-send", "en-receive", "en-save_pc", "en-save_iphone")}
    assert counts == {"en-send": 2, "en-receive": 3, "en-save_pc": 1, "en-save_iphone": 0}, counts
    assert "Apple Shortcuts signed: 5 of 8." in result.stdout, result.stdout
    assert previous.read_bytes() == b"AEA1previous-complete-set", "partial signing replaced the previous collection"
    assert not list(signed.rglob("*.tmp-*.shortcut")), "temporary output was not cleaned"
    assert (signed / "Logs" / "en" / "receive.shortcut.log").exists()
print("Signing wrapper checks cover bounded retries, continued processing, logs and safe collection replacement.")
