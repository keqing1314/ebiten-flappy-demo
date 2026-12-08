"""程序化生成地面与熔岩主题的贴图。
主要是外部素材难找，且不统一，使用AI生成的素材效果意外的合适
不需要任何外部素材：
- 普通地面：草地、泥土和石子（80x40）；
- 熔岩地面：深色岩石和橙色裂纹（80x40）；
- 熔岩洞背景：洞顶、背景石钟乳与洞壁（640x360）；
- 石钟乳：一张尖端贴图（41x120），纵向拉伸填满洞顶到空隙的距离，翻转过来就是石笋；
- 火苗：熔岩地表上跳动的 3 帧小火苗（14x22）；
- 焦黑过渡带：普通地面和熔岩地面的交界（44x40）；
- 关卡路牌：指向第二关的木牌（84x104，文字由游戏绘制）；
- 云朵：天空视差滚动用的两种云（88x36 / 58x28）。

脚本会直接覆盖 internal/assets/images/ 下 background/ 与 environment/ 子目录里对应的 PNG。

用法（需要 Pillow）：
    py -3 tools/gen_ground.py
"""

from pathlib import Path

import math

from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parent.parent
OUT_DIR = ROOT / "internal" / "assets" / "images"
BG_DIR = OUT_DIR / "background"
ENV_DIR = OUT_DIR / "environment"
BG_DIR.mkdir(parents=True, exist_ok=True)
ENV_DIR.mkdir(parents=True, exist_ok=True)

W, H = 80, 40

# ---------- 普通地面：草地 + 泥土 ----------
normal = Image.new("RGBA", (W, H), (0, 0, 0, 0))
d = ImageDraw.Draw(normal)

outline = (28, 61, 18, 255)
grass_hi = (140, 214, 80, 255)
grass = (98, 178, 50, 255)
grass_dark = (64, 122, 33, 255)
dirt = (139, 94, 51, 255)
dirt_dark = (108, 70, 38, 255)
dirt_light = (166, 118, 70, 255)
stone = (122, 102, 88, 255)

d.rectangle([0, 0, W - 1, H - 1], fill=dirt)
d.rectangle([0, 0, W - 1, 6], fill=grass)
d.line([(0, 0), (W - 1, 0)], fill=outline)
d.rectangle([0, 5, W - 1, 6], fill=grass_dark)
d.line([(0, 7), (W - 1, 7)], fill=dirt_dark)

for x in (3, 9, 16, 23, 31, 37, 44, 52, 58, 66, 73, 78):
    d.point((x, 2), fill=grass_hi)
    d.point((x + 1, 3), fill=grass_hi)
for x in (6, 14, 27, 34, 47, 55, 63, 70, 76):
    d.point((x, 6), fill=grass)
    d.point((x, 7), fill=grass)
for x in (11, 20, 30, 42, 50, 61, 69):
    d.point((x, 8), fill=grass_dark)

for x, y, c in (
    (4, 12, dirt_light), (5, 13, dirt_light), (19, 10, dirt_dark),
    (20, 11, dirt_dark), (33, 15, dirt_light), (10, 21, stone),
    (11, 21, stone), (10, 22, dirt_dark), (25, 25, dirt_light),
    (26, 26, dirt_light), (7, 32, dirt_dark), (18, 30, stone),
    (18, 31, dirt_dark), (30, 35, dirt_light), (14, 37, dirt_dark),
    (35, 28, dirt_dark), (2, 25, dirt_light), (37, 22, dirt_dark),
    (46, 13, dirt_dark), (52, 18, dirt_light), (53, 19, dirt_light),
    (58, 11, stone), (59, 12, dirt_dark), (64, 24, dirt_light),
    (70, 33, stone), (71, 33, stone), (69, 34, dirt_dark),
    (75, 20, dirt_light), (43, 29, dirt_dark), (48, 36, dirt_light),
    (56, 30, dirt_light), (77, 27, dirt_dark), (41, 16, dirt_dark),
):
    d.point((x, y), fill=c)

normal.save(ENV_DIR / "ground_normal.png")

