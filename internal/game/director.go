package game

// 本文件是关卡导演：把「什么时候排哪一组管子、什么时候换地面」全部集中到一张剧本里。
//
// 场景只负责执行，导演负责决策。剧本见 script.go。
//
//	Act  = 一幕：决定地面类型、是否可以从这里重开、幕级事件
//	Beat = 一拍：排一组模式，或者一次纯过渡（Pattern == nil）
//
// 导演只有两个状态：正在排管 / 等屏幕清空。等清空这一步天然产生了「呼吸感」，
// 不需要给每拍单独写空窗时长。

// Beat 是一拍。
type Beat struct {
	Name string
	// Pattern 为 nil 时是纯过渡拍，只等上一组的管子离开、屏幕留出空窗。
	Pattern *Pattern
	// Run 不为 nil 时是奔跑拍：不排管子，只在地面排一排需要跳过去的岩石。
	// 这一拍开始前会等上一拍的管子全部通过角色，之后才允许落地奔跑。
	Run *RunPattern
	// Repeats 是这一拍连续排几组，0 视为 1。
	Repeats int
	// HoldTicks 大于 0 时，本拍至少持续这么多 tick（用于熔岩喷发这种「危险空拍」）。
	HoldTicks int
	// LavaTarget、LavaSpeed 大于 0 时，进入本拍就把熔岩目标设成它们。
	LavaTarget float64
	LavaSpeed  float64
	// Enter 在进入本拍时执行一次。
	Enter func(*playScene)
}

// Act 是一幕。
type Act struct {
	Name       string
	Ground     GroundKind
	Checkpoint bool
	Beats      []Beat
	// Enter 在进入本幕时执行一次（例如启动熔岩上涨）。
	Enter func(*playScene)
}

// Director 按顺序播放整张剧本。
type Director struct {
	acts     []Act
	act      int
	beat     int
	left     int // 当前这一拍还要排几组
	ticks    int // 当前这一拍已经持续了多少 tick
	finished bool
	// runLive 表示奔跑拍已经真正开始（上一拍的管子已经全部通过角色）。
	// 等待期间仍按飞行段处理，玩家可以用拍翅膀穿过最后几根管子。
	runLive bool
}

// newDirector 创建导演。真正开始播放要调用 Start。
func newDirector(acts []Act) *Director {
	return &Director{acts: acts}
}

// Start 从第一幕第一拍开始播放。
func (d *Director) Start(s *playScene) {
	d.finished = len(d.acts) == 0
	d.runLive = false
	if !d.finished {
		d.StartAct(s, 0)
	}
}

// StartAct 直接从某一幕的第一拍开始播放（检查点重开时用）。
func (d *Director) StartAct(s *playScene, i int) {
	if i < 0 || i >= len(d.acts) {
		return
	}
	d.act, d.beat, d.ticks = i, 0, 0
	d.finished = false
	d.runLive = false
	d.enterAct(s)
}

// Done 报告剧本是否已经播完（nil 导演视为播完，方便测试里的场景跳过它）。
func (d *Director) Done() bool {
	return d == nil || d.finished || len(d.acts) == 0
}

// ActName 返回当前幕的名字。
func (d *Director) ActName() string {
	if d == nil || d.act >= len(d.acts) {
		return ""
	}
	return d.acts[d.act].Name
}

// ActIndex 返回当前幕的下标。
func (d *Director) ActIndex() int { return d.act }

// RunMode 报告当前是否处在「只能跑跳、不能拍翅膀」的奔跑段。
// 等待上一拍管子通过时不返回 true，玩家仍然可以正常飞行。
func (d *Director) RunMode() bool {
	if d == nil || d.finished || !d.runLive || d.act >= len(d.acts) {
		return false
	}
	return d.acts[d.act].Beats[d.beat].Run != nil
}

