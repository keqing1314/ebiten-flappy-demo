package game

import (
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// ember 是熔岩洞背景里向上飘的余烬粒子。
// 位置只由 baseX、y 和摆动相位决定，死亡后由 spawn 重新初始化，整个运行期不分配内存。
type ember struct {
	baseX     float64 // 摆动中心的 x，spawn 时随机
	x, y      float64 // 当前绘制位置
	rise      float64 // 上升速度（像素/tick）
	swayAmp   float64 // 左右摆动幅度
	swayPhase float64 // 当前摆动相位
	swaySpeed float64 // 相位推进速度（弧度/tick）
	size      float64 // 核心方块边长（1 或 2 像素）
	life      float64 // 剩余寿命（tick）
	maxLife   float64 // 总寿命，用于计算淡入淡出
	active    bool
}

// Embers 管理熔岩洞的余烬粒子。
//
// 粒子始终在整块画面上模拟，但只绘制在洞口右侧的熔岩区域里：
// 这样洞穴从右侧滑入时，余烬会随着岩壁一起逐渐露出来，而不是突然整屏出现。
type Embers struct {
	parts    []ember
	rng      *rand.Rand
	drawFrom float64 // 只绘制 x >= drawFrom 的粒子
	visible  bool
	surface  float64 // 熔岩表面高度：余烬从这里升起（第四幕会随熔岩上涨）
}

// NewEmbers 创建一组固定数量的余烬，并让它们一开始就散布在画面各处。
func NewEmbers(seed uint64) *Embers {
	e := &Embers{
		parts:   make([]ember, EmberCount),
		rng:     rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)),
		surface: GroundTop,
	}
	for i := range e.parts {
		e.spawn(&e.parts[i], true)
	}
	return e
}

// SetSurface 设置余烬升起的高度（熔岩上涨时由场景每 tick 更新）。
func (e *Embers) SetSurface(y float64) {
	if y > 0 && y < ScreenHeight {
		e.surface = y
	}
}

// surfaceY 返回当前使用的熔岩表面高度。
func (e *Embers) surfaceY() float64 {
	if e.surface <= 0 {
		return GroundTop
	}
	return e.surface
}

// Update 推进粒子，并按当前熔岩边界决定哪些粒子可见。
// 第一关（lavaOn 为 false）粒子仍在后台飘动，但不绘制，进入熔岩洞时可以立刻接上。
func (e *Embers) Update(lavaFrom float64, lavaOn bool) {
	e.visible = lavaOn && lavaFrom < ScreenWidth
	if lavaFrom <= 0 {
		e.drawFrom = 0
	} else {
		e.drawFrom = lavaFrom + caveEdgeMax
	}

	for i := range e.parts {
		p := &e.parts[i]
		p.life--
		p.y -= p.rise
		p.swayPhase += p.swaySpeed
		p.x = p.baseX + math.Sin(p.swayPhase)*p.swayAmp
		p.x = math.Min(math.Max(p.x, 0), ScreenWidth-1)

		if p.life <= 0 || p.y <= 0 {
			e.spawn(p, false)
		}
	}
}

// spawn 让粒子从熔岩表面重新升起。scattered 为 true 时用于初始化，
// 把粒子随机撒在整个画面上并错开寿命，避免开场时所有余烬同步闪动。
func (e *Embers) spawn(p *ember, scattered bool) {
	p.baseX = e.rng.Float64() * ScreenWidth
	p.y = e.surfaceY() - e.rng.Float64()*8
	p.rise = EmberRiseMin + e.rng.Float64()*(EmberRiseMax-EmberRiseMin)
	p.swayAmp = 1 + e.rng.Float64()*EmberSway
	p.swayPhase = e.rng.Float64() * 2 * math.Pi
	p.swaySpeed = 0.02 + e.rng.Float64()*0.04
	p.size = 1
	if e.rng.Float64() < 0.45 {
		p.size = 2
	}
	p.maxLife = float64(EmberLifeMin) + e.rng.Float64()*float64(EmberLifeMax-EmberLifeMin)
	p.life = p.maxLife
	if scattered {
		p.y = e.rng.Float64() * e.surfaceY()
		p.life = p.maxLife * (0.15 + 0.85*e.rng.Float64())
	}
	p.x = p.baseX
	p.active = true
}

