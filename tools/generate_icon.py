"""Generate iClipboard's original monitor-and-phone vector icon.

Run python tools/generate_icon.py, then go run -tags ci ./tools/render-icon.
All shapes are original; no third-party logos or illustrations are used.
Rounded shapes use absolute paths for consistent Fyne SVG rendering.
"""
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SVG = '''<svg xmlns="http://www.w3.org/2000/svg" width="256" height="256" viewBox="0 0 256 256">
  <defs>
    <linearGradient id="tile" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0" stop-color="#1c2a3d"/>
      <stop offset="1" stop-color="#0a1422"/>
    </linearGradient>
    <linearGradient id="mint" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0" stop-color="#b0f4dc"/>
      <stop offset="1" stop-color="#68d8c6"/>
    </linearGradient>
  </defs>
  <path d="M62 8 H194 Q248 8 248 62 V194 Q248 248 194 248 H62 Q8 248 8 194 V62 Q8 8 62 8 Z" fill="url(#tile)"/>
  <path d="M62 9.5 H194 Q246.5 9.5 246.5 62 V194 Q246.5 246.5 194 246.5 H62 Q9.5 246.5 9.5 194 V62 Q9.5 9.5 62 9.5 Z" fill="none" stroke="#33485c" stroke-width="3"/>
  <path d="M103 173 H117 V193 H139 Q145 193 145 199 Q145 205 139 205 H81 Q75 205 75 199 Q75 193 81 193 H103 Z" fill="#71cdbb"/>
  <path d="M50 50 H184 Q204 50 204 70 V160 Q204 180 184 180 H50 Q30 180 30 160 V70 Q30 50 50 50 Z" fill="url(#mint)"/>
  <path d="M52 61 H182 Q193 61 193 72 V155 Q193 166 182 166 H52 Q41 166 41 155 V72 Q41 61 52 61 Z" fill="#112435"/>
  <path d="M75 100 H135 M122 87 L135 100 L122 113" fill="none" stroke="#a7f2d5" stroke-width="10" stroke-linecap="round" stroke-linejoin="round"/>
  <path d="M136 138 H76 M89 125 L76 138 L89 151" fill="none" stroke="#64cef1" stroke-width="10" stroke-linecap="round" stroke-linejoin="round"/>
  <path d="M176 83 H211 Q234 83 234 106 V201 Q234 224 211 224 H176 Q153 224 153 201 V106 Q153 83 176 83 Z" fill="#0c1726"/>
  <path d="M179 89 H210 Q228 89 228 107 V200 Q228 218 210 218 H179 Q161 218 161 200 V107 Q161 89 179 89 Z" fill="#89e6d8"/>
  <path d="M180 100 H209 Q219 100 219 110 V188 Q219 198 209 198 H180 Q170 198 170 188 V110 Q170 100 180 100 Z" fill="#123448"/>
  <path d="M185.5 122 H203.5 Q207 122 207 125.5 V125.5 Q207 129 203.5 129 H185.5 Q182 129 182 125.5 V125.5 Q182 122 185.5 122 Z" fill="#9cebd7"/>
  <path d="M185.5 138 H196.5 Q200 138 200 141.5 V141.5 Q200 145 196.5 145 H185.5 Q182 145 182 141.5 V141.5 Q182 138 185.5 138 Z" fill="#64cef1"/>
  <path d="M186 205 H203 Q205 205 205 207 V207 Q205 209 203 209 H186 Q184 209 184 207 V207 Q184 205 186 205 Z" fill="#174655"/>
</svg>
'''

if __name__ == "__main__":
    path = ROOT / "internal" / "ui" / "assets" / "icon.svg"
    path.write_bytes(SVG.encode("utf-8"))
    print("Generated the original monitor-and-phone icon.")