# ---------- 熔岩地面：焦黑岩壳 + 熔岩裂纹 ----------
lava = Image.new("RGBA", (W, H), (0, 0, 0, 0))
d = ImageDraw.Draw(lava)

crust_outline = (24, 12, 10, 255)
crust = (76, 43, 39, 255)
crust_dark = (50, 29, 27, 255)
rock = (42, 25, 25, 255)
rock_dark = (28, 16, 16, 255)
lava_hi = (255, 196, 66, 255)
lava_mid = (255, 116, 22, 255)
lava_dark = (188, 54, 10, 255)
ember = (255, 226, 120, 255)

d.rectangle([0, 0, W - 1, H - 1], fill=rock)
d.rectangle([0, 0, W - 1, 6], fill=crust)
d.line([(0, 0), (W - 1, 0)], fill=crust_outline)
d.rectangle([0, 5, W - 1, 6], fill=crust_dark)
d.line([(0, 7), (W - 1, 7)], fill=rock_dark)

# 岩壳上的裂纹
d.line([(3, 2), (13, 2)], fill=lava_hi)
d.line([(5, 3), (12, 3)], fill=lava_mid)
d.line([(24, 1), (24, 5)], fill=lava_mid)
d.line([(25, 2), (31, 2)], fill=lava_mid)
d.line([(31, 2), (34, 4)], fill=lava_hi)
d.line([(45, 2), (53, 2), (56, 4)], fill=lava_mid)
d.line([(46, 3), (52, 3)], fill=lava_hi)
d.line([(66, 1), (66, 4)], fill=lava_mid)
d.line([(60, 4), (64, 4)], fill=lava_hi)
d.point((17, 4), fill=lava_mid)
d.point((18, 5), fill=lava_dark)
d.point((71, 4), fill=lava_mid)

# 左半部分的裂纹
d.line([(8, 8), (8, 17), (13, 22), (13, 31)], fill=lava_dark)
d.line([(8, 9), (8, 16), (12, 21), (12, 29)], fill=lava_mid)
d.line([(12, 22), (18, 22)], fill=lava_mid)
d.line([(30, 9), (30, 14), (26, 18), (26, 27)], fill=lava_dark)
d.line([(31, 10), (31, 13), (27, 17), (27, 25)], fill=lava_mid)
d.line([(27, 18), (22, 18)], fill=lava_dark)
d.line([(4, 28), (9, 28), (11, 30)], fill=lava_dark)
d.point((9, 29), fill=lava_mid)

# 右半部分换一种裂纹，让 80px 的图块重复时没那么明显
d.line([(45, 9), (45, 20), (50, 24), (50, 30)], fill=lava_dark)
d.line([(46, 10), (46, 19), (51, 23), (51, 28)], fill=lava_mid)
d.line([(51, 24), (57, 24)], fill=lava_mid)
d.line([(66, 10), (61, 14), (61, 22), (57, 27)], fill=lava_dark)
d.line([(67, 11), (62, 15), (62, 21), (58, 26)], fill=lava_mid)
d.line([(62, 16), (67, 16)], fill=lava_dark)
d.line([(70, 32), (75, 32), (78, 29)], fill=lava_dark)
d.line([(71, 33), (74, 33)], fill=lava_mid)
d.line([(39, 34), (44, 34)], fill=lava_dark)
d.point((44, 35), fill=lava_mid)

# 余烬
for x, y in (
    (6, 15), (18, 12), (22, 25), (35, 12), (15, 34), (33, 24),
    (5, 38), (24, 38), (43, 12), (55, 13), (63, 30), (73, 18),
    (49, 34), (67, 36), (78, 22), (40, 21),
):
    d.point((x, y), fill=ember)

lava.save(ENV_DIR / "ground_lava.png")

# ---------- 熔岩洞背景（640x360） ----------
# 洞顶用「起伏的岩层曲线 + 曲线上的悬挂峰」拼成一体，峰顶和岩层是同一条多边形，
# 所以看起来是从洞顶长出来的，而不是悬浮的三角形。
CAVE_W, CAVE_H = 640, 360
cave = Image.new("RGBA", (CAVE_W, CAVE_H), (0, 0, 0, 255))
d = ImageDraw.Draw(cave)


