package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// 本文件是「奔跑段」：没有管子，角色落在地面上奔跑，玩家用跳跃越过一排岩石。
//
// 奔跑段里空中不能再拍翅膀（见 scene_play.go 的输入处理），
// 所以角色会老老实实沿着地面跑；跳跃是唯一能离开地面的方式。
// 这一套和飞行段共用同一套卷动速度与受伤规则，只是障碍物换成了地面上的石块。

// RunSpec 描述一块地面障碍物。
type RunSpec struct {
	// Spacing 是与上一块的横向间距（像素）。
	// 第一块从屏幕右边缘直接生成，不使用这个值。
	Spacing float64
	// W、H 是障碍物的宽高（像素），0 表示使用默认值。
	W, H float64
}

// RunPattern 是一组按顺序生成的地面障碍物。
type RunPattern struct {
	Name    string
	Hazards []RunSpec
}

// Validate 检查一组地面障碍是否一定跳得过去。
func (p *RunPattern) Validate() error {
	for i, h := range p.Hazards {
		if h.W <= 0 || h.H <= 0 {
			return fmt.Errorf("%s[%d]: 障碍尺寸必须为正 (%.1f x %.1f)", p.Name, i, h.W, h.H)
		}
		if h.W > MaxRunHazardW || h.H > MaxRunHazardH {
			return fmt.Errorf("%s[%d]: %.0fx%.0f 超过可跳越上限 %.0fx%.0f",
				p.Name, i, h.W, h.H, MaxRunHazardW, MaxRunHazardH)
		}
		if i > 0 && h.Spacing < MinRunSpacing {
			return fmt.Errorf("%s[%d]: 间距 %.1f 小于下限 %.1f", p.Name, i, h.Spacing, MinRunSpacing)
		}
	}
	return nil
}

// RunHazard 是一块坐落在地面上的岩石障碍。
type RunHazard struct {
	X, Y   float64 // 左上角（Y 已经按地面高度算好）
	W, H   float64
	scored bool
}

// Rect 返回障碍物的碰撞盒。
func (h *RunHazard) Rect() Rect {
	return Rect{X: h.X, Y: h.Y, W: h.W, H: h.H}
}

// RunField 管理屏幕上所有地面障碍：排队生成、移动、计分、回收。
type RunField struct {
	items []*RunHazard
	queue []RunSpec
	score int
}

// CanQueue 报告导演现在能否再排一组障碍。
func (f *RunField) CanQueue() bool {
	return len(f.queue) == 0
}

// Queue 把一组障碍排进生成队列，repeats 是连续排几遍。
func (f *RunField) Queue(p RunPattern, repeats int) {
	if repeats < 1 {
		repeats = 1
	}
	if len(p.Hazards) == 0 {
		return
	}

	loop := p.Hazards[len(p.Hazards)-1].Spacing
	if loop <= 0 {
		loop = MinRunSpacing
	}

	for i := 0; i < repeats; i++ {
		for j, h := range p.Hazards {
			if i > 0 && j == 0 {
				h.Spacing = loop
			}
			f.queue = append(f.queue, h)
		}
	}
}

// Idle 报告这一拍是否已经播完：队列空了，而且最后一块障碍已经越过玩家。
func (f *RunField) Idle(playerX float64) bool {
	if len(f.queue) > 0 {
		return false
	}
	for _, h := range f.items {
		if h.X+h.W > playerX {
			return false
		}
	}
	return true
}

// Items 返回当前所有障碍（调用方不应修改内容），供绘制与调试使用。
func (f *RunField) Items() []*RunHazard {
	return f.items
}

// Score 返回已经越过的障碍数量。
func (f *RunField) Score() int {
	return f.score
}

// Clear 清空所有障碍与等待队列（检查点重开时用）。
func (f *RunField) Clear() {
	f.items = nil
	f.queue = nil
}

// Update 让障碍向左移动、计分、回收，并在间距允许时生成下一块。
func (f *RunField) Update(speed, playerX float64) {
	for _, h := range f.items {
		h.X -= speed
		if !h.scored && h.X+h.W <= playerX {
			h.scored = true
			f.score++
		}
	}

	alive := f.items[:0]
	for _, h := range f.items {
		if h.X+h.W > 0 {
			alive = append(alive, h)
		}
	}
	f.items = alive

	if len(f.queue) == 0 {
		return
	}
	spacing := f.queue[0].Spacing
	if spacing <= 0 {
		spacing = MinRunSpacing
	}
	if len(f.items) > 0 {
		last := f.items[len(f.items)-1]
		if last.X > ScreenWidth-spacing {
			return
		}
	}

	spec := f.queue[0]
	f.queue = f.queue[1:]
	f.spawn(spec)
}

// spawn 在屏幕右边缘生成一块障碍。
func (f *RunField) spawn(spec RunSpec) {
	w, h := spec.W, spec.H
	if w <= 0 {
		w = MaxRunHazardW
	}
	if h <= 0 {
		h = MaxRunHazardH
	}
	w = min(w, MaxRunHazardW)
	h = min(h, MaxRunHazardH)
	f.items = append(f.items, &RunHazard{
		X: ScreenWidth,
		Y: GroundTop - h,
		W: w,
		H: h,
	})
}

// Collides 判断给定矩形是否撞到了任意一块障碍。
func (f *RunField) Collides(body Rect) bool {
	for _, h := range f.items {
		if body.Intersects(h.Rect()) {
			return true
		}
	}
	return false
}

// 地面障碍物的配色：深色底 + 岩面 + 边缘高光，再压一小撮苔藓，和草地地面衔接。
var (
	runRockDark = color.RGBA{R: 0x3a, G: 0x2e, B: 0x24, A: 0xff}
	runRockMid  = color.RGBA{R: 0x6b, G: 0x56, B: 0x42, A: 0xff}
	runRockLite = color.RGBA{R: 0x92, G: 0x7a, B: 0x5d, A: 0xff}
	runMoss     = color.RGBA{R: 0x6f, G: 0xb8, B: 0x3c, A: 0xff}
)

// Draw 把一块岩石画在地面上：底座、岩面、顶部的小石峰与苔藓。
func (h *RunHazard) Draw(dst *ebiten.Image) {
	x, y := float32(h.X), float32(h.Y)
	w, ht := float32(h.W), float32(h.H)

	// 地面阴影。
	vector.FillRect(dst, x-2, float32(GroundTop-3), w+4, 3, color.RGBA{A: 0x55}, false)
	// 主体。
	vector.FillRect(dst, x, y+5, w, ht-5, runRockDark, false)
	vector.FillRect(dst, x+2, y+3, w-4, ht-6, runRockMid, false)
	// 顶部的小石峰。
	vector.FillRect(dst, x+w*0.22, y+1, w*0.34, 7, runRockMid, false)
	vector.FillRect(dst, x+w*0.32, y-3, w*0.18, 6, runRockLite, false)
	// 岩面高光与裂纹。
	vector.FillRect(dst, x+4, y+7, w*0.28, ht*0.22, runRockLite, false)
	vector.FillRect(dst, x+w*0.58, y+ht*0.42, 2, ht*0.32, runRockDark, false)
	// 苔藓让岩石和草地地面看起来是长在一起的。
	vector.FillRect(dst, x+w*0.24, y-4, w*0.3, 2, runMoss, false)
	vector.FillRect(dst, x+w*0.5, y-3, w*0.14, 1, runMoss, false)
}

// Draw 绘制屏幕上的所有障碍物。
func (f *RunField) Draw(dst *ebiten.Image) {
	for _, h := range f.items {
		h.Draw(dst)
	}
}
