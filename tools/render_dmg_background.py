"""Regenerate the original DMG background (optional development dependency: Pillow)."""
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont, ImageFilter

ROOT = Path(__file__).resolve().parents[1]
SIZE = (760, 460)
SCALE = 2


def font(size, bold=False):
    candidates = (["C:/Windows/Fonts/segoeuib.ttf", "/System/Library/Fonts/Supplemental/Arial Bold.ttf", "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"] if bold else
                  ["C:/Windows/Fonts/segoeui.ttf", "/System/Library/Fonts/Supplemental/Arial.ttf", "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"])
    for path in candidates:
        if Path(path).exists():
            return ImageFont.truetype(path, size * SCALE)
    raise RuntimeError("Install a system sans-serif font before regenerating backgrounds")


def main():
    width, height = SIZE
    image = Image.new("RGB", (width*SCALE, height*SCALE))
    draw = ImageDraw.Draw(image)
    for y in range(height*SCALE):
        blend = y/(height*SCALE-1)
        color = tuple(round(a+(b-a)*blend) for a,b in zip((19,34,52),(10,18,30)))
        draw.line((0,y,width*SCALE,y),fill=color)
    glow = Image.new("RGBA", image.size)
    gd = ImageDraw.Draw(glow)
    gd.ellipse((300*SCALE,-160*SCALE,960*SCALE,360*SCALE),fill=(43,127,131,38))
    glow = glow.filter(ImageFilter.GaussianBlur(80*SCALE))
    image = Image.alpha_composite(image.convert("RGBA"),glow).convert("RGB")
    draw = ImageDraw.Draw(image)
    def box(coords, **kwargs):
        draw.rounded_rectangle(tuple(round(n*SCALE) for n in coords),**kwargs)
    box((50,29,79,33),radius=2*SCALE,fill="#8ee4cf")
    draw.text((48*SCALE,43*SCALE),"iClipboard",font=font(31,True),fill="#f0f7fb")
    draw.text((50*SCALE,91*SCALE),"iPhone  /  iPad  /  Mac",font=font(13),fill="#9fb3c5")
    for center in (190,570):
        box((center-82,145,center+82,320),radius=23*SCALE,fill="#152b3c",outline="#2e485b",width=SCALE)
    # Finder places the actual application and Applications folder over these cards.
    arrow_y=225*SCALE
    draw.line((326*SCALE,arrow_y,434*SCALE,arrow_y),fill="#8ee4cf",width=5*SCALE)
    draw.line((420*SCALE,211*SCALE,434*SCALE,arrow_y,420*SCALE,239*SCALE),fill="#8ee4cf",width=5*SCALE,joint="curve")
    draw.line((50*SCALE,345*SCALE,710*SCALE,345*SCALE),fill="#294050",width=SCALE)
    for text,y,size,color,bold in (("Drag to Applications",370,20,"#eff8fb",True),
                                    ("Arrastra iClipboard a Aplicaciones",405,14,"#a8bdcc",False)):
        selected=font(size,bold)
        bounds=draw.textbbox((0,0),text,font=selected)
        x=(image.width-(bounds[2]-bounds[0]))/2
        draw.text((x,y*SCALE),text,font=selected,fill=color)
    output=ROOT/"build/macos"
    output.mkdir(parents=True,exist_ok=True)
    image.save(output/"background@2x.png",optimize=True,dpi=(144,144))
    image.resize(SIZE,Image.Resampling.LANCZOS).save(output/"background.png",optimize=True,dpi=(72,72))
    print("Generated standard and Retina DMG backgrounds.")


if __name__ == "__main__":
    main()