def wavy(y0, amp, phase, step=2, x0=0, x1=CAVE_W):
    """沿 x 生成一条有多个频率叠加的起伏曲线。"""
    pts = []
    for x in range(x0, x1 + 1, step):
        y = (y0
             + amp * math.sin(x / 63.0 + phase)
             + amp * 0.5 * math.sin(x / 27.0 + phase * 2.1)
             + amp * 0.2 * math.sin(x / 11.0 + phase * 3.3))
        pts.append([x, y])
    return pts


def add_spikes(pts, spikes):
    """在曲线上按 (中心 x, 下垂深度, 半宽) 加出钟乳状的凸起。"""
    for x0, depth, half in spikes:
        for p in pts:
            u = (p[0] - x0) / half
            if -1 <= u <= 1:
                p[1] += depth * (1 - abs(u) ** 1.25) * (0.55 + 0.45 * (1 - abs(u)))


# 深色渐变底：越靠近地面越暖
for y in range(CAVE_H):
    t = y / (CAVE_H - 1)
    d.line([(0, y), (CAVE_W - 1, y)],
           fill=(int(13 + 24 * t), int(9 + 11 * t), int(11 + 10 * t), 255))

# 远景岩层
far = wavy(44, 18, 0.4)
add_spikes(far, [(52, 30, 19), (128, 46, 22), (232, 24, 16), (318, 54, 24),
                 (404, 30, 18), (492, 42, 21), (572, 26, 17), (620, 38, 20)])
d.polygon(far + [[CAVE_W, 0], [0, 0]], fill=(22, 13, 15, 255))

# 中景岩层：背景石钟乳直接并进多边形
mid = wavy(80, 14, 1.9)
add_spikes(mid, [(44, 70, 18), (104, 38, 15), (188, 86, 20), (268, 42, 16),
                 (348, 72, 19), (438, 44, 15), (512, 90, 21), (592, 50, 17)])
d.polygon(mid + [[CAVE_W, 0], [0, 0]], fill=(31, 19, 21, 255))
d.line([(p[0], p[1] + 1) for p in mid], fill=(56, 32, 28, 255), width=1)

# 近景洞顶檐口：最暗，压出岩层厚度
lip = wavy(20, 6, 4.2)
add_spikes(lip, [(88, 28, 15), (198, 18, 12), (316, 32, 16), (430, 16, 12),
                 (516, 24, 14), (596, 14, 11)])
d.polygon(lip + [[CAVE_W, 0], [0, 0]], fill=(15, 9, 11, 255))

# 两侧洞壁：用平滑曲线而不是直线，避免生硬的几何感
left_wall = [[0, 0]]
for y in range(0, CAVE_H + 1, 4):
    x = 34 + 22 * math.sin(y / 47.0 + 0.8) + 12 * math.sin(y / 19.0 + 2.2)
    left_wall.append([max(0.0, x), y])
left_wall.append([0, CAVE_H])
d.polygon(left_wall, fill=(25, 15, 17, 255))

right_wall = [[CAVE_W, 0]]
for y in range(0, CAVE_H + 1, 4):
    x = CAVE_W - 30 - 20 * math.sin(y / 41.0 + 2.4) - 14 * math.sin(y / 23.0 + 0.6)
    right_wall.append([min(float(CAVE_W), x), y])
right_wall.append([CAVE_W, CAVE_H])
d.polygon(right_wall, fill=(25, 15, 17, 255))

# 洞壁靠近熔岩的一侧亮一点，暗示地面光源
d.line([(p[0] + 3, p[1]) for p in left_wall[1:-1]], fill=(46, 26, 24, 255), width=2)
d.line([(p[0] - 3, p[1]) for p in right_wall[1:-1]], fill=(46, 26, 24, 255), width=2)

