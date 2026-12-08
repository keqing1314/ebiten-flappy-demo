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
	ticks     int     // 已经运行了多少 tick，用来驱动火焰动画
}

// SetKind 设置当前关卡的地面类型。第一次切换到熔岩地面时，
// 熔岩区域从屏幕右边缘出现，随后由 Update 随地面一起向左滚动。
func (g *Ground) SetKind(kind GroundKind) {
	if kind == GroundLava && !g.lavaOn {
		g.lavaOn = true
		g.lavaStart = ScreenWidth
	}
}

// JumpToKind 直接切换到某种地面，跳过滑入动画。
// 检查点重开、或者需要让玩家立刻站位到熔岩地面时使用。
func (g *Ground) JumpToKind(kind GroundKind) {
	g.lavaOn = kind == GroundLava
	g.lavaStart = 0
}

// KindAt 返回屏幕 x 处的地面类型。
func (g *Ground) KindAt(x float64) GroundKind {
	if g.lavaOn && x >= g.lavaStart {
		return GroundLava
	}
	return GroundNormal
}

// HasLava 报告是否已经进入熔岩关。
func (g *Ground) HasLava() bool {
	return g.lavaOn
}

// LavaStart 返回熔岩区域当前的左边界（屏幕坐标）。
func (g *Ground) LavaStart() float64 {
	return g.lavaStart
}

// Transitioning 报告是否正处在「第一关 → 熔岩洞」的过渡期。
// 这段时间洞口还露在画面里，洞口区域不应该出现障碍物。
func (g *Ground) Transitioning() bool {
	return g.lavaOn && g.lavaStart > 0
}

// Offset 返回地面已经滚动的距离，云朵等背景层用它做视差滚动。
func (g *Ground) Offset() float64 {
	return g.offset
}

// Update 按世界卷动速度推进地面偏移，让熔岩边界和地面同速左移。
func (g *Ground) Update(speed float64) {
	g.offset += speed
	g.ticks++
	if g.lavaOn {
		g.lavaStart -= speed
	}
}

// Draw 绘制地面。普通地面铺满整个宽度；如果熔岩区域已经进入画面，
// 再从熔岩边界向右覆盖一层熔岩贴图，并在交界处放上焦黑过渡带。
func (g *Ground) Draw(dst, normal, lava, edge *ebiten.Image, flames []*ebiten.Image) {
	switch {
	case !g.lavaOn || g.lavaStart >= ScreenWidth:
		drawGroundTiles(dst, normal, g.offset)
	case g.lavaStart <= 0:
		drawGroundTiles(dst, lava, g.offset)
	default:
		drawGroundTiles(dst, normal, g.offset)
		drawGroundTilesFrom(dst, lava, g.offset, g.lavaStart)
		if edge != nil {
			edgeW := float64(edge.Bounds().Dx())
			drawSprite(dst, edge, g.lavaStart-edgeW, GroundTop)
		}
	}

	g.drawFlames(dst, flames)
}

// DrawCaveBackground 把洞窟背景只绘制在熔岩区域，和熔岩地面共用同一条边界。
// 随着边界向左滚动，天空会被洞窟逐渐遮住，直到整个画面都变成熔岩洞。
//
// 洞窟贴图本身是整块不透明的：滑入时用「按横条切分、每条错开一点」的方式画，
// 让左边缘呈起伏的岩石轮廓；完全进入洞穴后（from <= 0）一次性整块绘制，
// 洞口衔接的痕迹也就随之消失，不会在画面里留下任何接缝。
func (g *Ground) DrawCaveBackground(dst, cave *ebiten.Image) {
	if !g.lavaOn {
		return
	}

	from := g.lavaStart
	if from >= ScreenWidth {
		return
	}
	if from <= 0 {
		dst.DrawImage(cave, nil)
		return
	}

	// 洞口左侧压暗天空，避免明亮的天空和深色洞穴之间出现生硬的竖线。
	// 阴影的右端对齐洞口轮廓中最靠右的一档，否则洞窟和阴影之间会漏出一条
	// 没被压暗的天空，看上去就像洞口附近换了一种蓝色。
	const shadowWidth = 48
	for i := 0; i < shadowWidth; i++ {
		x := from + caveEdgeMax - float64(i)
		if x < 0 {
			break
		}
		t := 1 - float64(i)/shadowWidth
		vector.FillRect(dst, float32(x), 0, 1, float32(GroundTop),
			color.RGBA{A: uint8(78 * t * t)}, false)
	}

	// 分横条绘制，每条按正弦错开，形成起伏的洞口轮廓。
	b := cave.Bounds()
	for y := 0; y < b.Dy(); y += caveBandH {
		y1 := min(y+caveBandH, b.Dy())
		src := cave.SubImage(image.Rect(b.Min.X, b.Min.Y+y, b.Max.X, b.Min.Y+y1)).(*ebiten.Image)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(from+mouthEdgeAt(y), float64(y))
		dst.DrawImage(src, op)
	}
}

