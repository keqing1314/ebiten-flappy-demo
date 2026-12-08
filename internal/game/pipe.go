package game

import (
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
)

// Pipe 是一根管子。虽然看起来是两段，但逻辑上它是一根「中间挖了个洞」的直管：
//
//	上半根占据 y ∈ [0, GapY]
//	下半根占据 y ∈ [GapY+GapSize, ScreenHeight]
//
// 碰撞盒直接用矩形，而不是贴图的逐像素轮廓——像素级碰撞又慢又容易被美术细节坑到，
// 用略小于贴图的矩形手感反而更好。
//
// 第三幕的石钟乳会上下摇摆：GapY 每 tick 由 baseGapY 加正弦偏移算出来，
// 碰撞和绘制都用实时值，所以摇摆的管子是真的会动的障碍物。
type Pipe struct {
	X    float64 // 管子左边缘的 x 坐标
	GapY float64 // 空隙上边缘的 y 坐标（摇摆时是实时值）
	// GapSize 是空隙高度。模式可以自定义（窄缝/宽缝），0 表示默认 PipeGapHeight。
	GapSize float64
	// baseGapY 是摇摆的基准位置，GapY = baseGapY + WaveAmp*sin(WavePhase)。
	baseGapY  float64
	WaveAmp   float64
	WaveLen   float64 // 摇摆周期，单位：像素
	WavePhase float64

	scored bool  // 是否已经为这根管子加过分，保证一根管子只加一次
	item   *Item // 空隙中心可能挂着一个道具，nil 表示没有
}

// gap 返回实际使用的空隙高度。
// 旧代码/测试里构造的管子只填了 GapY，此时退回到默认高度。
func (p *Pipe) gap() float64 {
	if p.GapSize > 0 {
		return p.GapSize
	}
	return PipeGapHeight
}

// UpdateWave 推进一个 tick 的摇摆。
// 相位按「移动了多少像素」推进，所以周期用像素表示时，速度变化不会改变摇摆的空间形状。
func (p *Pipe) UpdateWave(speed float64) {
	if p.WaveAmp == 0 || p.WaveLen <= 0 {
		return
	}
	p.WavePhase += 2 * math.Pi * speed / p.WaveLen
	p.GapY = p.baseGapY + p.WaveAmp*math.Sin(p.WavePhase)
}

// Item 返回管子上挂着的道具，没有时返回 nil。
func (p *Pipe) Item() *Item {
	return p.item
}

// TopRect 返回上半根管子的碰撞盒。
func (p *Pipe) TopRect() Rect {
	return Rect{X: p.X, Y: 0, W: PipeWidth, H: p.GapY}
}

// BottomRect 返回下半根管子的碰撞盒。
func (p *Pipe) BottomRect() Rect {
	y := p.GapY + p.gap()
	return Rect{X: p.X, Y: y, W: PipeWidth, H: ScreenHeight - y}
}

// Draw 绘制上下两段管子。
//
// 贴图 wall.png 高 361px，比屏幕还高一点，所以贴在屏幕外侧多出来的部分会被自动裁掉，
// 效果就是一根从屏幕边缘伸出来的通顶管子。
func (p *Pipe) Draw(dst, wall *ebiten.Image) {
	h := float64(wall.Bounds().Dy())

	// 上半根：贴图的【下边缘】要对齐空隙上边缘，所以从 GapY 往上偏移一个贴图高度。
	drawSprite(dst, wall, p.X, p.GapY-h)

	// 下半根：贴图的【上边缘】对齐空隙下边缘。
	drawSprite(dst, wall, p.X, p.GapY+p.gap())
}

// DrawCave 绘制熔岩洞里的石钟乳和石笋。
//
// 两段都用同一张石钟乳贴图：上半截从洞顶垂下，尖端落在空隙上边缘；
// 下半截垂直翻转后从熔岩里立起，尖端朝上对齐空隙下边缘。
// 贴图会纵向拉伸到刚好铺满「洞顶/熔岩面 → 空隙边缘」的整段距离，
// 所以空隙多高都不会在洞顶处露出缝隙。
func (p *Pipe) DrawCave(dst, spike *ebiten.Image) {
	if p.GapY > 0 {
		drawCaveSpike(dst, spike, p.X, 0, p.GapY, false)
	}

	bottomY := p.GapY + p.gap()
	if h := ScreenHeight - bottomY; h > 0 {
		drawCaveSpike(dst, spike, p.X, bottomY, h, true)
	}
}

