package game

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/keqing1314/ebiten-flappy-demo/internal/assets"
	"github.com/keqing1314/ebiten-flappy-demo/internal/sound"
)

func TestRectIntersects(t *testing.T) {
	base := Rect{X: 0, Y: 0, W: 10, H: 10}

	tests := []struct {
		name  string
		other Rect
		want  bool
	}{
		{"完全重合", Rect{X: 0, Y: 0, W: 10, H: 10}, true},
		{"部分重叠", Rect{X: 5, Y: 5, W: 10, H: 10}, true},
		{"被完全包含", Rect{X: 2, Y: 2, W: 3, H: 3}, true},
		{"右侧贴合不算碰撞", Rect{X: 10, Y: 0, W: 10, H: 10}, false},
		{"下方贴合不算碰撞", Rect{X: 0, Y: 10, W: 10, H: 10}, false},
		{"完全分离", Rect{X: 100, Y: 100, W: 10, H: 10}, false},
	}

	for _, tt := range tests {
		if got := base.Intersects(tt.other); got != tt.want {
			t.Errorf("%s: Intersects() = %v, 期望 %v", tt.name, got, tt.want)
		}
	}
}

func TestPlayerJumpThenFall(t *testing.T) {
	p := NewPlayer(60, 75)
	if want := float64(ScreenHeight-75) / 2; p.Y != want {
		t.Fatalf("初始 y = %v, 期望 %v", p.Y, want)
	}

	startY := p.Y
	p.Jump()
	if p.VelY != JumpVelocity {
		t.Fatalf("跳跃后 VelY = %v, 期望 %v", p.VelY, JumpVelocity)
	}

	p.Update()
	if p.Y >= startY {
		t.Fatalf("跳跃后应当向上移动, y = %v, 起点 = %v", p.Y, startY)
	}

	// 一直不操作，下落速度会加速到上限并保持不变。
	for i := 0; i < 300; i++ {
		p.Update()
	}
	if p.VelY != MaxFallSpeed {
		t.Fatalf("下落速度应被限制为 %v, 实际 %v", MaxFallSpeed, p.VelY)
	}
	if p.Y <= startY {
		t.Fatalf("长时间不操作后应当落回下方, y = %v", p.Y)
	}
}

func TestPipeFieldSpawn(t *testing.T) {
	f := NewPipeField(42, DifficultyNormal)
	if len(f.Pipes()) != 1 {
		t.Fatalf("开局应当生成 1 根管子, 实际 %d", len(f.Pipes()))
	}

	p := f.Pipes()[0]
	if p.X != ScreenWidth {
		t.Errorf("新管子应当从屏幕右边缘进入, X = %v", p.X)
	}
	if p.GapY < PipeGapMargin {
		t.Errorf("空隙上边缘 %v 越过了上边距 %v", p.GapY, PipeGapMargin)
	}
	if bottom := p.GapY + PipeGapHeight; bottom > ScreenHeight-PipeGapMargin {
		t.Errorf("空隙下边缘 %v 越过了下边距", bottom)
	}
}

func TestPipeFieldSpawnSpacing(t *testing.T) {
	f := NewPipeField(1, DifficultyNormal)

	// 生成节奏现在看的是「相邻管子的横向间距」（像素），不再是固定 tick 数。
	for i := 0; i < 400 && len(f.Pipes()) < 2; i++ {
		f.Update(0)
	}
	if n := len(f.Pipes()); n != 2 {
		t.Fatalf("应当生成 2 根管子, 实际 %d", n)
	}

	// 第二根刚生成时，第一根应该正好左移了 RandomPipeSpacing（允许一 tick 的过冲）。
	moved := float64(ScreenWidth) - f.Pipes()[0].X
	if math.Abs(moved-RandomPipeSpacing) > ScrollSpeed*2 {
		t.Fatalf("相邻管子间距 %.1f, 期望约 %.1f", moved, RandomPipeSpacing)
	}
}

func TestPipeFieldScoresOncePerPipe(t *testing.T) {
	f := NewPipeField(7, DifficultyNormal)
	f.autoSpawn = false // 关掉自动生成, 只留下开局那根管子

	for i := 0; i < 1000; i++ {
		f.Update(PlayerX)
	}

	if got := f.Score(); got != 1 {
		t.Fatalf("同一根管子只应记 1 分, 实际 %d", got)
	}
	if n := len(f.Pipes()); n != 0 {
		t.Fatalf("移出屏幕的管子应当被回收, 还剩 %d 根", n)
	}
}

func TestPipeFieldGapChangeIsLimited(t *testing.T) {
	f := NewPipeField(9, DifficultyNormal)
	center := func(p *Pipe) float64 { return p.GapY + PipeGapHeight/2 }
	prev := center(f.Pipes()[0])

	for i := 0; i < 30; i++ {
		f.pipes = nil // 只关心新生成的这根管子
		f.spawn()
		cur := center(f.pipes[0])
		if math.Abs(cur-prev) > MaxGapDelta {
			t.Fatalf("相邻管子空隙中心变化 %v，超过上限 %v", math.Abs(cur-prev), MaxGapDelta)
		}
		prev = cur
	}
}

func TestHealthHurtAndInvulnerability(t *testing.T) {
	h := NewHealth(MaxHearts)
	if h.HalfHearts() != MaxHearts*HalfHeartsPerHeart || h.Max() != MaxHearts || h.Dead() {
		t.Fatalf("满血状态不正确: halfHearts=%d max=%d", h.HalfHearts(), h.Max())
	}

	if !h.Hurt() {
		t.Fatal("满血时第一次碰撞应当扣血")
	}
	if got := h.HalfHearts(); got != MaxHearts*HalfHeartsPerHeart-1 {
		t.Fatalf("受伤后剩余 %d 颗半心, 期望 %d", got, MaxHearts*HalfHeartsPerHeart-1)
	}
	if !h.Invulnerable() {
		t.Fatal("受伤后应当进入无敌时间")
	}

	// 无敌时间内无论被判定多少次碰撞，都只算一次伤害。
	for i := 0; i < InvulnTicks-1; i++ {
		h.Update()
		if h.Hurt() {
			t.Fatalf("无敌时间内不应再次扣血（第 %d tick）", i+1)
		}
	}
	if !h.Invulnerable() {
		t.Fatal("倒计时未走完时仍应处于无敌状态")
	}

	h.Update()
	if h.Invulnerable() {
		t.Fatal("经过 InvulnTicks 个 tick 后无敌时间应当结束")
	}
	if !h.Hurt() {
		t.Fatal("无敌时间结束后应当可以再次扣血")
	}
	if got := h.HalfHearts(); got != MaxHearts*HalfHeartsPerHeart-2 {
		t.Fatalf("第二次受伤后剩余 %d 颗半心, 期望 %d", got, MaxHearts*HalfHeartsPerHeart-2)
	}
}

func TestHealthDiesWhenHeartsRunOut(t *testing.T) {
	h := NewHealth(2)

	// 每次碰撞只扣半颗心，两颗心需要 4 次伤害才会耗尽。
	for i := 0; i < h.MaxHalfHearts(); i++ {
		if !h.Hurt() {
			t.Fatalf("第 %d 次受伤应当生效", i+1)
		}
		for j := 0; j < InvulnTicks; j++ {
			h.Update()
		}
	}

	if !h.Dead() {
		t.Fatal("两颗心都扣完后应当判定为死亡")
	}
	if got := h.HalfHearts(); got != 0 {
		t.Fatalf("死亡时剩余 %d 颗半心, 期望 0", got)
	}
	if h.Hurt() {
		t.Fatal("死亡后不应再扣血")
	}
}

// newTestPlayScene 创建一个没有管子干扰的游戏画面，只用来测试天花板/地板受伤逻辑。
func newTestPlayScene(hearts int) *playScene {
	s := &playScene{
		player: NewPlayer(60, 75),
		pipes:  NewPipeField(1, DifficultyNormal),
		rubble: NewRubbleField(),
		lava:   newLavaRise(),
		health: NewHealth(hearts),
		embers: NewEmbers(1),
		tuning: TuningFor(DifficultyNormal),
	}
	s.pipes.pipes = nil
	s.pipes.autoSpawn = false
	return s
}