// BaseScore 返回进入当前幕时「前面几幕一共多少根管子」。
// 检查点重开时用它把分数退回本幕开头，避免「从中间重开反而分数更高」。
func (d *Director) BaseScore() int {
	if d == nil {
		return 0
	}
	n := 0
	for i := 0; i < d.act && i < len(d.acts); i++ {
		for _, b := range d.acts[i].Beats {
			reps := b.Repeats
			if reps <= 0 {
				reps = 1
			}
			switch {
			case b.Pattern != nil:
				n += len(b.Pattern.Pipes) * reps
			case b.Run != nil:
				// 奔跑段的障碍也计分，检查点重开时要一起算进起始分。
				n += len(b.Run.Hazards) * reps
			}
		}
	}
	return n
}

// Checkpoint 返回可以从哪一幕重开，以及是否存在这样的幕。
func (d *Director) Checkpoint() (int, bool) {
	if d == nil {
		return 0, false
	}
	for i := d.act; i >= 0 && i < len(d.acts); i-- {
		if d.acts[i].Checkpoint {
			return i, true
		}
	}
	return 0, false
}

// Update 推进一拍。必须在管道更新之后调用：
// 本 tick 的碰撞判定用的是移动前的状态，导演只决定「下一组什么时候排」。
func (d *Director) Update(s *playScene) {
	if d.Done() || d.act >= len(d.acts) {
		return
	}

	// 洞口滑入期间不排任何障碍物，等洞口完全进来再继续。
	if s.ground.Transitioning() {
		s.pipes.SetSpawning(false)
		return
	}

	b := &d.acts[d.act].Beats[d.beat]

	// 奔跑拍要等上一拍的管子全部通过角色，之后才正式切换成跑跳模式。
	// 等待期间玩家仍然可以拍翅膀，不会被突然禁用的操作害死。
	if b.Run != nil {
		s.pipes.SetSpawning(false)
		if !d.runLive {
			if s.pipes.AnyAhead(s.player.X) {
				d.left = 1
				return
			}
			d.runLive = true
			d.left = 1
		}
	} else {
		d.runLive = false
		s.pipes.SetSpawning(true)
	}

	d.ticks++

	if d.left > 0 {
		switch {
		case b.Pattern == nil && b.Run == nil:
			// 纯过渡拍：内容瞬间排完，剩下交给 ready 判断空窗。
			d.left = 0
		case b.Run != nil:
			if s.run.CanQueue() {
				reps := b.Repeats
				if reps <= 0 {
					reps = 1
				}
				s.run.Queue(*b.Run, reps)
				d.left = 0
			}
		case s.pipes.CanQueue():
			reps := b.Repeats
			if reps <= 0 {
				reps = 1
			}
			s.pipes.Queue(*b.Pattern, s.tuning, reps)
			d.left = 0
		}
		return
	}

	if d.ready(s, b) {
		d.next(s)
	}
}

// ready 报告当前这一拍是否可以结束。
func (d *Director) ready(s *playScene, b *Beat) bool {
	if b.HoldTicks > 0 && d.ticks < b.HoldTicks {
		return false
	}
	if b.Run != nil {
		return s.run.Idle(s.player.X)
	}
	return s.pipes.Idle()
}

// next 推进到下一拍；本幕播完就进入下一幕；整张剧本播完就标记结束。
func (d *Director) next(s *playScene) {
	d.runLive = false
	if d.beat+1 < len(d.acts[d.act].Beats) {
		d.beat++
		d.enterBeat(s)
		return
	}
	if d.act+1 < len(d.acts) {
		d.act++
		d.enterAct(s)
		return
	}
	d.finished = true
}

func (d *Director) enterAct(s *playScene) {
	d.beat = 0
	s.enterAct(&d.acts[d.act])
	d.enterBeat(s)
}

func (d *Director) enterBeat(s *playScene) {
	b := &d.acts[d.act].Beats[d.beat]
	d.ticks = 0
	d.left = 0
	d.runLive = false
	if b.Pattern != nil || b.Run != nil {
		d.left = 1 // 这一拍的内容还没排出去
	}
	if b.LavaTarget > 0 && s.lava != nil {
		s.lava.SetTarget(b.LavaTarget, b.LavaSpeed)
	}
	if b.Enter != nil {
		b.Enter(s)
	}
}
