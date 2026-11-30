"""程序化生成地面与熔岩主题的贴图。

不需要任何外部素材：
- 普通地面：草地、泥土和石子（80x40）；
- 熔岩地面：深色岩石和橙色裂纹（80x40）；
- 熔岩洞背景：带洞顶和背景石钟乳的洞窟（640x360）；
- 石钟乳 / 石笋：第二关替换管子的障碍物（41x160，下半截垂直翻转使用）；
- 火苗：熔岩地表上跳动的 3 帧小火苗（14x22）；
- 焦黑过渡带：普通地面和熔岩地面的交界（24x40）；
- 关卡路牌：指向第二关的木牌（84x58，文字由游戏绘制）。

脚本会直接覆盖 internal/assets/images/ 下对应的 PNG。

用法（需要 Pillow）：
    py -3 tools/gen_ground.py
"""

from pathlib import Path

from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parent.parent
OUT_DIR = ROOT / "internal" / "assets" / "images"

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

normal.save(OUT_DIR / "ground_normal.png")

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

lava.save(OUT_DIR / "ground_lava.png")

# ---------- 熔岩洞背景（640x360） ----------
CAVE_W, CAVE_H = 640, 360
cave = Image.new("RGBA", (CAVE_W, CAVE_H), (0, 0, 0, 255))
d = ImageDraw.Draw(cave)

# 越靠近地面越暖的深色渐变，整个画面没有天空色
for y in range(CAVE_H):
    t = y / (CAVE_H - 1)
    d.line([(0, y), (CAVE_W - 1, y)],
           fill=(int(18 + 18 * t), int(10 + 8 * t), int(12 + 7 * t), 255))

# 左右两侧的远景岩壁
d.polygon([(0, 0), (140, 0), (110, 70), (135, 130), (95, 210), (120, 280), (50, 320), (0, 330)],
          fill=(30, 17, 19, 255))
d.polygon([(640, 0), (500, 0), (530, 70), (505, 130), (545, 210), (520, 280), (590, 320), (640, 330)],
          fill=(30, 17, 19, 255))
d.polygon([(0, 40), (95, 30), (70, 110), (90, 170), (55, 240), (30, 300), (0, 300)],
          fill=(24, 14, 16, 255))
d.polygon([(640, 40), (545, 30), (570, 110), (550, 170), (585, 240), (610, 300), (640, 300)],
          fill=(24, 14, 16, 255))

# 洞顶：锯齿状的岩层边缘
ceiling = [(0, 0), (CAVE_W, 0)]
jag = [(620, 26), (600, 52), (585, 34), (560, 62), (540, 40), (515, 58),
       (490, 30), (465, 55), (440, 36), (410, 60), (385, 42), (355, 58),
       (330, 34), (300, 56), (275, 38), (245, 60), (220, 40), (190, 54),
       (165, 32), (140, 58), (115, 38), (90, 56), (65, 34), (40, 52), (15, 30), (0, 46)]
ceiling.extend(jag)
d.polygon(ceiling, fill=(34, 20, 22, 255))
d.line(jag, fill=(22, 12, 14, 255), width=2)

# 洞顶垂下的背景石钟乳
for x, length, width in ((70, 58, 18), (150, 36, 12), (230, 70, 20),
                         (330, 30, 10), (420, 64, 22), (520, 44, 14), (590, 30, 10)):
    d.polygon([(x - width, 24), (x + width, 24), (x, 24 + length)], fill=(40, 23, 25, 255))
    d.line([(x - width + 3, 26), (x, 24 + length - 4)], fill=(58, 33, 30, 255))

# 岩壁上的熔岩裂纹
for pts, c in (
    ([(20, 90), (30, 130), (26, 180), (40, 220)], (188, 54, 10, 255)),
    ([(610, 100), (596, 140), (604, 190), (590, 230)], (188, 54, 10, 255)),
    ([(210, 40), (200, 70), (206, 100)], (150, 60, 16, 255)),
    ([(400, 30), (410, 62), (402, 90)], (150, 60, 16, 255)),
):
    d.line(pts, fill=c)

# 地面附近的熔岩反光
glow = Image.new("RGBA", (CAVE_W, CAVE_H), (0, 0, 0, 0))
gd = ImageDraw.Draw(glow)
for i in range(12):
    y0 = 280 - i * 8
    gd.rectangle([0, y0, CAVE_W - 1, y0 + 8], fill=(255, 90, 10, 12))
cave = Image.alpha_composite(cave, glow)
d = ImageDraw.Draw(cave)