// newTestGame 创建一个只带音效的游戏实例（音效播放器全是 nil，播放是空操作）。
func newTestGame() *Game {
	return &Game{sfx: &sound.Sound{}}
}

func TestPlaySceneCeilingHurtsAndClamps(t *testing.T) {
	s := newTestPlayScene(3)
	s.player.Y = 1
	s.player.VelY = -5

	if err := s.Update(newTestGame()); err != nil {
		t.Fatal(err)
	}

	if got := s.health.HalfHearts(); got != 3*HalfHeartsPerHeart-1 {
		t.Fatalf("撞到天花板后剩余 %d 颗半心, 期望 %d", got, 3*HalfHeartsPerHeart-1)
	}
	if s.player.Y != 0 {
		t.Fatalf("角色应被贴回屏幕顶边, y = %v", s.player.Y)
	}
	if s.player.VelY != 0 {
		t.Fatalf("撞到天花板后竖直速度应清零, VelY = %v", s.player.VelY)
	}
}

func TestPlaySceneNormalGroundIsSafe(t *testing.T) {
	s := newTestPlayScene(3)
	g := newTestGame()

	// 不操作时角色会一路掉到地面上。普通地面不扣血，只会把角色托住。
	for i := 0; i < 600; i++ {
		if err := s.Update(g); err != nil {
			t.Fatal(err)
		}
		if bottom := s.player.Rect().Bottom(); bottom > GroundTop+1e-9 {
			t.Fatalf("角色不应陷进地面, bottom = %v, 地面顶部 %v", bottom, GroundTop)
		}
	}
	if got := s.health.HalfHearts(); got != 3*HalfHeartsPerHeart {
		t.Fatalf("普通地面不应扣血, 剩余 %d 颗半心", got)
	}
	if got := s.player.Rect().Bottom(); math.Abs(got-GroundTop) > 1e-9 {
		t.Fatalf("角色应当站在地面上, bottom = %v, 期望 %v", got, GroundTop)
	}
}

func TestPlayerGroundedFollowsContact(t *testing.T) {
	s := newTestPlayScene(3)
	g := newTestGame()

	// 开局的角色悬在半空，不算在地面上。
	if err := s.Update(g); err != nil {
		t.Fatal(err)
	}
	if s.player.Grounded {
		t.Fatal("悬空时不应判定为在地面上")
	}

	// 放任下落，落地后应当被标记为在地面上（画面这时会播放奔跑动画）。
	for i := 0; i < 600 && !s.player.Grounded; i++ {
		if err := s.Update(g); err != nil {
			t.Fatal(err)
		}
	}
	if !s.player.Grounded {
		t.Fatal("掉到地面上后应当判定为在地面上")
	}

	// 一起跳就离开地面，立刻换回飞行姿态。
	s.player.Jump()
	if err := s.Update(g); err != nil {
		t.Fatal(err)
	}
	if s.player.Grounded {
		t.Fatal("起跳后不应再判定为在地面上")
	}
}

func TestPlaySceneLavaGroundDrainsHeartsThenGameOver(t *testing.T) {
	s := newTestPlayScene(3)
	s.enterAct(&Act{Ground: GroundLava}) // 地面变成熔岩
	g := newTestGame()

	// 一直站在熔岩地面上，无敌时间保证每 InvulnTicks 才扣一次血，最终耗尽。
	for i := 0; i < 600 && !s.health.Dead(); i++ {
		if err := s.Update(g); err != nil {
			t.Fatal(err)
		}
		if bottom := s.player.Rect().Bottom(); bottom > GroundTop+1e-9 {
			t.Fatalf("角色不应陷进地面, bottom = %v", bottom)
		}
	}

	if !s.health.Dead() {
		t.Fatal("一直站在熔岩上血量应当耗尽")
	}
	if _, ok := g.scene.(*gameOverScene); !ok {
		t.Fatalf("血量耗尽后应当切换到结束画面, 实际场景类型 %T", g.scene)
	}
}

func TestPlaySceneClearsWhenScriptDone(t *testing.T) {
	s := newTestPlayScene(1)
	// 剧本已经播完：本 tick 应当直接进入通关画面。
	s.director = &Director{finished: true}
	g := newTestGame()

	if err := s.Update(g); err != nil {
		t.Fatal(err)
	}

	scene, ok := g.scene.(*gameOverScene)
	if !ok {
		t.Fatalf("剧本播完后应当进入通关画面, 实际场景类型 %T", g.scene)
	}
	if !scene.cleared {
		t.Fatal("通关画面的 cleared 标记应当为 true")
	}
}

func TestGroundLavaTransitionScrollsIn(t *testing.T) {
	var g Ground
	if got := g.KindAt(PlayerX); got != GroundNormal {
		t.Fatalf("初始地面应为普通地面, 实际 %v", got)
	}

	g.SetKind(GroundLava)
	if got := g.KindAt(ScreenWidth - 1); got != GroundNormal {
		t.Fatal("刚进入熔岩关时，屏幕内还不应该有熔岩")
	}
	if got := g.KindAt(ScreenWidth); got != GroundLava {
		t.Fatal("熔岩区域应当从屏幕右边缘开始出现")
	}

	// 边界和地面同速向左滚动。
	g.Update(ScrollSpeed)
	if got := g.KindAt(ScreenWidth - ScrollSpeed); got != GroundLava {
		t.Fatal("熔岩边界应当随地面向左移动")
	}
	if got := g.KindAt(ScreenWidth - ScrollSpeed - 0.1); got != GroundNormal {
		t.Fatal("边界左侧仍然应当是普通地面")
	}

	// 继续滚动，熔岩最终铺满整个屏幕。
	for i := 0; i < 400; i++ {
		g.Update(ScrollSpeed)
	}
	if got := g.KindAt(0); got != GroundLava {
		t.Fatal("熔岩边界越过屏幕左侧后应当铺满全屏")
	}
}

func TestPlaySceneLavaTransitionStartsAhead(t *testing.T) {
	s := newTestPlayScene(3)
	s.enterAct(&Act{Name: "ACT 3", Ground: GroundLava})
	if err := s.Update(newTestGame()); err != nil {
		t.Fatal(err)
	}

	// 刚进入熔岩幕时熔岩还在屏幕右侧，角色脚下仍是普通地面，不会立刻受伤。
	body := s.player.Rect()
	if got := s.ground.KindAt(body.X + body.W/2); got != GroundNormal {
		t.Fatalf("刚进入第二关时角色脚下应为普通地面, 实际 %v", got)
	}
	if got := s.ground.KindAt(ScreenWidth - 1); got != GroundLava {
		t.Fatal("屏幕右边缘应当已经能看到熔岩")
	}
	if got := s.ground.KindAt(ScreenWidth - 20); got != GroundNormal {
		t.Fatal("熔岩区域还不应该深入屏幕")
	}
}

func TestPipeFieldSpawnPause(t *testing.T) {
	f := NewPipeField(1, DifficultyNormal)
	f.pipes = nil

	f.SetSpawning(false)
	for i := 0; i < 400; i++ {
		f.Update(PlayerX)
	}
	if got := len(f.Pipes()); got != 0 {
		t.Fatalf("暂停生成期间不应出现新的障碍物, 实际 %d 根", got)
	}

	f.SetSpawning(true)
	f.Update(PlayerX)
	if got := len(f.Pipes()); got != 1 {
		t.Fatalf("恢复生成后应当立刻补上一根, 实际 %d 根", got)
	}
}

func TestPipeFieldTrimFrom(t *testing.T) {
	f := NewPipeField(1, DifficultyNormal)
	f.pipes = []*Pipe{{X: 100}, {X: 300}, {X: 500}}

	f.TrimFrom(300)
	pipes := f.Pipes()
	if len(pipes) != 1 || pipes[0].X != 100 {
		t.Fatalf("应当只保留左边界左侧的障碍物, 实际 %d 根", len(pipes))
	}
}

