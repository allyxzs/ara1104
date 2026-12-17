#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Mirrors the real UI: dark premium dashboard, lavender-to-cyan weekly
staircase (10 steps, bedtime 01:15 -> 23:00, wake 08:45 -> 06:30).
"""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
LAV = (167, 139, 250)
CYAN = (34, 211, 238)


def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    if os.path.exists(p):
        return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def lerp(a, b, t):
    return tuple(int(a[i] + (b[i] - a[i]) * t) for i in range(3))


def fmt(minutes):
    minutes %= 1440
    return f"{minutes // 60:02d}:{minutes % 60:02d}"


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (13, 10, 31))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(int(13 + 8 * y / H), int(10 + 6 * y / H), int(31 + 14 * y / H)))
    d.ellipse([-200, -240, 420, 300], fill=LAV + (60,))
    d.ellipse([840, 430, 1380, 920], fill=CYAN + (45,))
    # stars
    for i in range(40):
        x = (i * 173) % W
        y = (i * 97) % 300
        d.ellipse([x, y, x + 3, y + 3], fill=(216, 204, 255, 140))
    # top pills
    d.rounded_rectangle([48, 36, 620, 92], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 45))
    d.text((72, 50), "ARA 1104 · Healthy Sleep Plan", font=font(26, True), fill=(239, 234, 255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=LAV if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(23, 15, 51) if i == 0 else (216, 204, 255))
    d.text((52, 118), "Your weekly staircase · 15 min / week", font=font(30, True), fill=(239, 234, 255))
    # staircase panel
    d.rounded_rectangle([48, 180, 1152, 690], 32, fill=(255, 255, 255, 14), outline=(255, 255, 255, 50), width=2)
    steps = 10
    reveal = 1 + int(t * steps)  # gif climbs the stairs
    x0, base, sw, gap = 84, 650, 96, 10
    for i in range(steps):
        week = i + 1
        bed = 90 - 15 * week
        wake = 540 - 15 * week
        h = 120 + i * 42
        x = x0 + i * (sw + gap)
        col = lerp(LAV, CYAN, i / (steps - 1))
        alpha = 235 if week <= reveal else 70
        d.rounded_rectangle([x, base - h, x + sw, base], 14, fill=col + (alpha,),
                            outline=(255, 255, 255, 160) if week == steps else None,
                            width=3 if week == steps else 1)
        ink = (23, 15, 51, 255) if week <= reveal else (23, 15, 51, 110)
        d.text((x + 10, base - h + 12), f"W{week}", font=font(17, True), fill=ink)
        d.text((x + 10, base - h + 38), fmt(bed), font=font(20, True), fill=ink)
        d.text((x + 10, base - h + 64), fmt(wake), font=font(20, True), fill=ink)
    # moon over the last step
    mx, my = 1040, 235
    d.ellipse([mx, my, mx + 64, my + 64], fill=CYAN + (235,))
    d.ellipse([mx + 22, my - 8, mx + 78, my + 52], fill=(24, 18, 48, 255))
    d.text((84, 205), "bed 01:30 → 23:00", font=font(24, True), fill=LAV)
    d.text((84, 240), "wake 09:00 → 06:30 · 10 weeks", font=font(24, True), fill=CYAN)
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(1.0).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=160, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
