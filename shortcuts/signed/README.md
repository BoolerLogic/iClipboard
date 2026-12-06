# Signed Apple Shortcuts

Apple-signed release files are generated in this folder, arranged in en/ and es/.
Run sh scripts/prepare-shortcuts.command on macOS to create all eight variants.
Signing logs are kept in Logs/. Test every variant on an Apple device before bundling
the files into a release with python3 tools/bundle_shortcuts.py.
