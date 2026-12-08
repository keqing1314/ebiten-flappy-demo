package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Player 是玩家控制的菲比。
//
// 它用的是最经典的「速度 + 加速度」积分模型：
//   - 拍翅膀：直接给 VelY 赋一个向上的初速度（相当于施加一次冲量）；
//   - 每个 tick：VelY 先加上重力，再让 Y 加上 VelY。
//
// 这种写法比「直接修改位置」自然得多，是所有 2D 平台跳跃/飞行游戏的基础。
//
// 坐标 (X, Y) 是角色碰撞盒的左上角。
type Player struct {
	X, Y  float64
	W, H  float64 // 贴图原始尺寸；碰撞盒与绘制都会再乘上 Scale
	Scale float64 // 缩放比例，1 是原始大小（缩小道具会把它调小）
	VelY  float64 // 竖直速度，单位：像素/tick，向下为正

	// Grounded 表示这一 tick 角色是否踩在地面上。
	// 每个 tick 由 Update 先清空，再由场景在落地判定时置位，
	// 画面据此决定播放奔跑动画还是飞行姿态。
	Grounded bool

	shrinkTicks int // 缩小效果还剩多少 tick，0 表示没有缩小
}

// NewPlayer 在屏幕左侧、垂直居中的位置创建一个静止的角色。
// 尺寸取自贴图本身（每帧都是 77x75），这样换素材时不需要改代码。
func NewPlayer(w, h float64) *Player {
	return &Player{
		X:     PlayerX,
		Y:     (ScreenHeight - h) / 2,
		W:     w,
		H:     h,
		Scale: 1,
	}
}

// Shrink 让角色缩小，并在 ticks 个 tick 后自动恢复原尺寸（缩小道具的效果）。
// 缩小时再捡到缩小道具会刷新持续时间。
func (p *Player) Shrink(ticks int) {
	p.SetScale(ItemShrinkScale)
	p.shrinkTicks = ticks
}

// SetScale 设置缩放比例，不会小于 PlayerMinScale，
// 否则角色会小到几乎撞不到管子，游戏就没难度了。
//
// 缩放时保持角色中心不动，否则体型突然变化会让角色看起来「跳」了一下。
func (p *Player) SetScale(scale float64) {
	newScale := math.Max(scale, PlayerMinScale)
	cx := p.X + p.W*p.Scale/2
	cy := p.Y + p.H*p.Scale/2
	p.Scale = newScale
	p.X = cx - p.W*p.Scale/2
	p.Y = cy - p.H*p.Scale/2
}

// Jump 给角色一个向上的初速度（飞行段的拍翅膀）。
func (p *Player) Jump() {
	p.JumpWith(JumpVelocity)
}

// JumpWith 用指定的初速度起跳。奔跑段用它跳得更高、滞空更久。
func (p *Player) JumpWith(velocity float64) {
	p.VelY = velocity
}

// Update 按固定步长推进一个 tick 的物理模拟。
func (p *Player) Update() {
	// 落地状态每 tick 重新判定，避免起跳后还残留上一 tick 的「在地面上」标记。
	p.Grounded = false

	p.VelY += Gravity
	if p.VelY > MaxFallSpeed {
		p.VelY = MaxFallSpeed
	}
	p.Y += p.VelY

	// 缩小是有时限的：时间一到就恢复原尺寸。
	if p.shrinkTicks > 0 {
		p.shrinkTicks--
		if p.shrinkTicks == 0 {
			p.SetScale(1)
		}
	}
}

// Frame 返回当前飞行姿态对应的动画帧索引（共 frames 帧）。
//
// 帧序列来自一段连贯的飞行动作：
// 竖直速度越向上（刚拍完翅膀）越靠前，下落越快越靠后。
// 用速度而不是时间驱动，动作和运动完全同步——起跳的瞬间就会换成上扬的姿态。
func (p *Player) Frame(frames int) int {
	if frames <= 1 {
		return 0
	}
	t := (p.VelY - JumpVelocity) / (MaxFallSpeed - JumpVelocity)
	t = math.Min(math.Max(t, 0), 1)
	return int(t*float64(frames-1) + 0.5)
}

// RunFrame 返回地面奔跑动画的帧索引（共 frames 帧）。
// 与按速度选帧的飞行姿态不同，奔跑是循环播放的：每 RunFrameTicks 个 tick 换一帧，
// 播完一整圈再从头开始，所以只要帧数不变，动作就会一直连贯地循环下去。
func RunFrame(ticks, frames int) int {
	if frames <= 0 {
		return 0
	}
	if ticks < 0 {
		ticks = 0
	}
	return (ticks / RunFrameTicks) % frames
}

// Rect 返回当前的碰撞盒（体型会随 Scale 变化）。
func (p *Player) Rect() Rect {
	return Rect{X: p.X, Y: p.Y, W: p.W * p.Scale, H: p.H * p.Scale}
}

// RunRect 返回奔跑段使用的碰撞盒：水平方向比贴图窄一些。
//
// 角色贴图比身体宽，奔跑时要连续跳过一排岩石。如果按贴图宽度判定，
// 一次跳跃能保持在岩石上方的时间只比「岩石扫过角色」的时间多几帧，
// 容错会小到接近背板。收窄水平碰撞盒是跑酷游戏常见的「宽容判定」。
func (p *Player) RunRect() Rect {
	r := p.Rect()
	w := r.W * RunHitScale
	return Rect{X: r.X + (r.W-w)/2, Y: r.Y, W: w, H: r.H}
}

// Draw 把角色贴图按当前缩放画到当前位置。
// alpha 是不透明度（0~1），受伤后的无敌时间用它来做闪烁提示。
func (p *Player) Draw(dst, img *ebiten.Image, alpha float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(p.Scale, p.Scale)
	op.GeoM.Translate(p.X, p.Y)
	op.ColorScale.ScaleAlpha(float32(alpha))
	dst.DrawImage(img, op)
}