const (
	caveBandH   = 8    // 洞口轮廓的横条高度：越小越平滑，8px 的台阶正好是像素风的尺度
	caveEdgeMax = 23.0 // mouthEdgeAt 的最大值，阴影右端按它对齐
)

// mouthEdgeAt 返回洞口轮廓在 y 处的横向错位量。
// 横条错位和阴影对齐共用这个函数，两者不会脱节而在洞口漏出一线天空。
func mouthEdgeAt(y int) float64 {
	return 12 + 7*math.Sin(float64(y)/38.0+0.4) + 4*math.Sin(float64(y)/13.0+1.9)
}

// drawFlames 在熔岩区域上方绘制跳动的火苗。
// 火苗位置按地面 offset 对齐，因此会跟着地面一起滚动；帧索引由 ticks 和火苗序号共同决定，
// 相邻火苗的动画错开，看起来更像是随机跳动。
func (g *Ground) drawFlames(dst *ebiten.Image, frames []*ebiten.Image) {
	if !g.lavaOn || len(frames) == 0 {
		return
	}
	drawFlamesAt(dst, frames, GroundTop, math.Max(g.lavaStart, 0), g.offset, g.ticks)
}

// drawFlamesAt 在 surfaceY 处铺一排跳动的火苗，只绘制中心在 fromX 右侧的部分。
// 地面和上涨的熔岩共用这套绘制，区别只是表面高度不同。
func drawFlamesAt(dst *ebiten.Image, frames []*ebiten.Image, surfaceY, fromX, offset float64, ticks int) {
	if len(frames) == 0 {
		return
	}

	start := -math.Mod(offset, FlameSpacing)
	for i, x := 0, start; x < ScreenWidth; x, i = x+FlameSpacing, i+1 {
		frame := frames[(ticks/FlameFrameTicks+i)%len(frames)]
		b := frame.Bounds()
		w, h := float64(b.Dx()), float64(b.Dy())
		if x+w/2 < fromX {
			continue
		}

		// 上下轻微浮动，让火苗有「跳动」的感觉。
		bob := math.Sin(float64(ticks)/9+float64(i)*1.3) * 1.5
		drawSprite(dst, frame, x, surfaceY-h+2+bob)
	}
}

// drawGroundTiles 把 tile 从屏幕左边缘开始平铺在屏幕底部，图案与全局 offset 对齐。
func drawGroundTiles(dst, tile *ebiten.Image, offset float64) {
	drawGroundTilesAt(dst, tile, GroundTop, offset)
}

// drawGroundTilesAt 把 tile 从左边缘平铺一整行，y 是这一行的顶部。
// 上涨的熔岩需要从任意高度开始平铺，所以把它单独抽出来。
func drawGroundTilesAt(dst, tile *ebiten.Image, y, offset float64) {
	b := tile.Bounds()
	tileW := float64(b.Dx())
	if tileW <= 0 {
		return
	}

	start := -math.Mod(offset, tileW)
	for x := start; x < ScreenWidth; x += tileW {
		drawSprite(dst, tile, x, y)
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
