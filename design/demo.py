"""Gera docs/img/demo.gif: o Ping em ação.

O aviso (design/toast-permission.png) é uma captura real do Windows: `/ping test permission`
rodado num projeto de exemplo "my-app" (branch main), recortado só no aviso. O resto é desenhado.
Uso (Windows, fontes Segoe UI/Consolas):
    pip install pillow
    python design/demo.py design . docs/img/demo.gif
(o primeiro argumento é a pasta com toast.png; copie toast-permission.png para lá como toast.png)
"""
import sys
from PIL import Image, ImageDraw, ImageFont, ImageFilter

HERE = sys.argv[1]            # pasta com toast.png
REPO = sys.argv[2]            # raiz do claude-ping
OUT = sys.argv[3]

W, H = 800, 480
CAP_H = 56
TASK_Y = H - 36
F = "C:/Windows/Fonts/"
def font(name, size): return ImageFont.truetype(F + name, size)
f_cap = font("seguisb.ttf", 21)
f_cap2 = font("segoeui.ttf", 15)
f_ui = font("segoeui.ttf", 13)
f_uib = font("seguisb.ttf", 13)
f_mono = font("consola.ttf", 14)
f_monob = font("consolab.ttf", 14)
f_big = font("seguisb.ttf", 46)
f_mid = font("seguisb.ttf", 24)
f_small = font("segoeui.ttf", 16)

BG = (18, 20, 26)
ACCENT = (255, 200, 60)
TEXT = (232, 234, 240)
DIM = (150, 155, 170)

toast = Image.open(HERE + "/toast.png").convert("RGBA")
def ico(name, size):
    im = Image.open(REPO + "/internal/tray/ico/" + name + ".ico")
    return im.convert("RGBA").resize((size, size), Image.NEAREST)
duck_idle = ico("idle", 22)
duck_attn = [ico("attn0", 22), ico("attn1", 22)]
app_png = Image.open(REPO + "/plugins/claude-ping/icons/app.png").convert("RGBA")
duck_big = app_png.resize((150, 150), Image.NEAREST)
duck_small = app_png.resize((28, 28), Image.NEAREST)

TOAST_X = W - toast.width - 14
TOAST_Y = TASK_Y - toast.height - 12