func TestPlaySceneKeepsCaveMouthClear(t *testing.T) {
	s := newTestPlayScene(3)
	s.enterAct(&Act{Name: "ACT 3", Ground: GroundLava})
	// 过渡期刚开始时，正好有一根管子停在屏幕右边缘（也就是洞口位置）。
	s.pipes.pipes = []*Pipe{{X: ScreenWidth, GapY: 100}}

	if err := s.Update(newTestGame()); err != nil {
		t.Fatal(err)
	}
	if got := len(s.pipes.Pipes()); got != 0 {
		t.Fatalf("洞口区域的障碍物应当被清掉, 实际还剩 %d 根", got)
	}

	// 过渡期内也不应该生成新的障碍物。
	for i := 0; i < 400 && s.ground.Transitioning(); i++ {
		if err := s.Update(newTestGame()); err != nil {
			t.Fatal(err)
		}
		if got := len(s.pipes.Pipes()); got != 0 {
			t.Fatalf("过渡期内不应生成障碍物, 实际 %d 根", got)
		}
	}
	if s.ground.Transitioning() {
		t.Fatal("过渡期应当已经结束")
	}
}

func TestHealthShieldAbsorbsCollisions(t *testing.T) {
	h := NewHealth(2)
	h.AddShield(ItemHelmetCharges)
	if got := h.ShieldCharges(); got != ItemHelmetCharges {
		t.Fatalf("头盔层数 %d, 期望 %d", got, ItemHelmetCharges)
	}

	// 有护盾时碰撞只消耗护盾，不扣心血。
	for i := 0; i < ItemHelmetCharges; i++ {
		if !h.Hurt() {
			t.Fatalf("第 %d 次碰撞应当生效", i+1)
		}
		if got := h.HalfHearts(); got != 2*HalfHeartsPerHeart {
			t.Fatalf("有头盔时不应扣心, 剩余 %d 颗半心", got)
		}
		for j := 0; j < InvulnTicks; j++ {
			h.Update()
		}
	}
	if got := h.ShieldCharges(); got != 0 {
		t.Fatalf("护盾应当耗尽, 剩余 %d 层", got)
	}

	// 护盾用完之后的碰撞才扣心。
	if !h.Hurt() {
		t.Fatal("护盾耗尽后的碰撞应当扣心")
	}
	if got := h.HalfHearts(); got != 2*HalfHeartsPerHeart-1 {
		t.Fatalf("护盾耗尽后应扣半颗心, 剩余 %d 颗半心", got)
	}
}

func TestHealthAddShieldCaps(t *testing.T) {
	h := NewHealth(MaxHearts)
	h.AddShield(2)
	h.AddShield(5)
	if got := h.ShieldCharges(); got != MaxShield {
		t.Fatalf("护盾层数应封顶在 %d, 实际 %d", MaxShield, got)
	}
}

func TestHealthHealCapsAtMax(t *testing.T) {
	h := NewHealth(MaxHearts)
	if got := h.Heal(3); got != 0 {
		t.Fatalf("满血时回血不应生效, 实际恢复 %d 颗", got)
	}

	h.Hurt()
	for i := 0; i < InvulnTicks; i++ {
		h.Update()
	}
	if got := h.Heal(5); got != 1 {
		t.Fatalf("应当只恢复 1 颗半心, 实际 %d 颗半心", got)
	}
	if got := h.HalfHearts(); got != MaxHearts*HalfHeartsPerHeart {
		t.Fatalf("回血后应回到上限 %d 颗半心, 实际 %d", MaxHearts*HalfHeartsPerHeart, got)
	}
}

func TestPlayerShrinkClamps(t *testing.T) {
	p := NewPlayer(60, 75)
	cx, cy := p.X+p.W/2, p.Y+p.H/2

	p.SetScale(ItemShrinkScale)

	wantW, wantH := 60*ItemShrinkScale, 75*ItemShrinkScale
	r := p.Rect()
	if math.Abs(r.W-wantW) > 1e-9 || math.Abs(r.H-wantH) > 1e-9 {
		t.Fatalf("缩小后碰撞盒 %vx%v, 期望 %vx%v", r.W, r.H, wantW, wantH)
	}
	// 缩放时中心应当保持不动。
	if math.Abs(r.X+r.W/2-cx) > 1e-9 || math.Abs(r.Y+r.H/2-cy) > 1e-9 {
		t.Fatalf("缩放后中心 (%v,%v) 偏离原中心 (%v,%v)", r.X+r.W/2, r.Y+r.H/2, cx, cy)
	}

	// 任何道具都不能把角色缩得比下限更小。
	p.SetScale(0.01)
	if p.Scale != PlayerMinScale {
		t.Fatalf("缩放比例应停在下限 %v, 实际 %v", PlayerMinScale, p.Scale)
	}
}

func TestPlayerFrameFollowsVelocity(t *testing.T) {
	const frames = assets.PlayerFrameCount
	p := NewPlayer(77, 75)

	// 刚拍翅膀：速度最快向上，显示最「挺身」的第一帧。
	p.Jump()
	if got := p.Frame(frames); got != 0 {
		t.Fatalf("起跳时应显示第 0 帧, 实际 %d", got)
	}

	// 匀速悬停（VelY 为 0）介于起跳和下落之间，应显示中间附近的帧。
	p = NewPlayer(77, 75)
	if got := p.Frame(frames); got == 0 || got == frames-1 {
		t.Fatalf("悬停时应显示中间姿态, 实际第 %d 帧", got)
	}

	// 一直下落：速度到达上限，显示最靠后的帧。
	for i := 0; i < 300; i++ {
		p.Update()
	}
	if got := p.Frame(frames); got != frames-1 {
		t.Fatalf("最大下落速度时应显示第 %d 帧, 实际 %d", frames-1, got)
	}

	// 帧索引在任何速度下都必须合法。
	for i := 0; i < 100; i++ {
		p.Update()
		if got := p.Frame(frames); got < 0 || got >= frames {
			t.Fatalf("帧索引 %d 越界", got)
		}
	}

	// 帧数不足时退化为第 0 帧。
	for _, n := range []int{0, 1} {
		if got := p.Frame(n); got != 0 {
			t.Fatalf("%d 帧动画应返回 0, 实际 %d", n, got)
		}
	}
}

func TestRunFrameLoops(t *testing.T) {
	const frames = assets.PlayerRunFrameCount

	// 每 RunFrameTicks 个 tick 前进一帧，按顺序播放。
	for f := 0; f < frames; f++ {
		for d := 0; d < RunFrameTicks; d++ {
			ticks := f*RunFrameTicks + d
			if got := RunFrame(ticks, frames); got != f {
				t.Fatalf("第 %d 个 tick 应显示第 %d 帧, 实际 %d", ticks, f, got)
			}
		}
	}

	// 跑完一整圈后回到第 0 帧，动作无缝循环。
	if got := RunFrame(frames*RunFrameTicks, frames); got != 0 {
		t.Fatalf("跑完一圈后应回到第 0 帧, 实际 %d", got)
	}

	// 帧数不足或时间为负时都必须返回合法索引。
	for _, n := range []int{0, 1} {
		if got := RunFrame(123, n); got != 0 {
			t.Fatalf("%d 帧动画应返回 0, 实际 %d", n, got)
		}
	}
	if got := RunFrame(-5, frames); got != 0 {
		t.Fatalf("负数 tick 应返回第 0 帧, 实际 %d", got)
	}
}

