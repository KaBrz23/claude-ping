"""Ping, the claude-ping mascot: a pixel-art rubber duck with a dark outline.

Regenerates every image asset of the repo (run from anywhere):
    python design/ping.py
Needs only Pillow. Original artwork, no third-party marks.
"""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))
ICONS = os.path.join(ROOT, "plugins", "claude-ping", "icons")
ICO = os.path.join(ROOT, "internal", "tray", "ico")
IMG = os.path.join(ROOT, "docs", "img")
for d in (ICONS, ICO, IMG):
    os.makedirs(d, exist_ok=True)

PAL = {"Y": (255, 214, 64), "y": (232, 170, 28), "h": (255, 240, 160), "O": (250, 132, 40),
       "o": (204, 90, 20), "E": (28, 22, 20), "H": (255, 255, 255), "C": (255, 140, 120),
       "X": (28, 22, 20), "k": (70, 40, 16), "Q": (255, 255, 255), "K": (70, 40, 16),
       "Z": (255, 255, 255), "D": (170, 225, 255), "S": (255, 250, 200),
       "G": (46, 158, 107), "R": (214, 48, 48), "T": (236, 74, 112), "A": (240, 170, 30)}
DUCK = set("YyhOoEHCX")
OUTLINED = DUCK | set("SZDGRTA")      # cells that get the dark outline
OX = 4                                # original 20-col art is padded by 4 on each side
GW, GH = 28, 20

TYPES = {  # type: (pose, accent colour of the water line)
    "stop": ("happy", (46, 158, 107)), "permission": ("ask", (232, 120, 40)),
    "idle": ("sleep", (80, 110, 200)), "error": ("error", (214, 48, 48)),
    "subagent": ("baby", (140, 100, 240)), "task": ("task", (30, 170, 160)),
    "denied": ("denied", (120, 124, 140)), "elicitation": ("elicit", (40, 170, 220)),
    "compact": ("compact", (240, 170, 30)), "app": ("base", (70, 130, 210)),
    "reminder": ("reminder", (236, 74, 112)),
}
DESC = {"app": "default", "stop": "task finished", "permission": "needs approval", "idle": "waiting for you",
        "error": "something failed", "subagent": "subagent done", "task": "task completed",
        "denied": "permission denied", "elicitation": "Claude asks a question",
        "compact": "context compacted", "reminder": "your reminder"}

BODY = [
    "....................", "....................", "....................",
    "..........YYYY......", ".........YhhYYY.....", ".........YhYYHEY....",
    ".........YYYYEEYOO..", ".........YYYCYYOOo..", "..Y......YYYYYY.....",
    "..YY....YYYYYY......", "..YYYYYYYYYYYYYY....", "..YYYyyyyYYYYYYYY...",
    "...YYyyyyyYYYYYYY...", "...YYYyyyYYYYYYYy...", "....yYYYYYYYYYYyy...",
    "......yyyyyyyyy.....", "....................", "..wwwwwwwwwwwwwwww..",
    "....................", "....................",
]
BABY = ["." * 20] * 6 + [
    "....................", "....................", "..........YYY.......",
    ".........YhYHE......", ".........YYYEEOO....", "..Y.....YYYCYYOo....",
    "..YYYYYYYYYYY.......", "...YYyyyYYYYYY......", "....yYYYYYYYyy......",
    "......yyyyyyy.......", "....................", "..wwwwwwwwwwwwwwww..",
    "....................", "....................",
]
ZBIG = ["ZZZZ", "...Z", "..Z.", ".Z..", "ZZZZ"]
ZSM = ["ZZZ", "..Z", ".Z.", "ZZZ"]
QMARK = [".KKK.", "K...K", "....K", "...K.", "..K..", ".....", "..K.."]


def padded(rows):
    return ["." * OX + r + "." * OX for r in rows]


def put(r, y, x, s):
    row = list(r[y])
    for i, c in enumerate(s):
        if c != " " and 0 <= x + i < GW:
            row[x + i] = c
    r[y] = "".join(row)


