package game

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// GroundKind 是地面的类型。
type GroundKind int

const (
	GroundNormal GroundKind = iota // 普通地面：接触不会掉血
	GroundLava                     // 熔岩地面：接触会掉血
)

// lavaEdgeColor 是普通地面与熔岩交界处的焦黑边缘。
var lavaEdgeColor = color.RGBA{R: 24, G: 12, B: 10, A: 0xff}

// Ground 是铺满屏幕底部的地面。
//
// 地面由可无缝平铺的贴图横向重复绘制而成，始终覆盖整个画面宽度、不会出现缺口；
// offset 随世界卷动速度增长，让地面看起来在向左移动。
//
// 进入熔岩关时不会整块切换：lavaStart 是熔岩区域在屏幕上的左边界，
// 它从屏幕右边缘开始，和地面一起向左滚动。玩家先看到熔岩从前方逼近，
// 真正走进熔岩区域（KindAt 返回 GroundLava）后才会受伤害。
type Ground struct {
	offset    float64
	lavaOn    bool    // 是否已经进入熔岩关
	lavaStart float64 // 熔岩区域的左边界（屏幕 x）
}

// SetKind 设置当前关卡的地面类型。第一次切换到熔岩地面时，
// 熔岩区域从屏幕右边缘出现，随后由 Update 随地面一起向左滚动。
func (g *Ground) SetKind(kind GroundKind) {
	if kind == GroundLava && !g.lavaOn {
		g.lavaOn = true
		g.lavaStart = ScreenWidth
	}
}

// KindAt 返回屏幕 x 处的地面类型。
func (g *Ground) KindAt(x float64) GroundKind {
	if g.lavaOn && x >= g.lavaStart {
		return GroundLava
	}
	return GroundNormal
}

// Update 按世界卷动速度推进地面偏移，让熔岩边界和地面同速左移。
func (g *Ground) Update(speed float64) {
	g.offset += speed
	if g.lavaOn {
		g.lavaStart -= speed
	}
}

// Draw 绘制地面。普通地面铺满整个宽度；如果熔岩区域已经进入画面，
// 再从熔岩边界向右覆盖一层熔岩贴图。
func (g *Ground) Draw(dst, normal, lava *ebiten.Image) {
	if !g.lavaOn || g.lavaStart >= ScreenWidth {
		drawGroundTiles(dst, normal, g.offset)
		return
	}
	if g.lavaStart <= 0 {
		drawGroundTiles(dst, lava, g.offset)
		return
	}

	drawGroundTiles(dst, normal, g.offset)
	drawGroundTilesFrom(dst, lava, g.offset, g.lavaStart)

	// 给两种地面的交界加一条焦黑边缘，让它看起来像熔岩烧过来的边界。
	vector.FillRect(dst, float32(g.lavaStart)-1, float32(GroundTop), 2, float32(GroundHeight), lavaEdgeColor, false)
}

// drawGroundTiles 把 tile 从屏幕左边缘开始平铺，图案与全局 offset 对齐。
func drawGroundTiles(dst, tile *ebiten.Image, offset float64) {
	b := tile.Bounds()
	tileW := float64(b.Dx())
	if tileW <= 0 {
		return
	}

	start := -math.Mod(offset, tileW)
	for x := start; x < ScreenWidth; x += tileW {
		drawSprite(dst, tile, x, GroundTop)
	}
}

// drawGroundTilesFrom 只绘制 x >= from 的部分，用于让熔岩从边界处开始覆盖。
// 图块仍然按全局 offset 对齐，因此边界移动时图案不会抖动。
func drawGroundTilesFrom(dst, tile *ebiten.Image, offset, from float64) {
	b := tile.Bounds()
	tileW := float64(b.Dx())
	if tileW <= 0 || from >= ScreenWidth {
		return
	}

	start := -math.Mod(offset, tileW)
	for x := start; x < ScreenWidth; x += tileW {
		if x+tileW <= from {
			continue
		}
		if x >= from {
			drawSprite(dst, tile, x, GroundTop)
			continue
		}

		// 跨过边界的图块只画右半部分，保持内部像素和全局平铺位置一致。
		cut := int(math.Ceil(from - x))
		if cut >= b.Dx() {
			continue
		}
		src := tile.SubImage(image.Rect(b.Min.X+cut, b.Min.Y, b.Max.X, b.Max.Y)).(*ebiten.Image)
		drawSprite(dst, src, x+float64(cut), GroundTop)
	}
}