func TestRunFieldSpawnsAndScores(t *testing.T) {
	var f RunField
	f.Queue(RunPattern{
		Name: "test",
		Hazards: []RunSpec{
			{W: 24, H: 24},
			{Spacing: 240, W: 26, H: 28},
		},
	}, 1)

	// 第一块障碍立即生成在屏幕右边缘。
	f.Update(4, PlayerX)
	if got := len(f.Items()); got != 1 {
		t.Fatalf("第一块障碍应立即生成, 实际 %d 块", got)
	}

	// 持续推进到队列清空、所有障碍都越过角色。
	for i := 0; i < 600 && !f.Idle(PlayerX); i++ {
		f.Update(4, PlayerX)
	}
	if !f.Idle(PlayerX) {
		t.Fatal("障碍应当全部越过角色并且队列清空")
	}
	if got := f.Score(); got != 2 {
		t.Fatalf("越过 2 块障碍应得 2 分, 实际 %d", got)
	}
}

func TestRunFieldCollides(t *testing.T) {
	var f RunField
	f.spawn(RunSpec{W: 26, H: 30})
	h := f.Items()[0]

	if !f.Collides(h.Rect()) {
		t.Fatal("障碍自身的碰撞盒应当判定为碰撞")
	}
	if f.Collides(Rect{X: h.X - 60, Y: h.Y, W: 20, H: h.H}) {
		t.Fatal("障碍左侧的矩形不应判定为碰撞")
	}
	if f.Collides(Rect{X: h.X, Y: h.Y - 60, W: h.W, H: 20}) {
		t.Fatal("障碍上方的矩形不应判定为碰撞")
	}
}

func TestRunPatternValidate(t *testing.T) {
	ok := RunPattern{
		Name: "ok",
		Hazards: []RunSpec{
			{W: 24, H: 24},
			{Spacing: 240, W: 26, H: 28},
		},
	}
	if err := ok.Validate(); err != nil {
		t.Fatalf("合法模式不应报错: %v", err)
	}

	tooTall := RunPattern{Hazards: []RunSpec{{W: 24, H: MaxRunHazardH + 1}}}
	if err := tooTall.Validate(); err == nil {
		t.Fatal("过高的障碍应当被拒绝")
	}

	tooClose := RunPattern{Hazards: []RunSpec{
		{W: 24, H: 20},
		{Spacing: MinRunSpacing - 1, W: 24, H: 20},
	}}
	if err := tooClose.Validate(); err == nil {
		t.Fatal("间距过近的障碍应当被拒绝")
	}
}

func TestRunModeOnlyJumpsWhenGrounded(t *testing.T) {
	s := newTestPlayScene(3)
	// 一个不会结束的奔跑拍：runLive 保持为 true，输入处理会走奔跑段分支。
	s.director = &Director{
		acts:    []Act{{Beats: []Beat{{Run: &RunPattern{}, HoldTicks: 1000}}}},
		runLive: true,
	}
	g := newTestGame()

	// 空中按键不应产生拍翅膀效果。
	s.player.Y = 80
	s.player.VelY = 4
	s.player.Grounded = false
	g.input.jumpPressed = true
	if err := s.Update(g); err != nil {
		t.Fatal(err)
	}
	if s.player.VelY < 0 {
		t.Fatalf("奔跑段的空中不应能起跳, VelY = %v", s.player.VelY)
	}

	// 落到地面后按键应当起跳，并且离开地面。
	s.player.Y = GroundTop - s.player.H
	s.player.VelY = 0
	s.player.Grounded = true
	g.input.jumpPressed = true
	if err := s.Update(g); err != nil {
		t.Fatal(err)
	}
	if s.player.VelY >= 0 {
		t.Fatalf("踩在地面上时应当起跳, VelY = %v", s.player.VelY)
	}
	if s.player.Grounded {
		t.Fatal("起跳后不应还判定为在地面上")
	}
}

func TestRunJumpBufferTriggersOnLanding(t *testing.T) {
	s := newTestPlayScene(3)
	s.director = &Director{
		acts:    []Act{{Beats: []Beat{{Run: &RunPattern{}, HoldTicks: 1000}}}},
		runLive: true,
	}
	g := newTestGame()

	// 角色离地 1px、正在下落时按下跳跃：本 tick 不会起跳，但会留下缓冲。
	s.player.Y = GroundTop - s.player.H - 1
	s.player.VelY = 1
	s.player.Grounded = false
	g.input.jumpPressed = true
	if err := s.Update(g); err != nil {
		t.Fatal(err)
	}
	if s.player.VelY < 0 {
		t.Fatal("空中按下跳跃时不应立刻起跳")
	}

	// 下一 tick 已经落地，缓冲应当把这次按键兑现成起跳。
	g.input.jumpPressed = false
	if err := s.Update(g); err != nil {
		t.Fatal(err)
	}
	if s.player.VelY >= 0 {
		t.Fatalf("落地缓冲没有触发, VelY = %v", s.player.VelY)
	}
}

func TestEmbersOnlyShowInsideLavaCave(t *testing.T) {
	e := NewEmbers(1)

	// 第一关和洞口还没进入画面时都不应该绘制余烬。
	e.Update(ScreenWidth, false)
	if got := e.visibleCount(); got != 0 {
		t.Fatalf("第一关不应显示余烬, 实际 %d 个", got)
	}
	e.Update(ScreenWidth, true)
	if got := e.visibleCount(); got != 0 {
		t.Fatalf("洞口还没进入画面时不应显示余烬, 实际 %d 个", got)
	}

	// 洞口滑入后，只有熔岩区域里的粒子可见。
	e.Update(320, true)
	visible := e.visibleCount()
	if visible == 0 || visible == EmberCount {
		t.Fatalf("洞口滑入后应只显示一部分余烬, 实际 %d/%d", visible, EmberCount)
	}

	// 无论飘多久，所有粒子都必须留在画面内、并始终在地面之上。
	for i := 0; i < 900; i++ {
		e.Update(0, true)
	}
	for i := range e.parts {
		p := &e.parts[i]
		if !p.active {
			t.Fatalf("粒子 %d 应该在寿命结束后重生", i)
		}
		if p.x < 0 || p.x >= ScreenWidth || p.y < 0 || p.y > GroundTop {
			t.Fatalf("粒子 %d 越界: (%v,%v)", i, p.x, p.y)
		}
	}
}

func TestPlayerShrinkExpires(t *testing.T) {
	p := NewPlayer(60, 75)
	p.Shrink(ItemShrinkTicks)
	if p.Scale != ItemShrinkScale {
		t.Fatalf("拾取缩小道具后比例 %v, 期望 %v", p.Scale, ItemShrinkScale)
	}

	// 持续时间还没到，仍然是缩小的。
	for i := 0; i < ItemShrinkTicks-1; i++ {
		p.Update()
	}
	if p.Scale != ItemShrinkScale {
		t.Fatal("持续时间还没到就不应该恢复")
	}

	// 时间到，恢复原尺寸与碰撞盒。
	p.Update()
	if p.Scale != 1 {
		t.Fatalf("缩小效果到期后应恢复原尺寸, 实际比例 %v", p.Scale)
	}
	if r := p.Rect(); math.Abs(r.W-60) > 1e-9 || math.Abs(r.H-75) > 1e-9 {
		t.Fatalf("恢复后碰撞盒 %vx%v, 期望 60x75", r.W, r.H)
	}
}

func TestPlayerShrinkRefreshes(t *testing.T) {
	p := NewPlayer(60, 75)
	p.Shrink(ItemShrinkTicks)
	for i := 0; i < ItemShrinkTicks-10; i++ {
		p.Update()
	}

	// 缩小时再吃一个，应该重新计时而不是立刻恢复。
	p.Shrink(ItemShrinkTicks)
	for i := 0; i < ItemShrinkTicks-1; i++ {
		p.Update()
	}
	if p.Scale != ItemShrinkScale {
		t.Fatal("重复拾取缩小道具应当刷新持续时间")
	}
}