# 雾化：远处压暗，让洞顶和洞壁有纵深
fog = Image.new("RGBA", (CAVE_W, CAVE_H), (0, 0, 0, 0))
fd = ImageDraw.Draw(fog)
for y in range(CAVE_H):
    a = int(90 * max(0.0, 1 - y / 220.0))
    fd.line([(0, y), (CAVE_W - 1, y)], fill=(14, 9, 11, a))
cave = Image.alpha_composite(cave, fog)

# 地面附近的熔岩反光：逐行渐变，越往上越淡，避免出现一条生硬的分界
glow = Image.new("RGBA", (CAVE_W, CAVE_H), (0, 0, 0, 0))
gd = ImageDraw.Draw(glow)
for y in range(190, CAVE_H):
    t = (y - 190) / (CAVE_H - 1 - 190)
    gd.line([(0, y), (CAVE_W - 1, y)], fill=(255, 96, 12, int(66 * t * t)))
cave = Image.alpha_composite(cave, glow)
d = ImageDraw.Draw(cave)

# 极暗的洞壁裂纹与飘散的余烬
for pts in ([(14, 120), (22, 168), (18, 214)], [(626, 132), (616, 176), (622, 226)]):
    d.line(pts, fill=(74, 34, 20, 255), width=1)
for x, y in ((96, 250), (172, 208), (262, 272), (312, 188), (382, 244), (472, 202),
             (540, 262), (582, 158), (142, 132), (450, 112), (352, 92), (84, 182)):
    d.point((x, y), fill=(255, 170, 60, 200))

# 洞口不留透明遮罩：贴图整块不透明，滑入时的起伏边缘由 Go 侧按横条错位绘制，
# 这样完全进入洞穴后整块贴在屏幕上，不会残留洞口接缝。

cave.save(BG_DIR / "cave_bg.png")

# ---------- 石钟乳：一张贴图，纵向拉伸填满洞顶到空隙的距离 ----------
SPIKE_W = 41
SPIKE_LIT = (120, 105, 100, 255)
SPIKE_BASE = (92, 79, 76, 255)
SPIKE_DARK = (64, 52, 52, 255)
SPIKE_EDGE = (34, 23, 23, 255)

TIP_H = 120
tip = Image.new("RGBA", (SPIKE_W, TIP_H), (0, 0, 0, 0))
td = ImageDraw.Draw(tip)
for y in range(TIP_H):
    t = y / (TIP_H - 1)
    half = (SPIKE_W / 2 - 0.5) * (1 - t ** 1.25)
    wobble = 1.6 * math.sin(y / 5.3) + 0.9 * math.sin(y / 13.0 + 1.1)
    x0 = int(round(SPIKE_W / 2 - half + wobble))
    x1 = int(round(SPIKE_W / 2 + half + wobble * 0.7))
    x0 = max(0, min(x0, SPIKE_W - 1))
    x1 = max(0, min(x1, SPIKE_W - 1))
    if x1 < x0:
        x0, x1 = x1, x0
    td.line([(x0, y), (x1, y)], fill=SPIKE_BASE)
    if x1 - x0 > 3:
        td.line([(x0, y), (x0 + 4, y)], fill=SPIKE_LIT)
        td.line([(x1 - 3, y), (x1, y)], fill=SPIKE_DARK)
    td.point((x0, y), fill=SPIKE_EDGE)
    td.point((x1, y), fill=SPIKE_EDGE)
for y in (8, 22, 38, 56, 74, 92):
    t = y / (TIP_H - 1)
    half = (SPIKE_W / 2 - 0.5) * (1 - t ** 1.25)
    x0 = int(round(SPIKE_W / 2 - half))
    x1 = int(round(SPIKE_W / 2 + half))
    td.point((x0 + 1, y), fill=(184, 90, 48, 255))
    td.point((x1 - 1, y), fill=(158, 72, 42, 255))
tip.save(ENV_DIR / "stalactite_tip.png")