def po(r, y, x, s):   # put using the original 20-col coordinates
    put(r, y, x + OX, s)


def shift(r, dx):
    return [row[-dx:] + "." * -dx if dx < 0 else "." * dx + row[:GW - dx] for row in r]


def bubble(r, x, y, inner):
    """Speech bubble with rounded corners and a tail pointing down-left at the duck."""
    w = len(inner[0]) + 2
    put(r, y, x, "." + "K" * (w - 2) + ".")
    for i, s in enumerate(inner):
        put(r, y + 1 + i, x, "K" + s + "K")
    n = y + 1 + len(inner)
    put(r, n, x, ".KQQ" + "K" * (w - 6) + ".")
    put(r, n + 1, x, ".KQK")
    put(r, n + 2, x, "KKK")


def pose(kind, water=True):
    r = padded(BODY)
    if kind == "happy":
        po(r, 5, 13, "YEY"); po(r, 6, 13, "EYE")
        for y, x, s in [(11, 5, "YYYY"), (12, 5, "YYYYY"), (13, 6, "YYY")]: po(r, y, x, s)
        for y, x, s in [(6, 3, "yy"), (7, 3, "yyy"), (8, 4, "yyyy"), (9, 5, "yyy"), (10, 6, "yy")]: po(r, y, x, s)
        for y, x, s in [(1, 6, "S"), (2, 5, "SSS"), (3, 6, "S"), (0, 16, "S"), (1, 15, "SSS"), (2, 16, "S")]: po(r, y, x, s)
    elif kind == "ask":
        r = shift(r, -5)
        put(r, 5, 12, "HE"); put(r, 4, 13, "E"); put(r, 5, 13, "E"); put(r, 4, 12, "Y")   # looking up
        inner = ["Q" * 7] + ["Q" + "".join("K" if c == "K" else "Q" for c in g) + "Q" for g in QMARK] + ["Q" * 7]
        bubble(r, 19, 0, inner)
    elif kind == "elicit":
        r = shift(r, -5)
        put(r, 5, 12, "HE"); put(r, 4, 13, "E"); put(r, 5, 13, "E"); put(r, 4, 12, "Y")
        bubble(r, 19, 0, ["QQQQQQQ", "QKQKQKQ", "QQQQQQQ"])
    elif kind == "sleep":
        po(r, 5, 13, "YY"); po(r, 6, 13, "EE")
        for i, s in enumerate(ZBIG): po(r, i, 15, s)
        for i, s in enumerate(ZSM): po(r, i + 1, 10, s)
    elif kind == "error":
        po(r, 4, 13, "XYX"); po(r, 5, 13, "YXY"); po(r, 6, 13, "XYX")
        for y, x, s in [(1, 9, "Y.Y.Y"), (2, 10, "YYY"), (2, 17, "D"), (3, 17, "D"), (4, 18, "D")]: po(r, y, x, s)
    elif kind == "baby":
        r = padded(BABY)
    elif kind == "task":
        for y, s in enumerate(["GGGGGG", "GGGGZG", "GGGZGG", "ZGZGGG", "GZGGGG", "GGGGGG"]): put(r, y, 20, s)
    elif kind == "denied":
        po(r, 5, 13, "EE")
        for y, s in enumerate(["RRRRRR", "RZRRZR", "RRZZRR", "RRZZRR", "RZRRZR", "RRRRRR"]): put(r, y, 20, s)
    elif kind == "compact":
        for y, (l, rr) in enumerate(zip(["A..", "AA.", "AAA", "AA.", "A.."], ["..A", ".AA", "AAA", ".AA", "..A"])):
            put(r, 9 + y, 1, l); put(r, 9 + y, 24, rr)
    elif kind == "reminder":
        r = shift(r, -3)
        for y, s in enumerate(["TT...TT", ".TTTTT.", "TZZEZZT", "TZZEEZT", "TZZZZZT", ".TTTTT."]): put(r, y, 19, s)
    if not water:
        r = [row.replace("w", ".") for row in r]
    g = [list(row) for row in r]
    for y in range(GH):
        for x in range(GW):
            if g[y][x] == "." and any(0 <= y + dy < GH and 0 <= x + dx < GW and r[y + dy][x + dx] in OUTLINED
                                      for dy, dx in ((1, 0), (-1, 0), (0, 1), (0, -1))):
                g[y][x] = "k"
    return ["".join(row) for row in g]