func TestPipeFieldCarriesAndCollectsItems(t *testing.T) {
	f := NewPipeField(21, DifficultyNormal)
	f.spawnItem = func(speed float64) (ItemKind, bool) { return ItemHelmet, true }
	f.pipes = nil
	f.spawn()

	p := f.Pipes()[0]
	it := p.Item()
	if it == nil {
		t.Fatal("管子应当携带道具")
	}
	if it.Kind != ItemHelmet {
		t.Fatalf("道具种类 %v, 期望头盔", it.Kind)
	}

	// 道具放在空隙中心（水平居中在管子上）。
	if gapCenter := p.GapY + PipeGapHeight/2; math.Abs(it.Y+ItemSize/2-gapCenter) > 1e-9 {
		t.Fatalf("道具未垂直居中于空隙: Y=%v, 空隙中心=%v", it.Y+ItemSize/2, gapCenter)
	}
	if wantX := p.X + (PipeWidth-ItemSize)/2; math.Abs(it.X-wantX) > 1e-9 {
		t.Fatalf("道具未水平居中于管子: X=%v, 期望 %v", it.X, wantX)
	}

	// 道具跟随管子一起向左移动。
	xBefore := it.X
	f.Update(0)
	if it.X >= xBefore {
		t.Fatalf("道具应当随管子向左移动, %v -> %v", xBefore, it.X)
	}

	// 拾取后从管子上移除，不会重复拾取。
	got := f.CollectItems(it.Rect())
	if len(got) != 1 || got[0] != ItemHelmet {
		t.Fatalf("拾取结果 %v, 期望 [头盔]", got)
	}
	if p.Item() != nil {
		t.Fatal("拾取后道具应当被移除")
	}
	if again := f.CollectItems(it.Rect()); len(again) != 0 {
		t.Fatalf("道具不应被重复拾取, 实际 %v", again)
	}
}

// newItemPickupScene 创建一个角色正踩在道具上的场景，用来测试「拾取 → 生效」的整条链路。
func newItemPickupScene(kind ItemKind) *playScene {
	s := newTestPlayScene(MaxHearts)
	s.pipes.autoSpawn = false
	s.pipes.pipes = []*Pipe{{
		X:    ScreenWidth, // 管子本体远离角色，不会产生碰撞干扰
		GapY: 100,         // 空隙 100~250，正好包住角色
		item: &Item{X: s.player.X, Y: s.player.Y, Kind: kind},
	}}
	return s
}

func TestPlaySceneAppliesPickedItems(t *testing.T) {
	// 头盔：立刻获得护盾层数，道具从管子上消失。
	s := newItemPickupScene(ItemHelmet)
	if err := s.Update(newTestGame()); err != nil {
		t.Fatal(err)
	}
	if got := s.health.ShieldCharges(); got != ItemHelmetCharges {
		t.Fatalf("拾取头盔后护盾层数 %d, 期望 %d", got, ItemHelmetCharges)
	}
	if it := s.pipes.Pipes()[0].Item(); it != nil {
		t.Fatal("拾取后道具应当从管子上移除")
	}

	// 缩小：角色体型变小。
	s = newItemPickupScene(ItemShrink)
	if err := s.Update(newTestGame()); err != nil {
		t.Fatal(err)
	}
	if s.player.Scale != ItemShrinkScale {
		t.Fatalf("拾取缩小道具后缩放比例 %v, 期望 %v", s.player.Scale, ItemShrinkScale)
	}

	// 回血：补回失去的心。
	s = newItemPickupScene(ItemHeart)
	s.health.Hurt()
	if err := s.Update(newTestGame()); err != nil {
		t.Fatal(err)
	}
	if got := s.health.HalfHearts(); got != MaxHearts*HalfHeartsPerHeart {
		t.Fatalf("拾取回血道具后应回满, 实际 %d 颗半心", got)
	}

	// 减速：卷动速度下降。
	s = newItemPickupScene(ItemSlow)
	before := s.pipes.Speed()
	if err := s.Update(newTestGame()); err != nil {
		t.Fatal(err)
	}
	if got := s.pipes.Speed(); got >= before {
		t.Fatalf("拾取减速道具后速度应下降: %v -> %v", before, got)
	}
}

func TestPipeFieldSlowDown(t *testing.T) {
	f := NewPipeField(2, DifficultyNormal)
	f.ticks = 3600 // 存活一分钟，速度已经明显高于开局
	base := f.Speed()

	f.SlowDown(ItemSlowAmount)
	if got := f.Speed(); math.Abs(got-(base-ItemSlowAmount)) > 1e-9 {
		t.Fatalf("减速后速度 %v, 期望 %v", got, base-ItemSlowAmount)
	}

	// 减速有下限，不会把速度压到停滞。
	f.SlowDown(100)
	if got := f.Speed(); got != ScrollSpeedFloor {
		t.Fatalf("减速下限应为 %v, 实际 %v", ScrollSpeedFloor, got)
	}
}

// newTestItemScene 创建一个只用于测试道具规则的最小场景（不需要图形环境）。
func newTestItemScene(seed uint64) *playScene {
	return &playScene{
		player: NewPlayer(60, 75),
		pipes:  NewPipeField(seed, DifficultyNormal),
		rubble: NewRubbleField(),
		lava:   newLavaRise(),
		health: NewHealth(MaxHearts),
		rng:    rand.New(rand.NewPCG(seed, seed>>1)),
		embers: NewEmbers(seed + 1),
		tuning: TuningFor(DifficultyNormal),
	}
}

func TestPickItemRespectsConditions(t *testing.T) {
	// 速度没到门槛时不刷减速道具；满血时不刷回血道具。
	s := newTestItemScene(1)
	for i := 0; i < 5000; i++ {
		kind, ok := s.pickItem(ItemSlowMinSpeed - 0.1)
		if !ok {
			continue
		}
		switch kind {
		case ItemSlow:
			t.Fatal("速度未达标时不应刷出减速道具")
		case ItemHeart:
			t.Fatal("满血时不应刷出回血道具")
		}
	}

	// 头盔层数已满时不再刷头盔；缩小道具则仍然可以出现（用来刷新持续时间）。
	s.player.Shrink(ItemShrinkTicks)
	s.health.AddShield(MaxShield)
	sawShrink := false
	for i := 0; i < 5000; i++ {
		kind, ok := s.pickItem(ScrollSpeed)
		if !ok {
			continue
		}
		if kind == ItemHelmet {
			t.Fatal("头盔层数已满时不应再刷出头盔")
		}
		if kind == ItemShrink {
			sawShrink = true
		}
	}
	if !sawShrink {
		t.Fatal("缩小状态下缩小道具仍应出现，用于刷新持续时间")
	}
}

func TestPickItemCanSpawnEveryKind(t *testing.T) {
	s := newTestItemScene(7)
	s.health.Hurt() // 掉一颗心，留出回血空间

	seen := map[ItemKind]bool{}
	for i := 0; i < 5000; i++ {
		if kind, ok := s.pickItem(ItemSlowMinSpeed + 0.5); ok {
			seen[kind] = true
		}
	}

	for _, kind := range []ItemKind{ItemHeart, ItemHelmet, ItemShrink, ItemSlow} {
		if !seen[kind] {
			t.Fatalf("道具 %v 在 5000 次生成中从未出现", kind)
		}
	}
}

func TestDifficultySpeedCurves(t *testing.T) {
	normal, hard := DifficultyNormal, DifficultyHard

	// 两种难度都从同样的速度起步。
	if got := normal.SpeedAt(0); got != ScrollSpeed {
		t.Fatalf("普通模式开局速度 %v, 期望 %v", got, ScrollSpeed)
	}
	if got := hard.SpeedAt(0); got != ScrollSpeed {
		t.Fatalf("困难模式开局速度 %v, 期望 %v", got, ScrollSpeed)
	}

	// 困难模式提速更快：同样的存活时间速度更高，但不会超过上限。
	for _, ticks := range []int{600, 1800, 3600} {
		if hard.SpeedAt(ticks) <= normal.SpeedAt(ticks) {
			t.Fatalf("%d tick 时困难模式速度 %v 应当高于普通模式 %v",
				ticks, hard.SpeedAt(ticks), normal.SpeedAt(ticks))
		}
	}

	// 普通上限不变，困难上限是普通的 1.5 倍，且再久也不会超过。
	if got := normal.SpeedAt(1_000_000); got != ScrollSpeedMax {
		t.Fatalf("普通模式上限 %v, 期望 %v", got, ScrollSpeedMax)
	}
	hardMax := ScrollSpeedMax * HardSpeedMaxScale
	if got := hard.SpeedAt(1_000_000); got != hardMax {
		t.Fatalf("困难模式上限 %v, 期望 %v", got, hardMax)
	}
	if hardMax > ScrollSpeedMax*1.5 {
		t.Fatalf("困难模式上限 %v 超过普通上限的 1.5 倍", hardMax)
	}

	// 两头对齐：普通模式到不了困难模式的上限。
	if normal.SpeedAt(1_000_000) >= hardMax {
		t.Fatal("普通模式的速度不应达到困难模式的上限")
	}
}