def shadow(base, box, r=10, off=6, blur=10, alpha=140):
    x0, y0, x1, y1 = box
    sh = Image.new("RGBA", base.size, (0, 0, 0, 0))
    ImageDraw.Draw(sh).rounded_rectangle((x0 + off // 2, y0 + off, x1 + off // 2, y1 + off), r, fill=(0, 0, 0, alpha))
    base.alpha_composite(sh.filter(ImageFilter.GaussianBlur(blur)))

def window(base, box, title, body=(24, 26, 32), bar=(34, 36, 44)):
    shadow(base, box)
    d = ImageDraw.Draw(base)
    x0, y0, x1, y1 = box
    d.rounded_rectangle(box, 10, fill=body, outline=(55, 58, 70))
    d.rounded_rectangle((x0, y0, x1, y0 + 30), 10, fill=bar)
    d.rectangle((x0, y0 + 20, x1, y0 + 30), fill=bar)
    for i, c in enumerate([(237, 106, 94), (245, 191, 79), (98, 197, 84)]):
        d.ellipse((x0 + 12 + i * 18, y0 + 10, x0 + 22 + i * 18, y0 + 20), fill=c)
    d.text(((x0 + x1) // 2, y0 + 15), title, font=f_ui, fill=DIM, anchor="mm")
    return d

ED = (24, 74, 556, 418)
def editor(base, lines, cursor=None):
    d = window(base, ED, "my-app \u2014 Visual Studio Code")
    x, y = ED[0] + 18, ED[1] + 46
    for ln in lines:
        kind, txt = ln
        if kind == "box":
            d.rounded_rectangle((x - 6, y - 4, ED[2] - 18, y + 52), 6, outline=ACCENT, width=2)
            d.text((x + 4, y + 2), txt[0], font=f_monob, fill=ACCENT)
            d.text((x + 4, y + 26), txt[1], font=f_mono, fill=TEXT)
            y += 64
            continue
        col = {"user": (140, 200, 255), "ai": TEXT, "tool": (130, 210, 150), "dim": DIM, "ok": (130, 210, 150), "ping": ACCENT}[kind]
        fnt = f_monob if kind in ("user", "ping") else f_mono
        d.text((x, y), txt, font=fnt, fill=col)
        y += 22
    if cursor is not None:
        d.text((x, y), "> " + cursor, font=f_monob, fill=(140, 200, 255))
        tw = d.textlength("> " + cursor, font=f_monob)
        d.rectangle((x + tw + 2, y + 2, x + tw + 10, y + 17), fill=TEXT)

def browser(base):
    box = (110, 96, 690, 430)
    d = window(base, box, "Docs \u2014 Browser", body=(236, 238, 242), bar=(214, 217, 224))
    d.rounded_rectangle((box[0] + 20, box[1] + 46, box[2] - 20, box[1] + 76), 6, fill=(220, 223, 230))
    y = box[1] + 96
    for w in [420, 500, 380, 470, 300, 440, 360]:
        d.rounded_rectangle((box[0] + 24, y, box[0] + 24 + w, y + 12), 4, fill=(205, 209, 218))
        y += 30

def taskbar(base, badge=0, frame=0):
    d = ImageDraw.Draw(base)
    d.rectangle((0, TASK_Y, W, H), fill=(28, 30, 36))
    d.line((0, TASK_Y, W, TASK_Y), fill=(50, 53, 62))
    for i in range(4):
        d.rounded_rectangle((300 + i * 46, TASK_Y + 7, 324 + i * 46, TASK_Y + 29), 5, fill=(60, 64, 76))
    d.text((W - 16, TASK_Y + 18), "22:12", font=f_ui, fill=TEXT, anchor="rm")
    tx = W - 86
    if badge:
        base.alpha_composite(duck_attn[frame % 2], (tx, TASK_Y + 7))
        bx, by = tx + 14, TASK_Y + 4
        d.ellipse((bx, by, bx + 14, by + 14), fill=(220, 50, 50))
        d.text((bx + 7, by + 7), str(badge), font=font("seguisb.ttf", 10), fill=(255, 255, 255), anchor="mm")
    else:
        base.alpha_composite(duck_idle, (tx, TASK_Y + 7))
    return tx

def caption(base, title, sub=""):
    d = ImageDraw.Draw(base)
    d.rectangle((0, 0, W, CAP_H), fill=(12, 13, 17))
    d.line((0, CAP_H, W, CAP_H), fill=(45, 48, 58))
    base.alpha_composite(duck_small, (16, 14))
    d.text((56, 28 if not sub else 18), title, font=f_cap, fill=TEXT, anchor="lm")
    if sub:
        d.text((56, 42), sub, font=f_cap2, fill=DIM, anchor="lm")

def pointer(base, x, y, click=False):
    d = ImageDraw.Draw(base)
    if click:
        d.ellipse((x - 14, y - 14, x + 14, y + 14), outline=ACCENT, width=3)
    pts = [(x, y), (x, y + 20), (x + 5, y + 15), (x + 9, y + 24), (x + 12, y + 22), (x + 8, y + 14), (x + 15, y + 14)]
    d.polygon(pts, fill=(255, 255, 255), outline=(0, 0, 0))

def phone(base, x):
    box = (x, 92, x + 190, 432)
    shadow(base, box, r=26, alpha=170)
    d = ImageDraw.Draw(base)
    d.rounded_rectangle(box, 26, fill=(10, 10, 12), outline=(80, 84, 96), width=3)
    d.rounded_rectangle((x + 8, 100, x + 182, 424), 20, fill=(32, 40, 62))
    d.text((x + 95, 150), "22:12", font=font("segoeuil.ttf", 40), fill=(240, 242, 248), anchor="mm")
    d.text((x + 95, 182), "Friday, December 4", font=f_ui, fill=(200, 205, 220), anchor="mm")
    c = (x + 16, 214, x + 174, 300)
    d.rounded_rectangle(c, 12, fill=(235, 238, 244))
    base.alpha_composite(app_png.resize((22, 22), Image.NEAREST), (x + 24, 222))
    d.text((x + 52, 233), "ntfy \u00b7 now", font=font("segoeui.ttf", 11), fill=(90, 96, 110), anchor="lm")
    d.text((x + 26, 256), "Needs your permission", font=f_uib, fill=(20, 22, 28), anchor="lm")
    d.text((x + 26, 278), "my-app \u00b7 22:12", font=f_ui, fill=(70, 76, 90), anchor="lm")

def dim(base, a=110):
    base.alpha_composite(Image.new("RGBA", base.size, (0, 0, 0, a)))

def tray_menu(base, tx):
    rows = ["my-app \u00b7 Needs your permission \u00b7 3min 12s", "api \u00b7 Waiting for you \u00b7 1min 05s"]
    w, h = 330, 30 * len(rows) + 16
    x1 = min(W - 8, tx + 60); x0 = x1 - w; y1 = TASK_Y - 8; y0 = y1 - h
    shadow(base, (x0, y0, x1, y1), r=8)
    d = ImageDraw.Draw(base)
    d.rounded_rectangle((x0, y0, x1, y1), 8, fill=(44, 46, 54), outline=(70, 74, 86))
    for i, r in enumerate(rows):
        yy = y0 + 8 + i * 30
        if i == 0:
            d.rounded_rectangle((x0 + 6, yy, x1 - 6, yy + 28), 5, fill=(64, 68, 82))
        d.text((x0 + 16, yy + 14), r, font=f_ui, fill=TEXT, anchor="lm")

def blank():
    im = Image.new("RGBA", (W, H), BG + (255,))
    d = ImageDraw.Draw(im)
    for i in range(0, W, 40):  # leve textura de fundo
        d.line((i, CAP_H, i, TASK_Y), fill=(21, 23, 30))
    return im

ASK = [("user", "> deploy the new version"), ("ai", "\u25cf I'll build and run the deploy script."),
       ("tool", "  Bash(npm run deploy)")]
ASK_BOX = ("box", ("Allow this command?", "> 1. Yes   2. No"))

frames = []
def add(im, ms):
    frames.append((im.convert("RGB"), ms))

# 1) você sai da janela
im = blank(); editor(im, ASK[:2]); browser(im); taskbar(im); caption(im, "Claude Code is working. You switch to something else.")
add(im, 2200)

# 2) aviso nativo entra deslizando
for i, t in enumerate([1.0, 0.7, 0.45, 0.25, 0.1, 0.0]):
    im = blank(); editor(im, ASK); browser(im); taskbar(im, badge=1, frame=i)
    im.alpha_composite(toast, (TOAST_X + int(t * 380), TOAST_Y))
    caption(im, "Claude needs you \u2192 a real Windows notice", "project, branch and what it wants")
    add(im, 50)
for k in range(4):
    im = blank(); editor(im, ASK); browser(im); taskbar(im, badge=1, frame=k)
    im.alpha_composite(toast, (TOAST_X, TOAST_Y))
    caption(im, "Claude needs you \u2192 a real Windows notice", "project, branch and what it wants")
    add(im, 650)

# 3) clique leva à sessão exata
bx, by = TOAST_X + 66, TOAST_Y + 158
for i in range(8):
    t = (i + 1) / 8
    px, py = int(300 + (bx - 300) * t), int(200 + (by - 200) * t)
    im = blank(); editor(im, ASK); browser(im); taskbar(im, badge=1, frame=i)
    im.alpha_composite(toast, (TOAST_X, TOAST_Y)); pointer(im, px, py)
    caption(im, "One click \u2192 back to the exact session", "VS Code, Windows Terminal, JetBrains, Git Bash...")
    add(im, 45)
im = blank(); editor(im, ASK); browser(im); taskbar(im, badge=1)
im.alpha_composite(toast, (TOAST_X, TOAST_Y)); pointer(im, bx, by, click=True)
caption(im, "One click \u2192 back to the exact session", "VS Code, Windows Terminal, JetBrains, Git Bash...")
add(im, 250)
im = blank(); editor(im, ASK + [ASK_BOX]); taskbar(im)
caption(im, "One click \u2192 back to the exact session", "VS Code, Windows Terminal, JetBrains, Git Bash...")
add(im, 2200)

# 4) silêncio quando faz sentido
QUIET = [("user", "> what does this function return?"), ("ai", "\u25cf It returns the parsed config."), ("dim", "  (answered in 4s)")]
im = blank(); editor(im, QUIET); taskbar(im)
d = ImageDraw.Draw(im)
d.rounded_rectangle((574, 190, 784, 270), 10, fill=(30, 33, 42), outline=(60, 64, 78))
d.text((679, 216), "no notice", font=f_mid, fill=ACCENT, anchor="mm")
d.text((679, 248), "you're already here", font=f_ui, fill=DIM, anchor="mm")
caption(im, "Knows when to stay quiet", "you're looking, short answers, Do Not Disturb, presentations")
add(im, 2600)

# 5) longe do PC: celular
for i, t in enumerate([1.0, 0.6, 0.3, 0.1, 0.0]):
    im = blank(); editor(im, ASK + [ASK_BOX]); taskbar(im, badge=1, frame=i); dim(im)
    phone(im, 580 + int(t * 260))
    caption(im, "Away from your desk? It insists, then goes to your phone", "ntfy app, set up with a QR code \u00b7 Slack, Teams, Discord too")
    add(im, 50)
im = blank(); editor(im, ASK + [ASK_BOX]); taskbar(im, badge=1); dim(im); phone(im, 580)
caption(im, "Away from your desk? It insists, then goes to your phone", "ntfy app, set up with a QR code \u00b7 Slack, Teams, Discord too")
add(im, 2600)

# 6) personalize falando
cmd = "/ping if the deploy fails, send it to my phone"
BASE6 = [("dim", "  Ping 0.1.6 \u00b7 on")]
for n in list(range(0, len(cmd) + 1, 3)) + [len(cmd)]:
    im = blank(); editor(im, BASE6, cursor=cmd[:n]); taskbar(im)
    caption(im, "Customize it in plain words", "rules, modes and quiet hours \u2014 no config files")
    add(im, 40)
im = blank()
editor(im, BASE6 + [("user", "> " + cmd), ("ping", "Rule r1 created: type error + contains \"deploy\" \u2192 phone")])
taskbar(im); caption(im, "Customize it in plain words", "rules, modes and quiet hours \u2014 no config files")
add(im, 3000)

# 7) pato na bandeja
for k in range(6):
    im = blank(); editor(im, ASK); browser(im); tx = taskbar(im, badge=2, frame=k)
    if k >= 2:
        tray_menu(im, tx); pointer(im, tx + 10, TASK_Y + 16)
    caption(im, "Tray duck: what's waiting, one click away", "Windows \u00b7 or press Ctrl+Alt+P")
    add(im, 600)

# 8) cartão final
im = blank()
d = ImageDraw.Draw(im)
d.rectangle((0, 0, W, H), fill=(14, 15, 20))
im.alpha_composite(duck_big, (W // 2 - 75, 70))
d.text((W // 2, 262), "Ping", font=f_big, fill=TEXT, anchor="mm")
d.text((W // 2, 312), "Customizable notifications for Claude Code", font=f_mid, fill=ACCENT, anchor="mm")
d.text((W // 2, 352), "Set it up in plain words \u00b7 quiet when it should be \u00b7 one click to the session", font=f_small, fill=DIM, anchor="mm")
d.text((W // 2, 392), "Windows \u00b7 macOS \u00b7 Linux  \u2014  pt-BR \u00b7 en \u00b7 es", font=f_small, fill=DIM, anchor="mm")
add(im, 3200)

# GIF com paleta compartilhada (menor e sem cintilação)
keys = sorted(set(range(0, len(frames), max(1, len(frames) // 10))) | {len(frames) - 1})
pal_src = Image.new("RGB", (W, H * len(keys)))
for i, idx in enumerate(keys):
    pal_src.paste(frames[idx][0], (0, H * i))
pal = pal_src.quantize(colors=200, method=Image.Quantize.MEDIANCUT)
q = [f.quantize(palette=pal, dither=Image.Dither.NONE) for f, _ in frames]
q[0].save(OUT, save_all=True, append_images=q[1:], duration=[ms for _, ms in frames], loop=0, optimize=True, disposal=1)
total = sum(ms for _, ms in frames)
print(f"{len(frames)} frames, {total/1000:.1f}s")
# quadros-chave para revisão
for i, idx in enumerate([0, 9, 21, 22, 28, 50, len(frames) - 6, len(frames) - 1]):
    frames[min(idx, len(frames) - 1)][0].save(f"{HERE}/key{i}.png")
