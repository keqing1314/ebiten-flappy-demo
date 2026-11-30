package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// GroundKind 是地面的类型。
type GroundKind int

const (
	GroundNormal GroundKind = iota // 普通地面：接触不会掉血
	GroundLava                     // 熔岩地面：接触会掉血
)

// Ground 是铺满屏幕底部的地面。
//
// 地面由一张可无缝平铺的贴图横向重复绘制而成，始终覆盖整个画面宽度、不会出现缺口；
// offset 随世界卷动速度增长，让地面看起来在向左移动。
type Ground struct {
	offset float64
	kind   GroundKind
}

// Kind 返回当前地面类型。
func (g *Ground) Kind() GroundKind {
	return g.kind
}

// SetKind 切换地面类型（第一关普通地面，第二关熔岩地面）。
func (g *Ground) SetKind(kind GroundKind) {
	g.kind = kind
}

// Update 按世界卷动速度推进地面的滚动偏移。
func (g *Ground) Update(speed float64) {
	g.offset += speed
}

// Draw 从屏幕左边缘开始横向平铺贴图，直到铺满整个画面宽度。
func (g *Ground) Draw(dst, tile *ebiten.Image) {
	tileW := float64(tile.Bounds().Dx())
	if tileW <= 0 {
		return
	}

	// offset 可能越滚越大，取模后映射到 [-tileW, 0)，避免精度问题和突然跳变。
	start := -math.Mod(g.offset, tileW)
	for x := start; x < ScreenWidth; x += tileW {
		drawSprite(dst, tile, x, GroundTop)
	}
}