// drawCaveSpike 在 (x, y) 开始、长度为 h 的区间里画一根石钟乳（flip 时是石笋）。
// 水平方向以 PipeWidth 的碰撞盒为中心，贴图比碰撞盒宽的部分会自然外扩，看起来更立体。
func drawCaveSpike(dst, spike *ebiten.Image, x, y, h float64, flip bool) {
	b := spike.Bounds()
	if h <= 0 || b.Dy() <= 0 {
		return
	}

	left := x + (PipeWidth-float64(b.Dx()))/2
	scaleY := h / float64(b.Dy())
	op := &ebiten.DrawImageOptions{}
	if flip {
		op.GeoM.Scale(1, -scaleY)
		op.GeoM.Translate(left, y+h)
	} else {
		op.GeoM.Scale(1, scaleY)
		op.GeoM.Translate(left, y)
	}
	dst.DrawImage(spike, op)
}

// itemPicker 决定一根新管子是否携带道具，speed 是生成时的卷动速度。
// 返回 false 表示这根管子没有道具。
//
// 道具规则要参考血条、角色大小等场景状态，所以由场景提供这个回调，
// 管子区域本身不需要知道这些细节。
type itemPicker func(speed float64) (ItemKind, bool)

// PipeField 负责管理屏幕上所有管子：生成、移动、计分、回收。
type PipeField struct {
	pipes      []*Pipe
	ticks      int        // 已经存活了多少个 tick，用来计算随存活时间提升的卷动速度
	difficulty Difficulty // 决定卷动速度曲线
	slowOffset float64    // 减速道具累计带来的减速量
	rng        *rand.Rand
	score      int
	lastCenter float64 // 上一根管子空隙中心的高度，用来限制变化幅度

	// spawnItem 决定新管子要不要带道具；为 nil 时不生成道具（单元测试里通常为 nil）。
	spawnItem itemPicker
	// spawnRubble 在管子生成时顺带投放飞石；为 nil 时不生成。
	spawnRubble func(r Rubble)

	// spawnPaused 为 true 时暂停生成新的障碍物。
	// 进入熔岩洞的过渡期会打开它，让洞口区域保持干净。
	spawnPaused bool

	// autoSpawn 为 true 时按随机模式持续生成（NewPipeField 默认开启）。
	// 关卡剧本接管后改为按 queue 排队生成，此时自动生成会被关掉。
	autoSpawn bool
	// queue 是导演排入、等待按间距生成的管子。
	queue []PipeSpec
	// tuning 是当前难度的模式缩放。
	tuning Tuning
	// submergedY 是熔岩面：低于它的管子下半段不参与碰撞（0 表示没有熔岩）。
	submergedY float64
}

// newPipeField 创建一片空的管子区域，不生成任何管子。
// 关卡剧本接管时用它，由导演决定第一根管子长什么样。
func newPipeField(seed uint64, difficulty Difficulty) *PipeField {
	return &PipeField{
		rng:        rand.New(rand.NewPCG(seed, seed>>1)),
		lastCenter: (minGapCenter + maxGapCenter) / 2,
		difficulty: difficulty,
	}
}

// NewPipeField 创建一片随机生成的管子区域，并立刻生成第一根。
//
// seed 用于初始化随机数发生器：固定 seed 就能复现同一串管子，
// 这让单元测试和「回放 bug」都变得可行。实际游戏里传入当前时间即可。
// difficulty 决定卷动速度随存活时间变化的曲线。
func NewPipeField(seed uint64, difficulty Difficulty) *PipeField {
	f := newPipeField(seed, difficulty)
	f.autoSpawn = true
	f.spawn()
	return f
}

// SetSpawning 开启或关闭新的障碍物生成。
// 关闭期间不会排出新的管子；重新开启后，只要间距满足就会立刻补上，
// 因此「暂停 → 恢复」不会额外多出一段空档。
func (f *PipeField) SetSpawning(on bool) {
	f.spawnPaused = !on
}

// SetSubmergedY 设置熔岩面。低于它的那部分管身不参与碰撞，
// 否则玩家会被「已经被熔岩埋掉、看不见」的管子撞死。
func (f *PipeField) SetSubmergedY(y float64) {
	f.submergedY = y
}

// AnyAhead 报告是否还有管子的右边缘没有越过 x。
// 导演用它判断「上一拍的管子是否全部通过角色」——奔跑段开始前必须清场，
// 否则玩家会在不能拍翅膀的状态下被迫穿过最后一根管子。
func (f *PipeField) AnyAhead(x float64) bool {
	for _, p := range f.pipes {
		if p.X+PipeWidth >= x {
			return true
		}
	}
	return false
}

// NextGapBottom 返回「玩家右侧所有管子里最低的那个空隙下边缘」。
// 没有管子时返回 ScreenHeight。熔岩用它算安全下限，确保永远不会堵死还需要穿的洞。
func (f *PipeField) NextGapBottom(aheadX float64) float64 {
	best := float64(ScreenHeight)
	for _, p := range f.pipes {
		if p.X+PipeWidth <= aheadX {
			continue
		}
		if bottom := p.GapY + p.gap(); bottom < best {
			best = bottom
		}
	}
	return best
}

