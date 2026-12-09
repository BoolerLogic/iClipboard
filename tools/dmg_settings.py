"""Finder layout for dmgbuild. Uses native app/folder icons above our background."""
from pathlib import Path

application = Path(defines["app"])
format = "UDZO"
filesystem = "HFS+"
compression_level = 9
files = [str(application)]
symlinks = {"Applications": "/Applications"}
icon = str(application / "Contents/Resources/icon.icns")
background = defines["background"]
window_rect = ((160, 160), (760, 460))
icon_locations = {"iClipboard.app": (190, 225), "Applications": (570, 225)}
icon_size = 112
text_size = 13
label_pos = "bottom"
default_view = "icon-view"
arrange_by = None
show_icon_preview = False
show_item_info = False
show_status_bar = False
show_tab_view = False
show_toolbar = False
show_pathbar = False
show_sidebar = False
# SetFile extension flags add FinderInfo to the signed bundle and invalidate
# strict codesign verification. Finder already treats .app as an application.
hide_extensions = []
include_icon_view_settings = True
include_list_view_settings = False
