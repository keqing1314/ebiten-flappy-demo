package game

import (
	"image/color"
	"math"
	"math/rand/v2"
	"strconv"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// playScene 是真正的游戏画面：菲比、管子、飞石、熔岩、道具、分数、血条都在这里。
type playScene struct {
	player *Player
	pipes  *PipeField
	rubble *RubbleField
	lava   *LavaRise
	health *Health
	ground Ground     // 铺满屏幕底部的地面
	embers *Embers    // 熔岩洞背景里飘动的余烬粒子
	rng    *rand.Rand // 道具生成用的随机数发生器
	ticks  int        // 场景已经运行了多少个 tick，用于制作闪烁动画

	// director 决定这一局什么时候排哪一组管子、什么时候换地面。
	director *Director
	// tuning 是当前难度的模式缩放（剧本本身与难度无关）。
	tuning Tuning
	// darkness 是熔岩洞的压暗程度（0~1），进场时逐渐加深。
	darkness float64
}

// newPlayScene 开始新的一局。
func newPlayScene(g *Game) *playScene {
	size := g.assets.Player.Bounds()

	// 用当前时间当随机种子，每一局的道具、管子位置都不一样。
	seed := uint64(time.Now().UnixNano())

	s := &playScene{
		player:   NewPlayer(float64(size.Dx()), float64(size.Dy())),
		pipes:    newPipeField(seed, g.difficulty),
		rubble:   NewRubbleField(),
		lava:     newLavaRise(),
		health:   NewHealth(MaxHearts),
		rng:      rand.New(rand.NewPCG(seed+1, seed>>1)),
		embers:   NewEmbers(seed + 2),
		tuning:   TuningFor(g.difficulty),
		director: newDirector(gameScript),
	}

	// 道具规则要参考血条、角色大小等状态，所以由场景告诉管子区域「这根管子要不要带道具」。
	s.pipes.spawnItem = s.pickItem
	// 飞石在管子生成时顺带投放，位置相对管子计算。
	s.pipes.spawnRubble = s.rubble.Spawn
	s.director.Start(s)
	return s
}

// enterAct 应用一幕的整体状态：换地面、跑幕级事件。
func (s *playScene) enterAct(a *Act) {
	s.ground.SetKind(a.Ground)
	if a.Enter != nil {
		a.Enter(s)
	}
}

// actName 返回当前幕的名字，供 HUD 显示。
func (s *playScene) actName() string {
	if s.director == nil {
		return ""
	}
	return s.director.ActName()
}

// checkpointAct 返回可以从哪一幕重开，以及是否存在这样的幕。
func (s *playScene) checkpointAct() (int, bool) {
	if s.director == nil {
		return 0, false
	}
	return s.director.Checkpoint()
}

// newPlaySceneFrom 从某一幕的第一拍开始新的一局（检查点重开）。
func newPlaySceneFrom(g *Game, act int) *playScene {
	s := newPlayScene(g)
	if act <= 0 || act >= len(gameScript) || s.director == nil {
		return s
	}

	s.director.StartAct(s, act)
	// 检查点重开不该再播一遍洞口滑入动画。
	s.ground.JumpToKind(gameScript[act].Ground)
	// 分数退回本幕开头，避免「从中间重开反而分数更高」。
	s.pipes.score = s.director.BaseScore()
	s.rubble.Clear()
	return s
}

// Update 推进一个 tick 的游戏逻辑。
func (s *playScene) Update(g *Game) error {
	s.ticks++
	s.health.Update()

	// 1. 处理输入：按一次跳一次。
	if g.input.JumpJustPressed() {
		s.player.Jump()
		g.sfx.Jump()
	}

	// 2. 推进物理模拟与场景卷动。顺序很重要：
	//    先让角色运动，再让管子运动并判定碰撞，保证两者用的是同一时刻的状态。
	s.player.Update()
	scoreBefore := s.pipes.Score()
	s.pipes.Update(s.player.X)
	score := s.pipes.Score()
	if score > scoreBefore {
		g.sfx.Score()
	}

	// 3. 导演决定这一拍要不要排新管子、要不要换幕。
	if s.director != nil {
		s.director.Update(s)
	}

	speed := s.pipes.Speed()
	s.ground.Update(speed)
	s.rubble.Update(speed)

	// 4. 熔岩的安全下限：不许淹没玩家还需要穿过的缝隙。
	//    这个约束让「熔岩什么时候能涨、能涨多高」随局面自动成立，不需要人工校验每一拍。
	if s.lava.Active() {
		floor := LavaRiseMinTop
		if bottom := s.pipes.NextGapBottom(s.player.X); bottom < ScreenHeight {
			if v := bottom + LavaGapClearance; v > floor {
				floor = v
			}
		}
		s.lava.SetFloor(floor)
		s.pipes.SetSubmergedY(s.lava.Surface())
		s.embers.SetSurface(s.lava.Surface())
	} else {
		s.pipes.SetSubmergedY(0)
		s.embers.SetSurface(GroundTop)
	}
	s.lava.Update()

	s.embers.Update(s.ground.LavaStart(), s.ground.HasLava())
	s.updateDarkness()

	// 洞口还露在画面里时（过渡期）保持干净：清掉已经进入熔岩区域的障碍物。
	// 暂停生成由导演负责，这里只负责「已经存在」的管子。
	if s.ground.Transitioning() {
		s.pipes.TrimFrom(s.ground.LavaStart())
	}

	// 5. 拾取道具：道具浮在空隙中心，角色经过时自动拾取。
	//    先处理拾取再判定碰撞，这样刚捡到的头盔能立刻挡住同一 tick 的碰撞，
	//    缩小道具也会让本 tick 的碰撞盒立刻变小。
	for _, kind := range s.pipes.CollectItems(s.player.Rect()) {
		if sp := itemSpecOf(kind); sp != nil {
			sp.Apply(s)
		}
	}

	// 6. 与地面 / 熔岩接触：地面是实心的，角色会被托住，不会陷进去。
	//    普通地面可以安全站立；熔岩地面会持续扣血；
	//    上涨的熔岩还会把角色往上托（但会灼烧），所以它既是地板也是威胁。
	body := s.player.Rect()
	hurt := false
	burned := false

	floorY := GroundTop
	if s.lava.Active() {
		floorY = s.lava.Surface()
	}
	if body.Bottom() > floorY {
		s.player.Y = floorY - body.H
		s.player.VelY = 0
		s.player.Grounded = true
		body = s.player.Rect()

		if s.lava.Active() {
			burned = true
		} else if s.ground.KindAt(body.X+body.W/2) == GroundLava {
			// 只有角色脚下的地面已经是熔岩时才会受伤。
			hurt = true
		}
	}

	// 7. 受伤判定：撞到管子 / 飞石、顶到天花板也会扣一次血
	//    （有头盔时先消耗头盔的免疫次数，不扣心血）。
	if s.pipes.Collides(body) || s.rubble.Collides(body) {
		hurt = true
	}
	if body.Y < 0 {
		// 把角色贴回屏幕内，否则角色会有一半留在画面外，
		// 而且结束画面上「定格」的角色也会被裁掉一半。
		s.player.Y = 0
		s.player.VelY = 0
		hurt = true
	}

	// Hurt 在无敌时间内会返回 false：一次碰撞只会造成一次伤害，不会连续掉血。
	// 灼烧有自己更短的冷却，并且不消耗护盾，两条路径各自结算。
	cause := CauseCrash
	if burned {
		cause = CauseLava
	}

	dead := false
	if hurt && s.health.Hurt() {
		dead = dead || s.health.Dead()
		if !dead {
			g.sfx.Hurt()
		}
	}
	if burned && s.health.Burn() {
		dead = dead || s.health.Dead()
		if !dead {
			g.sfx.Hurt()
		}
	}

	if dead {
		// 最后一击不再播受伤音效，换成死亡音效，避免两个声音叠在一起。
		g.sfx.Die()
		g.recordBest(score)
		g.switchTo(newGameOverScene(s, cause))
		return nil
	}

	// 8. 整张剧本播完 = 通关。
	if s.director != nil && s.director.Done() {
		g.recordBest(score)
		g.switchTo(newClearScene(s))
		return nil
	}

	return nil
}

// updateDarkness 让熔岩洞的压暗程度平滑变化。
func (s *playScene) updateDarkness() {
	target := 0.0
	if s.ground.HasLava() {
		target = 1
	}
	step := 1.0 / CaveDarkFadeTicks
	switch {
	case s.darkness < target:
		s.darkness = math.Min(target, s.darkness+step)
	case s.darkness > target:
		s.darkness = math.Max(target, s.darkness-step)
	}
}

func (s *playScene) Draw(g *Game, screen *ebiten.Image) {
	s.drawWorld(g, screen)
	s.drawDarkness(screen)

	// 分数显示在顶部中央，幕名在分数下方，血条（以及头盔）在左上角。
	drawTextCentered(screen, strconv.Itoa(s.pipes.Score()), g.fontLarge, 12, color.White)
	if name := s.actName(); name != "" {
		drawTextCentered(screen, name, g.fontSmall, 50, color.White)
	}
	s.drawHearts(g, screen)
	s.drawShield(g, screen)

	if g.debug {
		s.drawDebug(screen)
	}
}

// drawDarkness 把熔岩洞压暗，只留角色周围一块亮区。
// 用四块矩形拼出一个「灯箱」，比逐像素做径向遮罩便宜得多，也更符合像素风。
func (s *playScene) drawDarkness(screen *ebiten.Image) {
	if s.darkness <= 0.01 {
		return
	}
	alpha := uint8(CaveDarkAlpha * s.darkness * 255)
	if alpha == 0 {
		return
	}

	body := s.player.Rect()
	cx, cy := body.X+body.W/2, body.Y+body.H/2
	const litW, litH = 260.0, 200.0

	left := math.Max(cx-litW/2, 0)
	right := math.Min(cx+litW/2, ScreenWidth)
	top := math.Max(cy-litH/2, 0)
	bottom := math.Min(cy+litH/2, ScreenHeight)

	dark := color.RGBA{A: alpha}
	vector.FillRect(screen, 0, 0, ScreenWidth, float32(top), dark, false)
	vector.FillRect(screen, 0, float32(bottom), ScreenWidth, float32(ScreenHeight-bottom), dark, false)
	vector.FillRect(screen, 0, float32(top), float32(left), float32(bottom-top), dark, false)
	vector.FillRect(screen, float32(right), float32(top), float32(ScreenWidth-right), float32(bottom-top), dark, false)
}

// drawWorld 只绘制「游戏世界」本身（背景、管子、道具、角色），不画 HUD。
// 游戏结束画面会复用它，把失败那一刻的画面定格在背景上。
// cloudSpec 描述一层云的视差参数。
type cloudSpec struct {
	kind    int     // 用哪张云朵贴图
	scale   float64 // 缩放比例
	y       float64 // 云层顶部 y
	spacing float64 // 同一层云的间距
	speed   float64 // 相对世界卷动的比例，越小表示越远
}

// cloudSpecs 是天空里三层云：越靠上越远、飘得越慢。
// 云层整体压在 HUD 下面（最上面一层从 y = 70 开始），不会挡住分数和关卡文字。
var cloudSpecs = []cloudSpec{
	{kind: 0, scale: 1, y: 70, spacing: 232, speed: 0.16},
	{kind: 1, scale: 1, y: 112, spacing: 306, speed: 0.26},
	{kind: 1, scale: 0.8, y: 154, spacing: 384, speed: 0.36},
}

func (s *playScene) drawWorld(g *Game, screen *ebiten.Image) {
	drawBackground(screen, g.assets.Sky)
	s.drawClouds(g, screen)
	// 熔岩区域会从右侧逐渐揭开熔岩洞背景；边界和地面共用同一个 lavaStart。
	s.ground.DrawCaveBackground(screen, g.assets.Cave)
	s.embers.Draw(screen)
	for _, p := range s.pipes.Pipes() {
		// 熔岩洞里的障碍物换成石钟乳 / 石笋，和背景、地面风格保持一致。
		if s.ground.KindAt(p.X+PipeWidth/2) == GroundLava {
			p.DrawCave(screen, g.assets.StalactiteTip)
		} else {
			p.Draw(screen, g.assets.Wall)
		}
		if it := p.Item(); it != nil {
			it.Draw(screen, itemImage(g.assets, it.Kind))
		}
	}
	for _, r := range s.rubble.Items() {
		r.Draw(screen)
	}
	// 地面画在管子之后，盖住伸进地面的那一段；
	// 上涨的熔岩再盖住地面和已经被淹没的管子，所以它必须画在地面之后。
	s.ground.Draw(screen, g.assets.GroundNormal, g.assets.GroundLava, g.assets.LavaEdge, g.assets.LavaFlames)
	s.lava.Draw(screen, g.assets.GroundLava, g.assets.LavaFlames, s.ground.Offset())
	// 路牌和角色再依次画上去。
	s.drawLevelSign(g, screen)
	s.player.Draw(screen, s.playerImage(g), s.playerAlpha())
}

// drawClouds 在天空上画三层视差滚动的云。
// 云画在洞窟背景之前，所以进入熔岩洞后会被洞窟挡住，只在左侧天空还露着时可见。
func (s *playScene) drawClouds(g *Game, screen *ebiten.Image) {
	if len(g.assets.Clouds) == 0 {
		return
	}

	offset := s.ground.Offset()
	for _, c := range cloudSpecs {
		if c.kind >= len(g.assets.Clouds) {
			continue
		}
		drawCloudLayer(screen, g.assets.Clouds[c.kind], c.scale, c.y, c.spacing, c.speed, offset)
	}
}

// 路牌木牌上的文字区域（相对贴图左上角）。
const (
	signBoardX = 10.0
	signBoardY = 10.0
	signBoardW = 60.0
	signBoardH = 16.0

	// levelSignGap 是路牌和焦黑过渡带之间的留白，让玩家在进入熔岩前提前看到提示。
	levelSignGap = 76.0
)

// drawLevelSign 在熔岩入口前画一块指向第二关的路牌。
// 路牌和熔岩边界一起向左滚动，玩家会先看到提示，再走进熔岩区域。
func (s *playScene) drawLevelSign(g *Game, screen *ebiten.Image) {
	if !s.ground.HasLava() {
		return
	}

	sign := g.assets.Signpost
	signW := float64(sign.Bounds().Dx())
	signH := float64(sign.Bounds().Dy())
	edgeW := float64(g.assets.LavaEdge.Bounds().Dx())
	x := s.ground.LavaStart() - edgeW - levelSignGap - signW
	if x+signW < 0 || x > ScreenWidth {
		return
	}

	y := GroundTop - signH
	label := "ACT 3"
	if s.director != nil {
		label = "ACT " + strconv.Itoa(s.director.ActIndex()+1)
	}

	drawSprite(screen, sign, x, y)
	drawTextCenteredIn(screen, label, g.fontTiny,
		Rect{X: x + signBoardX, Y: y + signBoardY, W: signBoardW, H: signBoardH},
		color.RGBA{R: 0x40, G: 0x22, B: 0x0c, A: 0xff})
}

// playerImage 返回当前姿态对应的贴图。
// 踩在地面上时播放 14 帧奔跑循环——世界在向左滚动，看起来就像角色沿着地面奔跑；
// 离地后换回按竖直速度选帧的飞行姿态，动作始终和运动同步。
func (s *playScene) playerImage(g *Game) *ebiten.Image {
	if s.player.Grounded && len(g.assets.PlayerRunFrames) > 0 {
		frames := g.assets.PlayerRunFrames
		return frames[RunFrame(s.ticks, len(frames))]
	}
	frames := g.assets.PlayerFrames
	return frames[s.player.Frame(len(frames))]
}

// playerAlpha 让角色在受伤后的无敌时间内闪烁，
// 提示玩家「这段时间里再撞到东西也不会掉血」。
func (s *playScene) playerAlpha() float64 {
	// 每 4 个 tick 切换一次透明度，比整段时间都半透明更容易被注意到。
	flashing := s.health.Invulnerable() || s.health.Burning()
	if !s.health.Dead() && flashing && (s.ticks/4)%2 == 0 {
		return 0.35
	}
	return 1
}

// drawHearts 在左上角画出血条：满心显示完整图标，只剩半颗心时显示半心图标，
// 已经失去的槽位用半透明图标占位。
func (s *playScene) drawHearts(g *Game, screen *ebiten.Image) {
	for i := 0; i < s.health.Max(); i++ {
		img := g.assets.Heart
		alpha := 1.0
		switch remaining := s.health.HalfHearts() - i*HalfHeartsPerHeart; {
		case remaining <= 0:
			// 空槽位画得淡一些，玩家一眼就能数出还剩几颗心。
			alpha = 0.25
		case remaining == 1:
			img = g.assets.HeartHalf
		}

		// 满心和半心贴图尺寸、留白完全一致，直接等比缩放到 HUD 尺寸即可。
		scale := HeartSize / float64(img.Bounds().Dy())
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(HeartMarginX+float64(i)*(HeartSize+HeartGap), HeartMarginY)
		if alpha < 1 {
			op.ColorScale.ScaleAlpha(float32(alpha))
		}
		screen.DrawImage(img, op)
	}
}

// drawShield 把头盔画在血条后面：免疫次数越少图标越淡，用完就消失。
func (s *playScene) drawShield(g *Game, screen *ebiten.Image) {
	charges := s.health.ShieldCharges()
	if charges <= 0 {
		return
	}

	// 紧跟在最后一颗心后面。头盔贴图留白多，画布要放大一些，图案才和心一样大。
	x := HeartMarginX + float64(s.health.Max())*(HeartSize+HeartGap)
	alpha := 0.25 + 0.75*float64(charges)/float64(MaxShield)
	drawSpriteScaled(screen, g.assets.ItemHelmet, x, HeartMarginY+ShieldIconOffsetY, ShieldIconSize, alpha)
}

// drawDebug 在调试模式下显示所有碰撞盒和熔岩面的位置。
func (s *playScene) drawDebug(screen *ebiten.Image) {
	pipeColor := color.RGBA{R: 0xff, A: 0xff}
	playerColor := color.RGBA{G: 0xff, A: 0xff}
	groundColor := color.RGBA{R: 0xff, G: 0xc0, A: 0xff}
	rubbleColor := color.RGBA{R: 0xff, G: 0x88, A: 0xff}

	for _, p := range s.pipes.Pipes() {
		strokeRect(screen, p.TopRect(), pipeColor)
		strokeRect(screen, p.BottomRect(), pipeColor)
	}
	for _, r := range s.rubble.Items() {
		strokeRect(screen, r.Rect(), rubbleColor)
	}
	strokeRect(screen, s.player.Rect(), playerColor)
	strokeRect(screen, Rect{X: 0, Y: GroundTop, W: ScreenWidth, H: GroundHeight}, groundColor)

	if s.lava.Active() {
		// 红线是熔岩面：一眼看出熔岩涨到了哪里。
		vector.FillRect(screen, 0, float32(s.lava.Surface()), ScreenWidth, 1,
			color.RGBA{R: 0xff, A: 0xc0}, false)
	}
}