func TestDifficultyButtonsLayout(t *testing.T) {
	if numDifficulties < 2 {
		t.Fatalf("至少需要两个难度, 实际 %d", numDifficulties)
	}

	prevRight := 0.0
	for i := 0; i < numDifficulties; i++ {
		r := difficultyButtonRect(i)
		if r.X < prevRight {
			t.Fatalf("按钮 %d 与前一个按钮重叠", i)
		}
		if r.X < 0 || r.Right() > ScreenWidth {
			t.Fatalf("按钮 %d 超出画面: x=%v..%v", i, r.X, r.Right())
		}
		prevRight = r.Right()

		// 按钮中心应当命中自己。
		if d, ok := hitTestDifficulty(r.X+r.W/2, r.Y+r.H/2); !ok || d != Difficulty(i) {
			t.Fatalf("按钮 %d 的中心没有命中自己", i)
		}
	}

	if _, ok := hitTestDifficulty(0, 0); ok {
		t.Fatal("按钮之外的点击不应命中任何难度")
	}
}

func TestTitleDifficultySelection(t *testing.T) {
	s := newTitleScene()
	g := newTestGame()

	if s.selected != DifficultyNormal {
		t.Fatalf("默认应当选中普通模式, 实际 %v", s.selected)
	}

	// 向左循环到最后一个难度，再向右回到普通。
	g.input.menuDelta = -1
	if err := s.Update(g); err != nil {
		t.Fatal(err)
	}
	if s.selected != DifficultyHard {
		t.Fatalf("向左应当循环到困难模式, 实际 %v", s.selected)
	}
	g.input.menuDelta = 1
	if err := s.Update(g); err != nil {
		t.Fatal(err)
	}
	if s.selected != DifficultyNormal {
		t.Fatalf("向右应当回到普通模式, 实际 %v", s.selected)
	}

	// 点中「困难」按钮时应当用困难模式开始。
	r := difficultyButtonRect(int(DifficultyHard))
	g.input.hasPressPos = true
	g.input.pressX, g.input.pressY = r.X+r.W/2, r.Y+r.H/2
	if got := s.startDifficulty(g.input); got != DifficultyHard {
		t.Fatalf("点击困难按钮应返回困难模式, 实际 %v", got)
	}

	// 键盘开始时沿用当前选中的难度。
	g.input.hasPressPos = false
	if got := s.startDifficulty(g.input); got != s.selected {
		t.Fatalf("未点中按钮时应沿用当前选择, 实际 %v, 期望 %v", got, s.selected)
	}
}

func TestDisplayButtonsLayout(t *testing.T) {
	if numDisplayModes < 2 {
		t.Fatalf("至少需要窗口和全屏两种模式, 实际 %d", numDisplayModes)
	}

	prevRight := 0.0
	for i := 0; i < numDisplayModes; i++ {
		r := displayButtonRect(i)
		if r.X < prevRight {
			t.Fatalf("显示模式按钮 %d 与前一个按钮重叠", i)
		}
		if r.X < 0 || r.Right() > ScreenWidth {
			t.Fatalf("显示模式按钮 %d 超出画面: x=%v..%v", i, r.X, r.Right())
		}
		if r.Y < difficultyButtonRect(0).Bottom() {
			t.Fatalf("显示模式按钮 %d 与难度按钮重叠", i)
		}
		prevRight = r.Right()

		// 按钮中心应当命中自己。
		if m, ok := hitTestDisplay(r.X+r.W/2, r.Y+r.H/2); !ok || m != DisplayMode(i) {
			t.Fatalf("显示模式按钮 %d 的中心没有命中自己", i)
		}
	}

	if _, ok := hitTestDisplay(0, 0); ok {
		t.Fatal("按钮之外的点击不应命中任何显示模式")
	}
}

func TestTitleDisplaySelection(t *testing.T) {
	g := newTestGame()
	if g.Display() != DisplayWindowed {
		t.Fatalf("默认应当是窗口模式, 实际 %v", g.Display())
	}

	// 点中 FULLSCREEN 按钮时应当返回该模式。
	r := displayButtonRect(int(DisplayFullscreen))
	g.input.hasPressPos = true
	g.input.pressX, g.input.pressY = r.X+r.W/2, r.Y+r.H/2
	m, ok := displayChoice(g.input)
	if !ok || m != DisplayFullscreen {
		t.Fatalf("点击 FULLSCREEN 按钮应返回全屏模式, 实际 %v (ok=%v)", m, ok)
	}

	// 点击显示模式按钮只切换设置，不应开始游戏。
	s := newTitleScene()
	g.input.jumpPressed = true
	if err := s.Update(g); err != nil {
		t.Fatal(err)
	}
	if g.Display() != DisplayFullscreen {
		t.Fatalf("点击后应切换到全屏模式, 实际 %v", g.Display())
	}
	if g.scene != nil {
		t.Fatal("点击显示模式按钮不应开始游戏")
	}

	// 按钮之外的点击不是显示模式选择。
	g.input.pressX, g.input.pressY = 0, 0
	if _, ok := displayChoice(g.input); ok {
		t.Fatal("按钮之外的点击不应返回显示模式")
	}
}

func TestPauseMenuLayout(t *testing.T) {
	if numPauseOptions < 2 {
		t.Fatalf("暂停菜单至少需要两个选项, 实际 %d", numPauseOptions)
	}

	prevRight := 0.0
	for i := 0; i < numPauseOptions; i++ {
		r := pauseButtonRect(i)
		if r.X < prevRight {
			t.Fatalf("暂停菜单按钮 %d 与前一个按钮重叠", i)
		}
		if r.X < 0 || r.Right() > ScreenWidth || r.Y < 0 || r.Bottom() > ScreenHeight {
			t.Fatalf("暂停菜单按钮 %d 超出画面: x=%v..%v y=%v..%v", i, r.X, r.Right(), r.Y, r.Bottom())
		}
		prevRight = r.Right()

		if o, ok := hitTestPause(r.X+r.W/2, r.Y+r.H/2); !ok || o != pauseOption(i) {
			t.Fatalf("暂停菜单按钮 %d 的中心没有命中自己", i)
		}
	}

	if _, ok := hitTestPause(0, 0); ok {
		t.Fatal("按钮之外的点击不应命中暂停菜单选项")
	}
}

func TestTogglePause(t *testing.T) {
	g := newTestGame()
	title := newTitleScene()
	g.scene = title

	g.togglePause()
	p, ok := g.scene.(*pauseScene)
	if !ok {
		t.Fatalf("按 Esc 应打开暂停菜单, 实际 %T", g.scene)
	}
	if p.prev != title {
		t.Fatal("暂停菜单应保留原来的画面")
	}

	g.togglePause()
	if g.scene != title {
		t.Fatalf("再次按 Esc 应回到原来的画面, 实际 %T", g.scene)
	}
}