# ---------- 天空的云朵（两种大小） ----------
def make_cloud(path, w, h, puffs, body_y):
    img = Image.new("RGBA", (w, h), (0, 0, 0, 0))
    cd = ImageDraw.Draw(img)
    for cx, cy, r in puffs:
        cd.ellipse([cx - r, cy - r + 4, cx + r, cy + r - 4], fill=(236, 244, 250, 255))
    cd.rectangle([puffs[0][0] - puffs[0][2] + 4, body_y,
                  puffs[-1][0] + puffs[-1][2] - 4, body_y + 7],
                 fill=(236, 244, 250, 255))
    for cx, cy, r in puffs:
        cd.ellipse([cx - r + 3, cy - r + 6, cx + r - 3, cy + r - 8], fill=(255, 255, 255, 255))
    for cx, cy, r in puffs:
        cd.arc([cx - r, cy - r + 10, cx + r, cy + r + 2], 20, 160, fill=(206, 221, 234, 255))
    img.save(path)


make_cloud(BG_DIR / "cloud0.png", 88, 36,
           ((22, 26, 16), (40, 20, 19), (60, 24, 16), (72, 28, 12), (48, 30, 20)), 26)
make_cloud(BG_DIR / "cloud1.png", 58, 28,
           ((14, 20, 11), (28, 15, 13), (42, 19, 11), (24, 22, 12)), 18)

# ---------- 单独的火苗（14x22，3 帧） ----------
FLAME_W, FLAME_H = 14, 22
flame_outline = (92, 22, 8, 255)
flame_outer = (214, 63, 10, 255)
flame_mid = (255, 122, 24, 255)
flame_inner = (255, 202, 74, 255)
flame_core = (255, 246, 190, 255)

outer_shapes = (
    [(7, 21), (1, 15), (3, 9), (2, 3), (6, 8), (7, 1), (9, 8), (12, 2), (12, 10), (13, 16), (9, 21)],
    [(7, 21), (2, 16), (4, 11), (1, 4), (6, 9), (8, 2), (10, 7), (12, 1), (13, 9), (12, 16), (9, 21)],
    [(7, 21), (3, 16), (5, 12), (4, 6), (7, 10), (9, 4), (10, 9), (11, 14), (12, 17), (9, 21)],
)


def shrink(poly, factor):
    cx, cy = 7, 21
    return [(round(cx + (x - cx) * factor), round(cy + (y - cy) * factor)) for x, y in poly]


for i, poly in enumerate(outer_shapes):
    flame = Image.new("RGBA", (FLAME_W, FLAME_H), (0, 0, 0, 0))
    d = ImageDraw.Draw(flame)
    d.polygon(poly, fill=flame_outer, outline=flame_outline)
    d.polygon(shrink(poly, 0.72), fill=flame_mid)
    d.polygon(shrink(poly, 0.45), fill=flame_inner)
    d.polygon(shrink(poly, 0.22), fill=flame_core)
    for x, y in ((3, 2), (10, 4), (6, 0)):
        d.point((x, y), fill=flame_inner)
    flame.save(ENV_DIR / f"lava_flame{i}.png")

# ---------- 普通地面到熔岩地面的焦黑过渡带（44x40） ----------
# 加宽后两种地面的交接有一段「烧穿」的缓冲带，不再是一道窄窄的黑边：
# 左边是烧焦断裂的草地轮廓，向右由焦黑一路过渡到熔岩的颜色。
EDGE_W, EDGE_H = 44, 40
jagged = [(9, 0), (14, 3), (8, 7), (13, 11), (7, 15), (12, 19),
          (6, 23), (11, 27), (5, 31), (10, 35), (6, 39)]

# 先按列做一条从焦黑到熔岩岩壳的渐变，再用锯齿多边形切成过渡带的形状。
# 右端刻意对齐熔岩地面的岩壳底色，接上熔岩地面时看不出第二条边。
band = Image.new("RGBA", (EDGE_W, EDGE_H), (0, 0, 0, 0))
bd = ImageDraw.Draw(band)
for x in range(EDGE_W):
    t = x / (EDGE_W - 1)
    bd.line([(x, 0), (x, EDGE_H - 1)],
            fill=(int(40 + 2 * t), int(24 + 1 * t), int(20 + 5 * t), 255))
