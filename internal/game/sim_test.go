package game

import (
	"fmt"
	"math"
	"testing"
)

// TestAutopilotSurvivesScript 用一个很笨的自动驾驶跑完整张剧本。
//
// 它只做一件事：一直朝「下一根管子的空隙中心」飞，空隙中心偏低就拍翅膀。
// 如果连它都能无伤跑完，说明剧本里不存在「来不及调整」的死局。
// 这个测试同时覆盖了飞石通道和熔岩上涨——它们都必须给自动驾驶留出活路。
//
// 只在普通难度下跑：困难模式的速度上限是 7 px/tick，这个「拍到底再落到底」的
// 简单控制器跟不上摇摆的缝隙，但人类可以。困难模式的几何可行性由
// validateScript（按 7 px/tick 的上限校验）覆盖。
func TestAutopilotSurvivesScript(t *testing.T) {
	for _, d := range []Difficulty{DifficultyNormal} {
		s := &playScene{
			player: NewPlayer(77, 75),
			pipes:  newPipeField(99, d),
			rubble: NewRubbleField(),
			lava:   newLavaRise(),
			health: NewHealth(99),
			embers: NewEmbers(1),
			tuning: TuningFor(d),
		}
		s.pipes.spawnRubble = s.rubble.Spawn
		s.director = newDirector(gameScript)
		s.director.Start(s)

		trace := make([]string, 0, 40)
		i := 0
		for ; i < 30000 && !s.director.Done(); i++ {
			jump, target := autopilotJump(s)
			trace = append(trace, fmt.Sprintf("t=%d center=%.1f target=%.1f v=%.1f jump=%v act=%s", i, s.player.Y+s.player.H/2, target, s.player.VelY, jump, s.director.ActName()))
			if len(trace) > 40 {
				trace = trace[1:]
			}
			if jump {
				if s.director.RunMode() {
					s.player.JumpWith(RunJumpVelocity)
				} else {
					s.player.Jump()
				}
			}
			s.player.Update()
			s.pipes.Update(s.player.X)
			s.director.Update(s)

			speed := s.pipes.Speed()
			if s.director.RunMode() {
				speed = min(max(speed, RunMinSpeed), RunMaxSpeed)
			}
			s.ground.Update(speed)
			s.rubble.Update(speed)
			s.run.Update(speed, s.player.X)

			if s.lava.Active() {
				floor := LavaRiseMinTop
				if b := s.pipes.NextGapBottom(s.player.X); b < ScreenHeight {
					if v := b + LavaGapClearance; v > floor {
						floor = v
					}
				}
				s.lava.SetFloor(floor)
				s.pipes.SetSubmergedY(s.lava.Surface())
			}
			s.lava.Update()

			body := s.player.Rect()
			floorY := GroundTop
			if s.lava.Active() {
				floorY = s.lava.Surface()
			}
			if body.Bottom() > floorY {
				s.player.Y = floorY - body.H
				s.player.VelY = 0
				s.player.Grounded = true
				body = s.player.Rect()
			}
			if body.Y < 0 {
				s.player.Y = 0
				s.player.VelY = 0
				body = s.player.Rect()
			}

			if s.pipes.Collides(body) {
				t.Fatalf("%s: 自动驾驶在 tick %d（%s）撞到了管子\ncenter=%.1f velY=%.2f body=%.0f..%.0f\n%s\n%s",
					d.Name(), i, s.director.ActName(),
					s.player.Y+s.player.H/2, s.player.VelY, body.Y, body.Bottom(),
					describePipes(s), joinTrace(trace))
			}
			if s.rubble.Collides(body) {
				t.Fatalf("%s: 自动驾驶在 tick %d（%s）撞到了飞石\ncenter=%.1f velY=%.2f\n%s\n%s",
					d.Name(), i, s.director.ActName(),
					s.player.Y+s.player.H/2, s.player.VelY, describeRubble(s), joinTrace(trace))
			}
			if s.run.Collides(s.player.RunRect()) {
				t.Fatalf("%s: 自动驾驶在 tick %d（%s）撞到了地面岩石\ncenter=%.1f velY=%.2f\n%s",
					d.Name(), i, s.director.ActName(),
					s.player.Y+s.player.H/2, s.player.VelY, describeRun(s))
			}
		}

		if !s.director.Done() {
			t.Fatalf("%s: 剧本没有播完，停在 %s", d.Name(), s.director.ActName())
		}
		t.Logf("%s: 剧本用时 %d tick（约 %.0f 秒）", d.Name(), i, float64(i)/TPS)
		// 熔岩应当真的涨起来过（而不是被安全下限一直压在地面）。
		if got := s.lava.Surface(); got >= GroundTop-60 {
			t.Fatalf("%s: 熔岩只涨到 %.1f，剧本设计的目标是 %.0f 附近", d.Name(), got, LavaRiseMinTop)
		}
	}
}