// Draw 画出发光的余烬：外层是低透明度的暖色微光，内层是明亮的火星。
func (e *Embers) Draw(dst *ebiten.Image) {
	if !e.visible {
		return
	}

	for i := range e.parts {
		p := &e.parts[i]
		if !p.active || p.x < e.drawFrom {
			continue
		}

		// 寿命两端淡入淡出，中间的余烬保持最亮。
		t := p.life / p.maxLife
		alpha := math.Min(1, 5*math.Min(t, 1-t))
		if alpha <= 0 {
			continue
		}

		glow := color.RGBA{R: 0xff, G: 0x6a, B: 0x24, A: uint8(52 * alpha)}
		core := color.RGBA{R: 0xff, G: 0xe2, B: 0xa0, A: uint8(245 * alpha)}
		trail := color.RGBA{R: 0xff, G: 0x96, B: 0x46, A: uint8(90 * alpha)}
		glowSize := float32(p.size * 3)
		vector.FillRect(dst,
			float32(p.x)-glowSize/2, float32(p.y)-glowSize/2,
			glowSize, glowSize, glow, false)
		vector.FillRect(dst, float32(p.x), float32(p.y), float32(p.size), float32(p.size), core, false)
		// 向下的短拖尾，强调余烬正在向上飘。
		vector.FillRect(dst, float32(p.x), float32(p.y+p.size), 1, 3, trail, false)
	}
}

// visibleCount 返回当前落在熔岩区域内、会被绘制的粒子数量（单元测试用）。
func (e *Embers) visibleCount() int {
	if !e.visible {
		return 0
	}
	n := 0
	for i := range e.parts {
		if e.parts[i].active && e.parts[i].x >= e.drawFrom {
			n++
		}
	}
	return n
}

// dust 是奔跑、落地时扬起的短命尘土。
type dust struct {
	x, y          float64
	vx, vy        float64
	life, maxLife float64
	size          float64
}

// DustField 管理一小团尘土粒子。它只是画面反馈，不参与任何碰撞。
type DustField struct {
	parts []dust
}

// Spawn 在 (x, y) 附近扬起 n 粒尘土。
// 尘土整体向左飘，和不断向左卷动的世界保持一致的观感。
func (d *DustField) Spawn(x, y float64, n int) {
	for i := 0; i < n; i++ {
		life := 16 + rand.Float64()*14
		d.parts = append(d.parts, dust{
			x:       x + (rand.Float64()-0.5)*10,
			y:       y + (rand.Float64()-0.5)*4,
			vx:      -0.6 - rand.Float64()*1.5,
			vy:      -0.2 - rand.Float64()*0.8,
			life:    life,
			maxLife: life,
			size:    1 + rand.Float64(),
		})
	}
}

// Update 推进粒子并回收寿命耗尽的那些。
func (d *DustField) Update() {
	alive := d.parts[:0]
	for _, p := range d.parts {
		p.life--
		if p.life <= 0 {
			continue
		}
		p.x += p.vx
		p.y += p.vy
		alive = append(alive, p)
	}
	d.parts = alive
}

// Draw 把尘土画成逐渐淡出的浅棕色小方块。
func (d *DustField) Draw(dst *ebiten.Image) {
	for _, p := range d.parts {
		t := p.life / p.maxLife
		if t <= 0 {
			continue
		}
		clr := color.RGBA{R: 0xc9, G: 0xb2, B: 0x8c, A: uint8(120 * t)}
		vector.FillRect(dst, float32(p.x), float32(p.y), float32(p.size), float32(p.size), clr, false)
	}
}