// TrimFrom 移除左边缘已经到达 minX 及其右侧的所有障碍物（连同挂在上面的道具）。
// 进入熔岩洞的过渡期用它清空洞口区域，让玩家先看清洞口，再开始新的挑战。
func (f *PipeField) TrimFrom(minX float64) {
	alive := f.pipes[:0]
	for _, p := range f.pipes {
		if p.X >= minX {
			continue
		}
		alive = append(alive, p)
	}
	f.pipes = alive
}

// Score 返回当前得分（成功穿过的管子数量）。
func (f *PipeField) Score() int {
	return f.score
}

// Pipes 返回当前所有管子，供绘制与调试使用（调用方不应该修改切片内容）。
func (f *PipeField) Pipes() []*Pipe {
	return f.pipes
}

// Speed 返回当前的卷动速度（像素/tick）：
// 难度曲线减去道具带来的减速，且不会低于 ScrollSpeedFloor。
func (f *PipeField) Speed() float64 {
	speed := f.difficulty.SpeedAt(f.ticks) - f.slowOffset
	if speed < ScrollSpeedFloor {
		return ScrollSpeedFloor
	}
	return speed
}

// SlowDown 永久降低卷动速度（减速道具的效果），不会低于 ScrollSpeedFloor。
func (f *PipeField) SlowDown(amount float64) {
	f.slowOffset += amount
}

// Update 推进一个 tick：移动（速度随存活时间提升）→ 计分 → 回收 → 生成。
// playerX 是角色左边缘的 x 坐标，用来判断管子是否已经被甩到身后。
func (f *PipeField) Update(playerX float64) {
	f.ticks++
	speed := f.Speed()

	for _, p := range f.pipes {
		p.X -= speed
		p.UpdateWave(speed)
		if p.item != nil {
			// 道具跟着管子走，始终停在空隙中心（摇摆的管子也会带着道具上下动）。
			p.item.X -= speed
			p.item.Y = p.GapY + (p.gap()-ItemSize)/2
		}

		// 管子整体越过角色左边缘，说明玩家成功穿过，记 1 分（每根只记一次）。
		if !p.scored && p.X+PipeWidth < playerX {
			p.scored = true
			f.score++
		}
	}

	// 回收移出屏幕左侧的管子，否则切片会随游戏时长无限增长。
	// 这里复用底层数组（pipes[:0]），避免每次 Update 都分配新内存。
	alive := f.pipes[:0]
	for _, p := range f.pipes {
		// 道具比管子宽，所以管子出屏后还要等道具也完全移出屏幕才能回收，
		// 否则道具会在屏幕边缘突然消失。
		itemVisible := p.item != nil && p.item.X+ItemSize > 0
		if p.X+PipeWidth > 0 || itemVisible {
			alive = append(alive, p)
		}
	}
	f.pipes = alive

	f.updateSpawn()
}

// updateSpawn 决定这一 tick 要不要排出下一根管子。
// 导演排入的模式优先，其次是随机模式。
func (f *PipeField) updateSpawn() {
	if f.spawnPaused {
		return
	}
	if len(f.queue) > 0 {
		if f.canSpawnQueued() {
			spec := f.queue[0]
			f.queue = f.queue[1:]
			if len(f.queue) == 0 {
				f.queue = nil
			}
			f.spawnSpec(spec)
		}
		return
	}
	if f.autoSpawn && f.CanSpawn() {
		f.spawn()
	}
}

// CanSpawn 报告随机模式的间距是否已经放开，可以生成下一根管子。
func (f *PipeField) CanSpawn() bool {
	if len(f.pipes) == 0 {
		return true
	}
	return f.pipes[len(f.pipes)-1].X <= ScreenWidth-RandomPipeSpacing
}

// CanQueue 报告导演现在能否再排一组模式。
// 同一时间只排一组：这样「这一拍播完没有」用 Idle 就能判断。
func (f *PipeField) CanQueue() bool {
	return len(f.queue) == 0
}

// Idle 报告这一拍是否已经播完：队列空了，而且最后一根管子已经进入屏幕、
// 右边缘留出了 BreatheClearance 的空窗。
func (f *PipeField) Idle() bool {
	if len(f.queue) > 0 {
		return false
	}
	if len(f.pipes) == 0 {
		return true
	}
	return f.pipes[len(f.pipes)-1].X <= ScreenWidth-BreatheClearance
}