// describePipes 在测试失败时把当前屏幕上的管子打印出来，方便定位是哪一根。
func describePipes(s *playScene) string {
	out := "pipes:"
	for _, p := range s.pipes.Pipes() {
		out += fmt.Sprintf(" x=%.0f gap=%.0f..%.0f", p.X, p.GapY, p.GapY+p.gap())
	}
	return out
}

func describeRubble(s *playScene) string {
	out := "rubble:"
	for _, r := range s.rubble.Items() {
		out += fmt.Sprintf(" x=%.0f y=%.0f..%.0f", r.X, r.Y, r.Y+r.H)
	}
	return out
}

func describeRun(s *playScene) string {
	out := "run:"
	for _, h := range s.run.Items() {
		out += fmt.Sprintf(" x=%.0f..%.0f h=%.0f grounded=%v", h.X, h.X+h.W, h.H, s.player.Grounded)
	}
	return out
}

func joinTrace(trace []string) string {
	out := "trace:"
	for _, line := range trace {
		out += "\n  " + line
	}
	return out
}

// autopilotJump 决定这一 tick 要不要拍翅膀。
//
// 飞向下一个空隙中心：当角色滑到中心下方 22px 且正在下落时拍一次。
// 一次拍翅约爬升 50px，所以上下摆动的范围是 [中心-28, 中心+22]，
// 只要缝隙不小于 140（容错 ±32.5）就不会碰到边缘。
func autopilotJump(s *playScene) (bool, float64) {
	center := s.player.Y + s.player.H/2

	// 奔跑段：只有踩在地上才能起跳。等岩石接近到角色右侧约 35px 时再跳，
	// 让跳跃的最高点落在「岩石从角色身下穿过」的那一刻。
	if s.director != nil && s.director.RunMode() {
		if !s.player.Grounded {
			return false, center
		}
		playerRight := s.player.X + s.player.W*s.player.Scale
		next := math.Inf(1)
		for _, h := range s.run.Items() {
			if h.X+h.W < s.player.X {
				continue
			}
			if h.X < next {
				next = h.X
			}
		}
		return next <= playerRight+35, center
	}

	target := 160.0

	for _, p := range s.pipes.Pipes() {
		if p.X+PipeWidth < s.player.X {
			continue
		}
		target = p.GapY + p.gap()/2
		if p.WaveAmp != 0 && p.WaveLen > 0 {
			// 摇摆的管子：瞄准「管子追上角色时」的空隙中心，而不是现在的位置。
			// 高手也是这么读的——看的是运动的轨迹，不是当前帧。
			speed := s.pipes.Speed()
			tCross := math.Max((p.X-(s.player.X+s.player.W))/speed, 0)
			advance := 2 * math.Pi * speed / p.WaveLen * tCross
			target = p.baseGapY + p.WaveAmp*math.Sin(p.WavePhase+advance) + p.gap()/2
		}
		break
	}

	// 飞石在附近时，把目标限制在它允许的一侧（上方或下方）。
	// 飞石比世界卷动更快，会从后面追上管子，所以不能只看「下一根管子之前的飞石」，
	// 否则等它跑到眼前时已经来不及下沉了。这里统一看前方 260px 内的飞石。
	const halfPlayer = 75.0 / 2
	for _, r := range s.rubble.Items() {
		if r.X+r.W < s.player.X-s.player.W || r.X > s.player.X+260 {
			continue
		}
		above := r.Y - halfPlayer - RubbleMargin - 28
		below := r.Y + RubbleH + halfPlayer + RubbleMargin + 28
		switch {
		case center >= below:
			target = math.Max(target, below)
		case center <= above:
			target = math.Min(target, above)
		case center > r.Y+r.H/2:
			target = below
		default:
			target = above
		}
	}

	return center > target+22 && s.player.VelY > 0, target
}