mask = Image.new("L", (EDGE_W, EDGE_H), 0)
md = ImageDraw.Draw(mask)
md.polygon(jagged + [(EDGE_W - 1, EDGE_H - 1), (EDGE_W - 1, 0)], fill=255)
band.putalpha(mask)
edge = band
d = ImageDraw.Draw(edge)

# 顶部残留的草皮从左边的焦绿逐渐变成熔岩地面的岩壳
for x in range(EDGE_W):
    t = x / (EDGE_W - 1)
    if t < 0.16:
        c = (58, 74, 30, 255)
    elif t < 0.4:
        ash = t - 0.16
        c = (int(50 + 26 * ash / 0.24), int(34 + 9 * ash / 0.24), int(20 + 19 * ash / 0.24), 255)
    else:
        c = (76, 43, 39, 255)
    d.line([(x, 0), (x, 5)], fill=c)
d.line([(0, 0), (EDGE_W - 1, 0)], fill=(24, 12, 10, 255))
d.line([(0, 6), (EDGE_W - 1, 6)], fill=(50, 29, 27, 255))
d.line([(0, 7), (EDGE_W - 1, 7)], fill=(28, 16, 16, 255))

# 烧穿处的熔岩裂缝：形状参考熔岩地面的裂纹（短、带分叉），越靠右越亮，
# 这样过渡带看起来是「地面被烧穿」，而不是立着一排发光的柱子。
def edge_crack(pts, outer, inner):
    d.line(pts, fill=outer, width=1)
    d.line(pts[: max(1, len(pts) - 1)], fill=inner, width=1)


edge_crack([(17, 8), (17, 14), (13, 18), (13, 25), (17, 29), (17, 39)], lava_dark, lava_mid)
edge_crack([(13, 18), (20, 18)], lava_dark, lava_mid)
edge_crack([(25, 8), (25, 13), (29, 17), (29, 24)], lava_dark, lava_mid)
edge_crack([(29, 17), (23, 17)], lava_dark, lava_mid)
edge_crack([(33, 20), (33, 28), (37, 32)], lava_mid, lava_hi)
edge_crack([(40, 8), (40, 17), (36, 21), (36, 31), (40, 35)], lava_mid, lava_hi)
for x, y in ((19, 12), (22, 24), (27, 20), (31, 28), (38, 24),
             (35, 12), (15, 33), (42, 37), (21, 34), (28, 36)):
    d.point((x, y), fill=ember)

# 左侧锯齿描一圈暗色，强调烧断的轮廓
d.line(jagged, fill=(16, 9, 8, 255))
edge.save(ENV_DIR / "lava_edge.png")

# ---------- 关卡路牌（84x104，文字在游戏里用像素字体绘制） ----------
# 木柱做得高一些，让牌面高于角色头部，经过时文字不会被挡住。
SIGN_W, SIGN_H = 84, 104
sign = Image.new("RGBA", (SIGN_W, SIGN_H), (0, 0, 0, 0))
d = ImageDraw.Draw(sign)

# 木柱
d.rectangle([38, 28, 45, 103], fill=(92, 58, 30, 255), outline=(32, 18, 10, 255))
d.line([(40, 31), (40, 102)], fill=(126, 82, 42, 255))

# 指向右方的木牌
board = [(4, 6), (72, 6), (82, 18), (72, 30), (4, 30)]
d.polygon(board, fill=(198, 144, 74, 255), outline=(52, 30, 14, 255))
d.line([(8, 9), (70, 9)], fill=(158, 108, 52, 255))
d.line([(8, 27), (70, 27)], fill=(158, 108, 52, 255))
d.line([(8, 9), (8, 27)], fill=(158, 108, 52, 255))
for x, y in ((11, 12), (11, 24), (67, 12), (67, 24)):
    d.point((x, y), fill=(60, 40, 20, 255))
sign.save(ENV_DIR / "signpost.png")

print(f"已生成地面、洞窟背景、石钟乳、火苗、过渡带、路牌和云朵到 {BG_DIR} 与 {ENV_DIR}")
