#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic)."""
import os, math
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#f59e0b"; ACCENT2 = "#b45309"; BG = (22, 13, 4)
def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, size) if os.path.exists(p) else ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2], 16) for i in (1, 3, 5))
def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), BG); d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=tuple(min(255, int(BG[i] + (26 if i == 1 else 14) * y / H)) for i in range(3)))
    d.ellipse([-180, -220, 420, 320], fill=hx(ACCENT) + (52,))
    d.ellipse([820, 420, 1360, 900], fill=hx(ACCENT2) + (42,))
    d.rounded_rectangle([48, 36, 620, 92], 28, fill=(255,255,255,18), outline=(255,255,255,45))
    d.text((72, 50), "ARA 1284 - Meeting Simulator", font=font(26, True), fill=(245,250,240))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=hx(ACCENT) if i == 0 else (255,255,255,20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(20,26,8) if i == 0 else (235,240,225))
    d.text((52, 118), "Drag the sliders - see the annual cost", font=font(30, True), fill=(248,250,240))
    d.rounded_rectangle([48, 180, 700, 690], 32, fill=(255,255,255,16), outline=(255,255,255,50), width=2)
    rows = [("PARTICIPANTS", "28", 0.74), ("DURATION", "60 min", 0.36),
            ("COST / PERSON-HOUR", "55", 0.26), ("PER MONTH", "4.33", 0.20),
            ("ASYNC-REPLACEABLE", "80%", 0.80)]
    for i, (lab, val, frac) in enumerate(rows):
        y = 228 + i * 92
        d.text((92, y), lab, font=font(20, True), fill=(253, 230, 170))
        d.text((560, y - 6), val, font=font(30, True), fill=(255,255,255))
        d.rounded_rectangle([92, y + 38, 656, y + 54], 8, fill=(255,255,255,40))
        wdt = int(564 * min(1.0, frac * (0.82 + 0.18 * t)))
        d.rounded_rectangle([92, y + 38, 92 + wdt, y + 54], 8, fill=hx(ACCENT))
        kx = 92 + wdt
        d.ellipse([kx - 17, y + 29, kx + 17, y + 63], fill=(255,248,230), outline=hx(ACCENT), width=5)

    cards = [('ANNUAL COST (DEMO)', '211,233 /yr'), ('PERSON-HOURS / YR', '3,342 h'), ('POTENTIAL SAVING', '102,470 /yr')]
    for i, (lab, val) in enumerate(cards):
        y = 180 + i * 132
        d.rounded_rectangle([732, y, 1152, y + 112], 28, fill=(255,255,255,18), outline=(255,255,255,45))
        d.text((762, y + 18), lab, font=font(19, True), fill=hx(ACCENT))
        d.text((762, y + 48), val, font=font(38, True), fill=(255,255,255))
    return img
def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.35).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")
if __name__ == "__main__": main()