// Queue 把一组模式排进生成队列，repeats 是连续排几遍。
//
// 第一遍的第一根用 Pattern.Lead 作为与上一拍的间隔（刚好接上呼吸空窗）；
// 后续几遍的首尾间距沿用模式自身的最后一根，看起来像同一串节奏在继续。
// 排入模式后自动生成会被关掉，避免随机管子插进手写关卡里。
func (f *PipeField) Queue(p Pattern, t Tuning, repeats int) {
	if repeats < 1 {
		repeats = 1
	}
	specs := p.specs(t)
	if len(specs) == 0 {
		return
	}

	loopSpacing := specs[len(specs)-1].Spacing
	if loopSpacing <= 0 {
		loopSpacing = BreatheClearance
	}

	f.tuning = t
	f.autoSpawn = false
	for i := 0; i < repeats; i++ {
		batch := make([]PipeSpec, len(specs))
		copy(batch, specs)
		if i > 0 {
			batch[0].Spacing = loopSpacing
		}
		f.queue = append(f.queue, batch...)
	}
}

// canSpawnQueued 报告队列里下一根管子的间距是否已经满足。
func (f *PipeField) canSpawnQueued() bool {
	if len(f.queue) == 0 {
		return false
	}
	if len(f.pipes) == 0 {
		return true
	}
	spacing := f.queue[0].Spacing
	if spacing <= 0 {
		spacing = RandomPipeSpacing
	}
	return f.pipes[len(f.pipes)-1].X <= ScreenWidth-spacing
}

// CollectItems 拾取与 body 相交的所有道具，返回它们的种类。
// 被拾取的道具会立刻从管子上移除，同一帧不会重复触发。
func (f *PipeField) CollectItems(body Rect) []ItemKind {
	var kinds []ItemKind
	for _, p := range f.pipes {
		if p.item == nil {
			continue
		}
		if body.Intersects(p.item.Rect()) {
			kinds = append(kinds, p.item.Kind)
			p.item = nil
		}
	}
	return kinds
}

// Collides 判断给定矩形是否撞到了任意一根管子。
// 被熔岩淹没的那部分管身不参与判定。
func (f *PipeField) Collides(r Rect) bool {
	for _, p := range f.pipes {
		if r.Intersects(p.TopRect()) {
			return true
		}

		bottom := p.BottomRect()
		if f.submergedY > 0 {
			if bottom.Y >= f.submergedY {
				continue
			}
			bottom.H = f.submergedY - bottom.Y
		}
		if bottom.H > 0 && r.Intersects(bottom) {
			return true
		}
	}
	return false
}

// spawn 按随机模式生成一根管子：空隙中心随机游走，但受 MaxGapDelta 约束，
// 保证难度是「跳一跳够得着」的。只有单元测试和随机模式会用到它。
func (f *PipeField) spawn() {
	center := minGapCenter + f.rng.Float64()*(maxGapCenter-minGapCenter)

	// 先把高度差夹在 [lastCenter-MaxGapDelta, lastCenter+MaxGapDelta]，
	// 再夹回合法范围（上一步可能把它推出边界）。
	center = math.Min(math.Max(center, f.lastCenter-MaxGapDelta), f.lastCenter+MaxGapDelta)
	center = math.Min(math.Max(center, minGapCenter), maxGapCenter)

	f.spawnSpec(PipeSpec{Spacing: RandomPipeSpacing, Center: center})
}

// spawnSpec 在屏幕右边缘生成一根由模式描述的管子，并顺带投放它携带的飞石。
func (f *PipeField) spawnSpec(spec PipeSpec) {
	gap := spec.Gap
	if gap <= 0 {
		gap = PipeGapHeight
	}

	// 模式经过校验，正常不会越界；这里再夹一次，防止调参时手滑。
	lo, hi := gapRange(gap)
	center := math.Min(math.Max(spec.Center, lo), hi)
	f.lastCenter = center

	p := &Pipe{
		X:        ScreenWidth,
		GapSize:  gap,
		baseGapY: center - gap/2,
		GapY:     center - gap/2,
		WaveAmp:  spec.WaveAmp,
		WaveLen:  spec.WaveLen,
	}

	// 道具随机放在空隙中心：水平居中在管子上，垂直居中在空隙里。
	if f.spawnItem != nil {
		if kind, ok := f.spawnItem(f.Speed()); ok {
			p.item = &Item{
				X:    p.X + (PipeWidth-ItemSize)/2,
				Y:    center - ItemSize/2,
				Kind: kind,
			}
		}
	}

	for _, r := range spec.Rubble {
		if f.spawnRubble != nil {
			f.spawnRubble(Rubble{
				X: ScreenWidth - r.OffsetPx,
				Y: r.Y,
				W: RubbleW,
				H: RubbleH,
			})
		}
	}

	f.pipes = append(f.pipes, p)
}