func TestPauseMenuActions(t *testing.T) {
	s := newPauseScene(newTitleScene())
	g := newTestGame()
	g.scene = s

	if s.selected != pauseOptionMainMenu {
		t.Fatalf("默认应高亮返回主界面, 实际 %v", s.selected)
	}

	// 左右切换选项。
	g.input.menuDelta = 1
	if err := s.Update(g); err != nil {
		t.Fatal(err)
	}
	if s.selected != pauseOptionQuit {
		t.Fatalf("向右应切到退出游戏, 实际 %v", s.selected)
	}

	// 点击返回主界面：回到标题画面，并保留当前难度。
	g.difficulty = DifficultyHard
	r := pauseButtonRect(int(pauseOptionMainMenu))
	g.input.menuDelta = 0
	g.input.hasPressPos = true
	g.input.pressX, g.input.pressY = r.X+r.W/2, r.Y+r.H/2
	if err := s.Update(g); err != nil {
		t.Fatal(err)
	}
	title, ok := g.scene.(*titleScene)
	if !ok {
		t.Fatalf("选择返回主界面后应进入标题画面, 实际 %T", g.scene)
	}
	if title.selected != DifficultyHard {
		t.Fatalf("返回主界面后应保留难度, 实际 %v", title.selected)
	}

	// 键盘确认退出游戏 → 退出整个程序。
	g.scene = s
	s.selected = pauseOptionMainMenu
	g.input.hasPressPos = false
	g.input.menuDelta = 1
	g.input.jumpPressed = false
	if err := s.Update(g); err != nil {
		t.Fatal(err)
	}
	if s.selected != pauseOptionQuit {
		t.Fatalf("向右应切到退出游戏, 实际 %v", s.selected)
	}
	g.input.menuDelta = 0
	g.input.jumpPressed = true
	if err := s.Update(g); err != ebiten.Termination {
		t.Fatalf("确认退出游戏应返回 Termination, 实际 %v", err)
	}
}

func TestGameOverMenuLayout(t *testing.T) {
	if numGameOverOptions < 2 {
		t.Fatalf("失败菜单至少需要两个选项, 实际 %d", numGameOverOptions)
	}

	prevRight := 0.0
	for i := 0; i < numGameOverOptions; i++ {
		r := gameOverButtonRect(i)
		if r.X < prevRight {
			t.Fatalf("失败菜单按钮 %d 与前一个按钮重叠", i)
		}
		if r.X < 0 || r.Right() > ScreenWidth || r.Y < 0 || r.Bottom() > ScreenHeight {
			t.Fatalf("失败菜单按钮 %d 超出画面: x=%v..%v y=%v..%v", i, r.X, r.Right(), r.Y, r.Bottom())
		}
		prevRight = r.Right()

		if o, ok := hitTestGameOver(r.X+r.W/2, r.Y+r.H/2); !ok || o != gameOverOption(i) {
			t.Fatalf("失败菜单按钮 %d 的中心没有命中自己", i)
		}
	}

	if _, ok := hitTestGameOver(0, 0); ok {
		t.Fatal("按钮之外的点击不应命中失败菜单选项")
	}
}

func TestGameOverMenuConfirm(t *testing.T) {
	s := newGameOverScene(newTestPlayScene(1), CauseCrash)
	if s.selected != gameOverRestart {
		t.Fatalf("默认应高亮重新开始, 实际 %v", s.selected)
	}

	// 键盘确认当前高亮的选项。
	if o, ok := s.confirm(Input{jumpPressed: true}); !ok || o != gameOverRestart {
		t.Fatalf("键盘应确认重新开始, 实际 %v (ok=%v)", o, ok)
	}

	// 点击 QUIT 按钮直接确认退出。
	r := gameOverButtonRect(int(gameOverQuit))
	in := Input{hasPressPos: true, pressX: r.X + r.W/2, pressY: r.Y + r.H/2}
	if o, ok := s.confirm(in); !ok || o != gameOverQuit {
		t.Fatalf("点击 QUIT 应确认退出, 实际 %v (ok=%v)", o, ok)
	}

	// 点空白处不确认任何选项。
	if _, ok := s.confirm(Input{hasPressPos: true}); ok {
		t.Fatal("按钮之外的点击不应确认任何选项")
	}
}

func TestGameOverMenuQuit(t *testing.T) {
	s := newGameOverScene(newTestPlayScene(1), CauseCrash)
	s.ticks = restartDelay
	g := newTestGame()
	g.scene = s

	g.input.menuDelta = 1
	if err := s.Update(g); err != nil {
		t.Fatal(err)
	}
	if s.selected != gameOverQuit {
		t.Fatalf("向右应切到退出, 实际 %v", s.selected)
	}

	g.input.menuDelta = 0
	g.input.jumpPressed = true
	if err := s.Update(g); err != ebiten.Termination {
		t.Fatalf("确认退出应返回 Termination, 实际 %v", err)
	}
}

func TestScrollSpeedRampsLogarithmically(t *testing.T) {
	if got := DifficultyNormal.SpeedAt(0); got != ScrollSpeed {
		t.Fatalf("开局速度 %v, 期望 %v", got, ScrollSpeed)
	}

	prev := DifficultyNormal.SpeedAt(0)
	for ticks := 100; ticks <= 20000; ticks += 100 {
		cur := DifficultyNormal.SpeedAt(ticks)
		if cur < prev {
			t.Fatalf("速度不应随时间下降: %d tick 时 %v < %v", ticks, cur, prev)
		}
		if cur > ScrollSpeedMax {
			t.Fatalf("%d tick 时速度 %v 超过上限 %v", ticks, cur, ScrollSpeedMax)
		}
		prev = cur
	}

	// 对数增长：同样长的存活区间，越靠后增量越小。
	early := DifficultyNormal.SpeedAt(1200) - DifficultyNormal.SpeedAt(0)
	late := DifficultyNormal.SpeedAt(2400) - DifficultyNormal.SpeedAt(1200)
	if late >= early {
		t.Fatalf("增速应逐渐放缓: 前 1200 tick 增加 %v, 后 1200 tick 增加 %v", early, late)
	}

	// 存活再久也不会超过上限。
	if got := DifficultyNormal.SpeedAt(1_000_000); got != ScrollSpeedMax {
		t.Fatalf("超长时间存活后速度应为上限 %v, 实际 %v", ScrollSpeedMax, got)
	}
}

func TestPipeFieldSpeedsUpOverTime(t *testing.T) {
	f := NewPipeField(11, DifficultyNormal)
	f.autoSpawn = false

	pipe := f.Pipes()[0]
	f.Update(0)
	early := ScreenWidth - pipe.X

	// 让整片管子区域已经「存活」很久，再生成一根新管子观察它的速度。
	f.pipes = nil
	f.ticks = 20000
	f.spawn()
	latePipe := f.Pipes()[0]
	f.Update(0)
	late := ScreenWidth - latePipe.X

	if late <= early {
		t.Fatalf("长时间存活后管子应移动更快: 开局 %v 像素/tick, 后期 %v 像素/tick", early, late)
	}
	if late > ScrollSpeedMax {
		t.Fatalf("后期速度 %v 超过上限 %v", late, ScrollSpeedMax)
	}
}

func TestPipeFieldCollides(t *testing.T) {
	f := NewPipeField(3, DifficultyNormal)
	f.autoSpawn = false
	p := f.Pipes()[0]

	tests := []struct {
		name string
		body Rect
		want bool
	}{
		{"撞到上半根管子", Rect{X: p.X + 1, Y: p.GapY - 10, W: 10, H: 10}, true},
		{"撞到下半根管子", Rect{X: p.X + 1, Y: p.GapY + PipeGapHeight + 5, W: 10, H: 10}, true},
		{"从空隙中穿过", Rect{X: p.X + 1, Y: p.GapY + 5, W: 10, H: 10}, false},
		{"还在管子左侧", Rect{X: p.X - 20, Y: p.GapY - 10, W: 10, H: 10}, false},
		{"在管子右侧", Rect{X: p.X + PipeWidth + 1, Y: p.GapY - 10, W: 10, H: 10}, false},
	}

	for _, tt := range tests {
		if got := f.Collides(tt.body); got != tt.want {
			t.Errorf("%s: Collides() = %v, 期望 %v", tt.name, got, tt.want)
		}
	}
}

