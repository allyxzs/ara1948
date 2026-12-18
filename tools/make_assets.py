#!/usr/bin/env python3
"""Generate assets/print.png and assets/demo.gif (PIL, deterministic)."""
import math, os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACC = (34, 211, 238)
ACC2 = (250, 204, 21)
BG, PANEL, LINE, TXT, MUT = (11,15,23), (22,32,47), (38,52,76), (232,237,245), (159,176,199)
TITLE = 'Corn and Maize Traditions'
SUB = 'From pamonha to polenta: corn dishes tied in a husk bundle.'
STATS = [('Servings', 12), ('Corn (kg)', 2.16), ('Ears', 16), ('Husks', 24)]
N = 1948

def font(size, bold=False):
    name = "DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"
    for base in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
        p = base + name
        if os.path.exists(p):
            return ImageFont.truetype(p, size)
    return ImageFont.load_default()

def motif(d, cx, cy, s, phase=0.0):
    sway = 4*math.sin(phase)
    d.polygon([(cx-46*s, cy+92*s), (cx-118*s, cy-64*s), (cx-40*s, cy+30*s)], fill=tuple(int(c*0.6) for c in ACC))
    d.polygon([(cx+46*s, cy+92*s), (cx+118*s, cy-64*s), (cx+40*s, cy+30*s)], fill=tuple(int(c*0.6) for c in ACC))
    d.rounded_rectangle([cx+(-36+sway)*s, cy-104*s, cx+(36+sway)*s, cy+58*s], radius=32*s, fill=(23,26,8), outline=ACC2, width=4)
    for r in range(5):
        for c in range(3):
            x, y = cx+(-20+c*20+sway)*s, cy+(-76+r*27)*s
            d.ellipse([x-8*s, y-9*s, x+8*s, y+9*s], fill=ACC2)
    d.line([cx-58*s, cy+66*s, cx+58*s, cy+66*s], fill=ACC, width=max(3, int(10*s)))
    d.line([cx-30*s, cy+74*s, cx-46*s, cy+104*s], fill=ACC, width=max(2, int(7*s)))
    d.line([cx+30*s, cy+74*s, cx+46*s, cy+104*s], fill=ACC, width=max(2, int(7*s)))

def frame(wpx, hpx, phase=0.0, full=True):
    img = Image.new("RGB", (wpx, hpx), BG)
    d = ImageDraw.Draw(img)
    for i in range(160):
        d.line([(wpx-i*3, 0), (wpx, i*2)], fill=tuple(int(BG[c]+(ACC[c]-BG[c])*0.10*(1-i/160)) for c in range(3)))
    d.text((48, 40), f"ara{N}", font=font(30, True), fill=ACC)
    d.text((48, 82), TITLE, font=font(42 if full else 32, True), fill=TXT)
    d.text((48, 140 if full else 128), SUB[:76], font=font(20), fill=MUT)
    for i, lab in enumerate(("EN", "PT", "ES")):
        x = wpx-250+i*66
        d.rounded_rectangle([x, 44, x+56, 84], radius=20, fill=ACC if i == 0 else PANEL, outline=LINE)
        d.text((x+14, 54), lab, font=font(19, True), fill=BG if i == 0 else MUT)
    motif(d, wpx//2, int(hpx*0.54), 1.4 if full else 1.0, phase)
    if full:
        cw = (wpx-96-3*16)//4
        for i, (lab, val) in enumerate(STATS[:4]):
            x = 48+i*(cw+16); y = hpx-168
            d.rounded_rectangle([x, y, x+cw, y+118], radius=18, fill=PANEL, outline=LINE, width=2)
            d.text((x+20, y+18), str(val), font=font(38, True), fill=ACC)
            d.text((x+20, y+72), lab.upper()[:26], font=font(16, True), fill=MUT)
    return img

def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(1280, 800).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(800, 500, phase=i*0.45, full=False) for i in range(14)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=110, loop=0)
    print("assets ok")

if __name__ == "__main__":
    main()
