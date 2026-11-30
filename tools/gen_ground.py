"""程序化生成两种地面贴图（80x40，PNG）。

不需要任何外部素材：普通地面由草地、泥土和石子组成，熔岩地面由深色岩石和
橙色裂纹组成。脚本会直接覆盖 internal/assets/images/ground_*.png。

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

print(f"已生成 {OUT_DIR / 'ground_normal.png'} 和 {OUT_DIR / 'ground_lava.png'}（{W}x{H}）")
