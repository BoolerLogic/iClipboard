# iClipboard

[Español](README.md) | **English**

<p align="center">
  <img src="internal/ui/assets/icon.png" width="128" alt="iClipboard icon">
</p>

iClipboard connects the clipboard on an iPhone or iPad with a Windows, macOS or Linux computer. The desktop app runs an HTTP server that lets you transfer text and images or save them as files.

By default, the app listens on all IPv4 interfaces (`0.0.0.0`), on port `8787`. The default mDNS name is `iclipboard.local`. You can change these settings under **Connection**.

Connect using the computer's IP address or an mDNS `.local` name. To use the shortcuts, the iPhone or iPad must be connected over Wi-Fi to the same local network as the computer. The server has no password; use it only on trusted networks and do not expose its port to the Internet.

## Downloads

iClipboard releases for Windows, macOS and Linux will be available on [**GitHub Releases**](https://github.com/BoolerLogic/iClipboard/releases/). Each release will include four Apple shortcuts in Spanish and four in English, signed by the project maintainer. You can download and install them from the app's **Shortcuts** page.

Windows is distributed as a direct `.exe` download, without a ZIP. On Mac, open the `.dmg` and drag **iClipboard** onto the **Applications** shortcut. Eject the disk image, then open the app from Applications. Choose `mac-arm64` for Apple Silicon (M1 or later) or `mac-amd64` for Intel. Linux keeps the executable inside a `.tar.gz` archive.

On Mac we use a free local (ad-hoc) signature, without an Apple account or notarization. If macOS blocks the first launch, go to **System Settings → Privacy & Security → Open Anyway** and confirm. [Apple instructions](https://support.apple.com/en-us/102445).

## Apple Shortcuts

The app includes four shortcuts in Spanish and four in English. Each shortcut asks for the computer's IP address or mDNS name and the iClipboard server port.

| Shortcut | What it does |
|---|---|
| **Send to PC - iClipboard** | Sends text or an image from the iPhone or iPad clipboard to the computer's clipboard. |
| **Get from PC - iClipboard** | Copies text or an image from the computer's clipboard to the iPhone or iPad clipboard. |
| **Save on PC - iClipboard** | Saves text or an image copied on the Apple device as a file on the computer. |
| **Save on iPhone - iClipboard** | Saves the computer's clipboard content on the iPhone or iPad: images in Photos and text as a `.txt` file in Files. |

Before proceeding, the shortcuts check that the device is connected to Wi-Fi. If no connection is detected, they display an alert and stop. The computer and the Apple device must be connected to the same network.

### Editing and signing the shortcuts

Editable drafts are in `shortcuts/unsigned/`. They must be signed by Apple before they can be imported. To apply the shared behavior updates, run this command from the project root:

```sh
python3 tools/generate_shortcuts.py
```

To prepare a package that you can transfer to a Mac:

```sh
python3 tools/package_shortcuts.py
```

This creates `dist/iClipboard-Shortcuts-Mac.zip`. On the Mac, extract the archive and run `sh prepare-shortcuts.command`. The eight signed shortcuts will appear in the `signed/en/` and `signed/es/` folders. You can also sign them directly from a copy of the project by running `sh scripts/prepare-shortcuts.command`.

Signing uses the Shortcuts command-line tool included with macOS and requires no third-party tools. The signed shortcuts can be imported on an iPhone or iPad. If you sign the drafts from the ZIP package, copy the signed files back into `shortcuts/signed/en/` and `shortcuts/signed/es/` in the project.

### Including the signed shortcuts in a build

After placing the signed shortcuts in `shortcuts/signed/`, run:

```sh
python3 tools/bundle_shortcuts.py
```

This copies them into the resources that Go embeds in the executable. Then rebuild the app; copying the signed shortcuts alone does not update an existing binary.

## Building for personal use

### Dependencies

- Go 1.26.4 or later, with CGO enabled.
- Windows: MinGW-w64 GCC available in `PATH`.
- macOS: Xcode Command Line Tools.
- Linux: GCC or Clang, `pkg-config`, and the X11, OpenGL and Wayland development libraries. On Ubuntu/Debian: `libgl1-mesa-dev`, `xorg-dev`, `libwayland-dev`, `libxkbcommon-dev` and `wayland-protocols`.
- Python 3.11 or later to prepare shortcuts and release packages. To create a DMG on a Mac: `python3 -m pip install -r tools/requirements-dmg.txt`.

If you update dependencies, regenerate the embedded notices with `python3 tools/bundle_licenses.py` before building.

### Windows

In Command Prompt (CMD):

```cmd
if not exist bin mkdir bin
set CGO_ENABLED=1
go build -trimpath -ldflags "-s -w -H windowsgui" -o bin/iClipboard.exe ./cmd/iclipboard
```

In Git Bash:

```sh
mkdir -p bin
CGO_ENABLED=1 go build -trimpath -ldflags "-s -w -H windowsgui" -o bin/iClipboard.exe ./cmd/iclipboard
```

### macOS and Linux

```sh
mkdir -p bin
CGO_ENABLED=1 go build -trimpath -ldflags "-s -w" -o bin/iClipboard ./cmd/iclipboard
```

After building, `python3 tools/package_release.py` prepares the download in `dist/release/`: a direct `.exe` on Windows, a `.dmg` on Mac and a `.tar.gz` on Linux. The DMG is created on a Mac with a locally signed app, an instruction background and an Applications shortcut; no Apple account is needed. Standard and Retina backgrounds are in `build/macos/`; regenerate them with `python3 tools/render_dmg_background.py` if Pillow is installed.

## License

iClipboard is distributed under the [MIT license](LICENSE). Dependencies retain their original licenses.