# 空中飘散的余烬
for x, y in ((90, 250), (170, 210), (260, 270), (310, 190), (380, 240), (470, 200),
             (540, 260), (580, 160), (140, 130), (450, 110), (350, 90), (80, 180)):
    d.point((x, y), fill=(255, 196, 66, 255))
    d.point((x + 1, y), fill=(255, 116, 22, 180))

cave.save(OUT_DIR / "cave_bg.png")

# ---------- 石钟乳 / 石笋贴图（41x160） ----------
SPIKE_W, SPIKE_H = 41, 160
spike = Image.new("RGBA", (SPIKE_W, SPIKE_H), (0, 0, 0, 0))
d = ImageDraw.Draw(spike)

spike_outline = (20, 10, 9, 255)
spike_rock = (56, 32, 30, 255)
spike_rock_dark = (38, 22, 21, 255)

spike_pts = [
    (0, 0), (40, 0), (40, 8), (38, 16), (36, 34), (34, 58), (33, 80), (32, 104), (31, 124), (31, 140),
    (29, 150), (27, 145), (25, 158), (23, 147), (21, 160), (19, 147), (17, 158), (15, 145), (13, 150),
    (11, 140), (10, 124), (9, 104), (8, 80), (7, 58), (5, 34), (3, 16), (1, 8),
]
d.polygon(spike_pts, fill=spike_rock, outline=spike_outline)

# 顶端岩层边缘与熔岩裂纹
d.line([(0, 9), (40, 9)], fill=spike_rock_dark)
d.line([(3, 12), (16, 12)], fill=lava_dark)
d.line([(24, 12), (37, 12)], fill=lava_dark)
d.line([(20, 20), (20, 55), (17, 75), (17, 105), (20, 125)], fill=lava_dark)
d.line([(21, 22), (21, 53), (18, 73), (18, 103), (21, 123)], fill=lava_mid)
d.line([(30, 40), (27, 55), (27, 85)], fill=lava_dark)
d.line([(11, 45), (14, 62), (14, 92)], fill=lava_dark)
d.line([(18, 76), (25, 76)], fill=lava_dark)
d.line([(14, 106), (19, 106)], fill=lava_dark)
d.line([(27, 110), (24, 130)], fill=lava_mid)

# 边缘橙色反光与余烬
for x, y in ((4, 30), (6, 60), (8, 95), (36, 45), (35, 80), (33, 115), (21, 140), (20, 150)):
    d.point((x, y), fill=lava_mid)
for x, y in ((5, 50), (37, 65), (30, 95), (12, 120), (22, 135)):
    d.point((x, y), fill=ember)

spike.save(OUT_DIR / "stalactite.png")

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
    flame.save(OUT_DIR / f"lava_flame{i}.png")

# ---------- 普通地面到熔岩地面的焦黑过渡带（24x40） ----------
EDGE_W, EDGE_H = 24, 40
edge = Image.new("RGBA", (EDGE_W, EDGE_H), (0, 0, 0, 0))
d = ImageDraw.Draw(edge)

jagged = [(10, 0), (14, 3), (9, 7), (13, 11), (8, 15), (12, 19),
          (7, 23), (11, 27), (6, 31), (10, 35), (7, 39)]
d.polygon(jagged + [(EDGE_W - 1, 39), (EDGE_W - 1, 0)], fill=(32, 18, 16, 255))

# 焦黑的草皮顶部，从左往右逐渐过渡到岩壳
for y in range(0, 6):
    d.line([(9 + y % 3, y), (EDGE_W - 1, y)], fill=(44, 28, 18, 255))
d.line([(10, 0), (13, 2)], fill=(52, 64, 24, 255))

# 焦黑带里的熔岩裂缝与余烬
d.line([(12, 2), (16, 10), (14, 18), (18, 26), (15, 34)], fill=lava_dark)
d.line([(13, 3), (17, 11), (15, 19), (19, 27)], fill=lava_mid)
d.line([(20, 5), (20, 14), (18, 20), (21, 30)], fill=lava_dark)
for x, y in ((16, 7), (19, 16), (17, 28), (21, 36), (14, 24)):
    d.point((x, y), fill=ember)

# 左侧的锯齿轮廓
d.line(jagged, fill=(18, 10, 9, 255))
edge.save(OUT_DIR / "lava_edge.png")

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
sign.save(OUT_DIR / "signpost.png")

print(f"已生成地面、洞窟背景、石钟乳、火苗、过渡带和路牌到 {OUT_DIR}")
