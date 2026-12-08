package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// 本文件是第四幕的熔岩上涨。
//
// 熔岩不是「按固定速度一直涨」，而是向剧本设定的目标高度逼近（关键帧驱动）：
// 调关卡时只需要改几个数字，不会出现涨过头。
//
// 最重要的约束是 Safety Floor：熔岩绝不允许淹没「玩家还需要穿过」的缝隙，
// 所以每 tick 都会用 PipeField.NextGapBottom 算出一个下限。这样一来
// 「什么时候涨、能涨多高」都由局面自动决定，不需要人工校验每一拍。

// LavaRise 管理上涨中的熔岩面。
type LavaRise struct {
	top    float64 // 当前熔岩面（屏幕 y），越小越高
	target float64 // 剧本设定的目标高度
	speed  float64 // 逼近目标的速度（像素/tick）
	floor  float64 // 安全下限：熔岩不允许涨到这个值以上

	active bool
	warn   int // 喷发预警剩余 tick
	ticks  int // 已运行 tick，驱动闪边动画
}

// newLavaRise 创建熔岩，初始停在地面高度。
func newLavaRise() *LavaRise {
	return &LavaRise{
		top:    GroundTop,
		target: GroundTop,
		speed:  0.1,
		floor:  LavaRiseMinTop,
	}
}

// Active 报告熔岩是否已经开始工作。
func (l *LavaRise) Active() bool { return l != nil && l.active }

// Activate 让熔岩开始生效（第四幕开始时调用）。
func (l *LavaRise) Activate() {
	if l != nil {
		l.active = true
	}
}

// Reset 把熔岩放回指定高度并停止上涨（检查点重开时用）。
func (l *LavaRise) Reset(top float64) {
	if l == nil {
		return
	}
	l.top, l.target = top, top
	l.active = false
	l.warn = 0
	l.floor = LavaRiseMinTop
}

// Surface 返回当前熔岩面的 y。
func (l *LavaRise) Surface() float64 {
	if l == nil {
		return GroundTop
	}
	return l.top
}

// SetTarget 设定新的目标高度。要往上长时会先进入预警状态。
func (l *LavaRise) SetTarget(y, speed float64) {
	if l == nil {
		return
	}
	if speed <= 0 {
		speed = 0.1
	}
	// 快速上涨（喷发）才需要预警；缓慢渗涨不给提示，否则屏幕一直在闪。
	if y < l.top-0.01 && speed >= 0.2 {
		l.warn = LavaWarnTicks
	}
	l.target = y
	l.speed = speed
	l.active = true
}

// SetFloor 设置安全下限：熔岩面不会升到 y 以上。
func (l *LavaRise) SetFloor(y float64) {
	if l == nil {
		return
	}
	if y < LavaRiseMinTop {
		y = LavaRiseMinTop
	}
	l.floor = y
}

// Warning 报告是否处在「即将上涨」的预警期。
func (l *LavaRise) Warning() bool { return l != nil && l.active && l.warn > 0 }

// Update 推进一个 tick。
func (l *LavaRise) Update() {
	if l == nil || !l.active {
		return
	}
	l.ticks++

	if l.warn > 0 {
		l.warn--
		return
	}

	if l.top > l.target {
		l.top -= l.speed
		if l.top < l.target {
			l.top = l.target
		}
	}

	// 绝不淹没玩家还需要穿过的缝隙。
	if l.top < l.floor {
		l.top = l.floor
	}
}

// Draw 绘制熔岩体、表面结壳与火焰。
//
// flow 是「翻滚的熔岩汤」动画帧，和地面用的 ground_lava（冷却岩壳）不是同一套素材：
// 熔岩体平铺流动帧，地面则铺在屏幕底部。
func (l *LavaRise) Draw(dst *ebiten.Image, flow, flames []*ebiten.Image, offset float64) {
	if !l.Active() || l.top >= ScreenHeight {
		return
	}

	// 熔岩体：从熔岩面开始向下平铺流动帧，水平位置跟着世界一起卷动。
	if len(flow) > 0 {
		frame := flow[(l.ticks/LavaFlowFrameTicks)%len(flow)]
		b := frame.Bounds()
		w, h := float64(b.Dx()), float64(b.Dy())
		if w > 0 && h > 0 {
			startX := -math.Mod(offset, w)
			for y := l.top; y < ScreenHeight; y += h {
				for x := startX; x < ScreenWidth; x += w {
					drawSprite(dst, frame, x, y)
				}
			}
		}
	}

	// 表面：一条深色结壳 + 一条随熔岩流动起伏的亮边，避免直上直下的生硬切线。
	for x := 0.0; x < ScreenWidth; x += 4 {
		wave := math.Sin(x/37+float64(l.ticks)/6.5) * 1.6
		y := l.top + wave
		vector.FillRect(dst, float32(x), float32(y-2), 4, 2,
			color.RGBA{R: 0x2a, G: 0x16, B: 0x0e, A: 0xff}, false)
		vector.FillRect(dst, float32(x), float32(y), 4, 1,
			color.RGBA{R: 0xff, G: 0x9a, B: 0x3d, A: 0xff}, false)
	}

	// 预警：表面上方一条白热闪边，越接近喷发越亮。
	if l.Warning() {
		pulse := 0.35 + 0.4*math.Sin(float64(l.ticks)*0.9)
		if pulse < 0.15 {
			pulse = 0.15
		}
		vector.FillRect(dst, 0, float32(l.top-4), ScreenWidth, 1,
			color.RGBA{R: 0xff, G: 0xf0, B: 0xd0, A: uint8(255 * pulse)}, false)
	}

	drawFlamesAt(dst, flames, l.top, 0, offset, l.ticks)
}