func TestScriptValid(t *testing.T) {
	for _, tt := range []struct {
		name string
		d    Difficulty
	}{
		{"普通", DifficultyNormal},
		{"困难", DifficultyHard},
	} {
		if err := validateScript(gameScript, TuningFor(tt.d)); err != nil {
			t.Errorf("%s难度剧本不合法: %v", tt.name, err)
		}
	}
}

func TestScriptPlaysThrough(t *testing.T) {
	s := newTestPlayScene(1)
	s.director = newDirector(gameScript)
	s.director.Start(s)

	seen := map[string]bool{}
	for i := 0; i < 30000 && !s.director.Done(); i++ {
		s.pipes.Update(PlayerX)
		s.director.Update(s)
		speed := s.pipes.Speed()
		if s.director.RunMode() {
			speed = min(max(speed, RunMinSpeed), RunMaxSpeed)
		}
		s.ground.Update(speed)
		s.run.Update(speed, PlayerX)
		s.lava.Update()
		seen[s.director.ActName()] = true
	}
	if !s.director.Done() {
		t.Fatalf("剧本 30000 tick 内没有播完, 当前 %s", s.director.ActName())
	}

	// 让已经排出的管子全部飞过角色，分数应当等于剧本里的管子总数。
	for i := 0; i < 2000 && len(s.pipes.Pipes()) > 0; i++ {
		s.pipes.Update(PlayerX)
	}

	if got, want := s.pipes.Score(), scriptPipeCount(gameScript); got != want {
		t.Fatalf("通关分数 %d, 期望剧本里的 %d 根管子", got, want)
	}
	if got, want := s.run.Score(), scriptRunHazardCount(gameScript); got != want {
		t.Fatalf("奔跑段得分 %d, 期望剧本里的 %d 块岩石", got, want)
	}
	if len(s.pipes.Pipes()) != 0 {
		t.Fatalf("结束后不应残留管子, 实际 %d 根", len(s.pipes.Pipes()))
	}
	if len(seen) != len(gameScript) {
		t.Fatalf("应当经过全部 %d 幕, 实际 %d 幕", len(gameScript), len(seen))
	}
}

func scriptPipeCount(acts []Act) int {
	n := 0
	for _, a := range acts {
		for _, b := range a.Beats {
			if b.Pattern == nil {
				continue
			}
			reps := b.Repeats
			if reps <= 0 {
				reps = 1
			}
			n += len(b.Pattern.Pipes) * reps
		}
	}
	return n
}

func scriptRunHazardCount(acts []Act) int {
	n := 0
	for _, a := range acts {
		for _, b := range a.Beats {
			if b.Run == nil {
				continue
			}
			reps := b.Repeats
			if reps <= 0 {
				reps = 1
			}
			n += len(b.Run.Hazards) * reps
		}
	}
	return n
}

func TestPipeFieldQueuesPattern(t *testing.T) {
	f := newPipeField(1, DifficultyNormal)
	f.Queue(patternWarmup, TuningFor(DifficultyNormal), 1)

	// 队列空了就说明这一组管子全部排出去了。
	seen := map[*Pipe]bool{}
	spawned := 0
	lastTwo := make([]*Pipe, 0, 2)
	for i := 0; i < 600 && !f.CanQueue(); i++ {
		f.Update(0)
		for _, p := range f.Pipes() {
			if seen[p] {
				continue
			}
			seen[p] = true
			spawned++
			lastTwo = append(lastTwo, p)
		}
	}

	if !f.CanQueue() {
		t.Fatal("队列应当已经排空")
	}
	if spawned != len(patternWarmup.Pipes) {
		t.Fatalf("应当排出 %d 根管子, 实际 %d", len(patternWarmup.Pipes), spawned)
	}

	for i, p := range lastTwo {
		if math.Abs(p.GapSize-170) > 1e-9 {
			t.Fatalf("第 %d 根缝隙高度 %v, 期望 170", i, p.GapSize)
		}
	}
	if n := len(lastTwo); n >= 2 {
		if got := math.Abs(lastTwo[n-2].X - lastTwo[n-1].X); math.Abs(got-340) > ScrollSpeed*2 {
			t.Fatalf("相邻两根的间距 %.1f, 期望约 340", got)
		}
	}
}

func TestPipeWaveMovesGap(t *testing.T) {
	p := &Pipe{X: 600, GapSize: 160, baseGapY: 80, GapY: 80, WaveAmp: 20, WaveLen: 200}
	start := p.GapY
	moved := false
	for i := 0; i < 100; i++ {
		p.UpdateWave(4)
		if math.Abs(p.GapY-start) > 1 {
			moved = true
		}
		if p.GapY < p.baseGapY-p.WaveAmp-1e-9 || p.GapY > p.baseGapY+p.WaveAmp+1e-9 {
			t.Fatalf("摇摆越界, GapY = %v", p.GapY)
		}
	}
	if !moved {
		t.Fatal("摇摆的管子空隙应当移动")
	}
}

func TestPipeFieldSubmergedPipesDoNotCollide(t *testing.T) {
	f := newPipeField(1, DifficultyNormal)
	f.pipes = []*Pipe{{X: 100, GapY: 100, GapSize: 150}}
	body := Rect{X: 101, Y: 260, W: 10, H: 10}

	if !f.Collides(body) {
		t.Fatal("没有熔岩时下半根管子应当参与碰撞")
	}
	f.SetSubmergedY(250)
	if f.Collides(body) {
		t.Fatal("被熔岩淹没的管身不应再参与碰撞")
	}
}

func TestDirectorCheckpoint(t *testing.T) {
	d := newDirector(gameScript)
	s := newTestPlayScene(1)
	d.Start(s)

	if _, ok := d.Checkpoint(); ok {
		t.Fatal("第一幕不应该有检查点，死了就从头开始")
	}

	d.act = 2
	act, ok := d.Checkpoint()
	if !ok || act != 2 {
		t.Fatalf("第三幕应当可以从第三幕重开, 实际 act=%d ok=%v", act, ok)
	}
	// 前两幕 = 29 根管子 + 7 块地面岩石（第一幕 3 块、第二幕 4 块）。
	if got, want := d.BaseScore(), 36; got != want {
		t.Fatalf("第三幕的起始分 %d, 期望前两幕的 %d 分", got, want)
	}
}

func TestLavaFloorKeepsGapOpen(t *testing.T) {
	s := newTestPlayScene(1)
	s.pipes.pipes = []*Pipe{{X: ScreenWidth, GapY: 100, GapSize: 140}}

	s.lava.Activate()
	s.lava.SetTarget(150, 1) // 想一口气涨到 150

	for i := 0; i < 600; i++ {
		floor := LavaRiseMinTop
		if b := s.pipes.NextGapBottom(s.player.X); b < ScreenHeight {
			if v := b + LavaGapClearance; v > floor {
				floor = v
			}
		}
		s.lava.SetFloor(floor)
		s.lava.Update()
	}

	gapBottom := 100.0 + 140.0
	if got := s.lava.Surface(); got < gapBottom+LavaGapClearance-1e-9 {
		t.Fatalf("熔岩面 %.1f 淹没了还需要穿越的缝隙 (下边缘 %.1f)", got, gapBottom)
	}
}

func TestHealthBurnBypassesShieldAndCools(t *testing.T) {
	h := NewHealth(3)
	h.AddShield(MaxShield)

	if !h.Burn() {
		t.Fatal("首次灼烧应当生效")
	}
	if got := h.ShieldCharges(); got != MaxShield {
		t.Fatalf("灼烧不应消耗护盾, 剩余 %d", got)
	}
	if got := h.HalfHearts(); got != 3*HalfHeartsPerHeart-LavaBurnDamage {
		t.Fatalf("灼烧后剩余 %d 颗半心", got)
	}
	if h.Burn() {
		t.Fatal("灼烧冷却期内不应再次生效")
	}
	for i := 0; i < LavaBurnTicks; i++ {
		h.Update()
	}
	if !h.Burn() {
		t.Fatal("冷却结束后应当可以再次灼烧")
	}
	if !h.Burning() {
		t.Fatal("灼烧后应当处于 Burning 状态")
	}
}