def sprite(rows, accent=(70, 130, 210)):
    im = Image.new("RGBA", (len(rows[0]), len(rows)), (0, 0, 0, 0))
    pal = dict(PAL, w=accent)
    for y, row in enumerate(rows):
        for x, c in enumerate(row):
            if c in pal:
                im.putpixel((x, y), pal[c] + (255,))
    return im


def scaled(im, k):
    return im.resize((im.width * k, im.height * k), Image.NEAREST)


def icon(kind, accent, size=256):
    """Transparent square canvas with the pose upscaled by an integer factor and centred."""
    im = sprite(pose(kind), accent)
    k = min(size // im.width, size // im.height)
    out = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    big = scaled(im, k)
    out.paste(big, ((size - big.width) // 2, (size - big.height) // 2))
    return out


def font(sz, bold=True):
    for n in (["seguisb.ttf", "arialbd.ttf", "DejaVuSans-Bold.ttf"] if bold else ["segoeui.ttf", "arial.ttf", "DejaVuSans.ttf"]):
        try:
            return ImageFont.truetype(n, sz)
        except OSError:
            pass
    return ImageFont.load_default(sz)


def ctext(d, cx, y, s, f, fill):
    d.text((cx - d.textlength(s, font=f) / 2, y), s, font=f, fill=fill)


# ---------- 1. per-type toast icons ----------
for t, (k, acc) in TYPES.items():
    icon(k, acc).save(os.path.join(ICONS, t + ".png"))

# ---------- 2. tray icons ----------
TG = 22


def tray(dy=0, dot=False):
    base = sprite(pose("base", water=False))
    base = base.crop(base.getbbox())                     # 18x15 duck with outline
    g = Image.new("RGBA", (TG, TG), (0, 0, 0, 0))
    g.paste(base, (2, 6 + dy), base)
    if dot:
        for y, row in enumerate([".kkk.", "kRRRk", "kRRRk", "kRRRk", ".kkk."]):
            for x, c in enumerate(row):
                if c != ".":
                    g.putpixel((17 + x, y), PAL[c] + (255,))
        g.putpixel((18, 1), (255, 255, 255, 255))
    k = 256 // TG
    out = Image.new("RGBA", (256, 256), (0, 0, 0, 0))
    big = scaled(g, k)
    out.paste(big, ((256 - big.width) // 2, (256 - big.height) // 2))
    return out


SIZES = [(16, 16), (20, 20), (24, 24), (32, 32), (48, 48), (256, 256)]
tray().save(os.path.join(ICO, "idle.ico"), format="ICO", sizes=SIZES)
tray().save(os.path.join(ICO, "duck.ico"), format="ICO", sizes=SIZES)
for i, dy in enumerate([0, -2, -3, -1]):
    tray(dy, True).save(os.path.join(ICO, f"attn{i}.ico"), format="ICO", sizes=SIZES)

# ---------- 3. README assets ----------
BG = (20, 22, 30)
PANEL = (32, 35, 47)

# hero
hero = Image.new("RGB", (1200, 400), BG)
d = ImageDraw.Draw(hero)
ctext(d, 600, 36, "claude-ping", font(68), (245, 245, 250))
ctext(d, 600, 124, "Customizable notifications for Claude Code. Set them up in plain words.", font(24, False), (160, 166, 185))
row = ["stop", "permission", "idle", "error", "subagent", "task"]
step, k = 192, 6
x0 = 600 - (len(row) * step) // 2 + (step - GW * k) // 2
for i, t in enumerate(row):
    s = scaled(sprite(pose(TYPES[t][0]), TYPES[t][1]), k)
    hero.paste(s, (x0 + i * step, 215), s)
hero.save(os.path.join(IMG, "hero.png"))

# poses grid
cols, cw, chh, gap = 4, 256, 256 + 70, 20
names = ["app", "stop", "permission", "idle", "error", "subagent", "task", "denied", "elicitation", "compact", "reminder"]
rows_n = (len(names) + cols - 1) // cols
sheet = Image.new("RGB", (gap + cols * (cw + gap), gap + rows_n * (chh + gap)), BG)
d = ImageDraw.Draw(sheet)
for i, t in enumerate(names):
    x, y = gap + (i % cols) * (cw + gap), gap + (i // cols) * (chh + gap)
    d.rounded_rectangle([x, y, x + cw, y + chh], 14, fill=PANEL)
    ic = icon(*TYPES[t][:1], TYPES[t][1])
    sheet.paste(ic, (x, y), ic)
    ctext(d, x + cw / 2, y + 256 + 4, t, font(24), (240, 240, 245))
    ctext(d, x + cw / 2, y + 256 + 36, DESC[t], font(17, False), (150, 156, 175))
sheet.save(os.path.join(IMG, "poses.png"))

# animated gif: the duck hops and a toast card slides in
W, H = 480, 200
CARD_W, CARD_H, CARD_X, CARD_Y = 252, 92, 214, 54
kd = 5
base_s = scaled(sprite(pose("base"), TYPES["app"][1]), kd)
happy_s = scaled(sprite(pose("happy"), TYPES["stop"][1]), kd)
small = scaled(sprite(pose("happy"), TYPES["stop"][1]).crop((0, 0, 24, 18)), 2)
f_t, f_s = font(19), font(14, False)


def ease(t):
    return 1 - (1 - t) ** 3


def frame(i):
    im = Image.new("RGB", (W, H), BG)
    d = ImageDraw.Draw(im)
    hop = {6: 0, 7: 1, 8: 2, 9: 3, 10: 3, 11: 2, 12: 1, 13: 0}.get(i, 0)
    arrived = 8 <= i <= 32
    spr = happy_s if arrived else base_s
    y = 62 - hop * kd
    sh = hop * 7
    d.ellipse([62 - 48 + sh, 156, 62 + 48 - sh, 164], fill=(12, 13, 18))
    im.paste(spr, (-8, y), spr)
    if 8 <= i <= 36:
        p = ease(min(1, (i - 8) / 7)) if i <= 32 else 1 - ease(min(1, (i - 32) / 4))
        cx = int(W - (W - CARD_X) * p)
        d.rounded_rectangle([cx, CARD_Y, cx + CARD_W, CARD_Y + CARD_H], 12, fill=(44, 48, 64), outline=(70, 76, 98))
        im.paste(small, (cx + 14, CARD_Y + 26), small)
        d.text((cx + 80, CARD_Y + 18), "Task finished", font=f_t, fill=(245, 245, 250))
        d.text((cx + 80, CARD_Y + 46), "Claude is ready for you", font=f_s, fill=(160, 166, 185))
        d.text((cx + 80, CARD_Y + 64), "claude-ping", font=f_s, fill=(110, 116, 140))
    return im


frames = [frame(i) for i in range(40)]
q = [f.quantize(colors=48, method=Image.MEDIANCUT, dither=Image.NONE) for f in frames]
dur = [90] * 6 + [60] * 8 + [110] * 19 + [60] * 5 + [90] * 2
q[0].save(os.path.join(IMG, "ping-anim.gif"), save_all=True, append_images=q[1:], duration=dur, loop=0, optimize=True)
print("ok", os.path.getsize(os.path.join(IMG, "ping-anim.gif")) // 1024, "KB gif")
