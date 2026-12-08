package game

import (
	"fmt"
	"math"
)

// 本文件是整张关卡剧本：四幕、每幕几拍、每拍用哪个模式。
//
// 所有数值都用像素 / 绝对屏幕 Y。调参时只改这里和 pattern.go 里的模式定义，
// 不要往场景或导演里加 if。
//
// 设计依据见 doc/design.md：角色高 75、一次拍翅约爬升 50px、持续爬升 3.1px/tick。

var (
	// ACT 1：天空。先让玩家学会节奏，再要求精准。
	patternWarmup = Pattern{
		Name: "warmup",
		Pipes: []PipeSpec{
			{Spacing: 340, Center: 160, Gap: 170},
			{Spacing: 340, Center: 155, Gap: 170},
			{Spacing: 340, Center: 170, Gap: 170},
		},
	}
	patternStairUp = Pattern{
		Name: "stairUp",
		Pipes: []PipeSpec{
			{Spacing: 280, Center: 115, Gap: 150},
			{Spacing: 280, Center: 140, Gap: 150},
			{Spacing: 280, Center: 165, Gap: 150},
			{Spacing: 280, Center: 190, Gap: 150},
		},
	}
	patternBreatheGap = Pattern{
		Name: "breatheGap",
		Pipes: []PipeSpec{
			{Spacing: 300, Center: 160, Gap: 155},
			{Spacing: 300, Center: 160, Gap: 140},
			{Spacing: 300, Center: 160, Gap: 155},
		},
	}

	// ACT 2：云层。开始要求读「整组」而不是单根。
	patternHiLo = Pattern{
		Name: "hiLo",
		Pipes: []PipeSpec{
			{Spacing: 340, Center: 110, Gap: 165},
			{Spacing: 340, Center: 200, Gap: 165},
		},
	}
	patternDoubleTight = Pattern{
		Name: "doubleTight",
		Pipes: []PipeSpec{
			{Spacing: 190, Center: 160, Gap: 150},
			{Spacing: 190, Center: 160, Gap: 140},
			{Spacing: 420, Center: 160, Gap: 150},
		},
	}
	patternSwaying = Pattern{
		Name: "swaying",
		Pipes: []PipeSpec{
			{Spacing: 300, Center: 160, Gap: 180, WaveAmp: 14, WaveLen: 360},
			{Spacing: 300, Center: 160, Gap: 180, WaveAmp: 14, WaveLen: 360},
			{Spacing: 300, Center: 160, Gap: 180, WaveAmp: 14, WaveLen: 360},
		},
	}

	// ACT 3：熔岩洞。窄缝 + 摇摆 + 横向飞石。
	patternCorridor = Pattern{
		Name: "corridor",
		Pipes: []PipeSpec{
			{Spacing: 260, Center: 130, Gap: 145},
			{Spacing: 260, Center: 190, Gap: 145},
			{Spacing: 260, Center: 130, Gap: 145},
			{Spacing: 260, Center: 190, Gap: 145},
			{Spacing: 260, Center: 130, Gap: 145},
		},
	}
	patternSwayStalac = Pattern{
		Name: "swayStalac",
		Pipes: []PipeSpec{
			{Spacing: 300, Center: 160, Gap: 180, WaveAmp: 14, WaveLen: 360},
			{Spacing: 300, Center: 160, Gap: 180, WaveAmp: 14, WaveLen: 360},
			{Spacing: 300, Center: 160, Gap: 180, WaveAmp: 14, WaveLen: 360},
		},
	}
	patternSqueeze = Pattern{
		Name: "squeeze",
		Pipes: []PipeSpec{
			{Spacing: 280, Center: 190, Gap: 145},
			{Spacing: 280, Center: 130, Gap: 145},
			{Spacing: 280, Center: 190, Gap: 145},
		},
	}
	patternRubbleRun = Pattern{
		Name: "rubbleRun",
		Pipes: []PipeSpec{
			{Spacing: 320, Center: 160, Gap: 200},
			// 飞石挂在第二根管子上：生成时位于前一根与它之间，压住上方通道。
			{Spacing: 320, Center: 190, Gap: 180, Rubble: []RubbleSpec{{OffsetPx: 160, Y: 100}}},
			{Spacing: 320, Center: 190, Gap: 180},
		},
	}
	patternRubbleGauntlet = Pattern{
		Name: "rubbleGauntlet",
		Pipes: []PipeSpec{
			{Spacing: 340, Center: 190, Gap: 160},
			// 两枚飞石上下夹出一条中心约 190 的通道，容差约 70px。
			{Spacing: 340, Center: 190, Gap: 160, Rubble: []RubbleSpec{
				{OffsetPx: 120, Y: 85},
				{OffsetPx: 260, Y: 275},
			}},
		},
	}

	// 奔跑段：天空/云层这两幕的收尾，角色落回草地，用跳跃越过一排岩石。
	// 岩石的高度和宽度都控制在一次跳跃能稳稳越过的范围内（见 Validate）。
	runMeadowDash = RunPattern{
		Name: "meadowDash",
		Hazards: []RunSpec{
			{Spacing: 260, W: 24, H: 22},
			{Spacing: 280, W: 26, H: 24},
			{Spacing: 260, W: 24, H: 20},
		},
	}
	runCloudDash = RunPattern{
		Name: "cloudDash",
		Hazards: []RunSpec{
			{Spacing: 250, W: 26, H: 24},
			{Spacing: 250, W: 26, H: 28},
			{Spacing: 260, W: 24, H: 24},
			{Spacing: 250, W: 26, H: 28},
		},
	}

	// ACT 4：熔岩湖。熔岩只在没有管子的喷发拍上涨。
	patternPillarA = Pattern{
		Name: "pillarA",
		Pipes: []PipeSpec{
			{Spacing: 300, Center: 115, Gap: 150},
			{Spacing: 300, Center: 135, Gap: 150},
			{Spacing: 300, Center: 115, Gap: 150},
		},
	}
	patternPillarB = Pattern{
		Name: "pillarB",
		Pipes: []PipeSpec{
			{Spacing: 320, Center: 110, Gap: 145},
			{Spacing: 320, Center: 145, Gap: 145},
		},
	}
	patternEscape = Pattern{
		Name: "escape",
		Pipes: []PipeSpec{
			{Spacing: 340, Center: 105, Gap: 140},
			{Spacing: 340, Center: 105, Gap: 140},
		},
	}
)

// gameScript 是完整的一局：四幕，约 110 秒、52 根管子。
var gameScript = []Act{
	{
		Name:   "ACT 1 SKY",
		Ground: GroundNormal,
		Beats: []Beat{
			{Name: "warmup", Pattern: &patternWarmup, Repeats: 2},
			{Name: "breathe"},
			{Name: "stairs", Pattern: &patternStairUp},
			{Name: "breathe"},
			{Name: "squeeze", Pattern: &patternBreatheGap, Repeats: 2},
			// 第一幕收尾：落到草地跑一段，熟悉「落地才能跳」的节奏。
			{Name: "breathe"},
			{Name: "dash", Run: &runMeadowDash},
		},
	},
	{
		Name:       "ACT 2 CLOUDS",
		Ground:     GroundNormal,
		Checkpoint: true,
		Beats: []Beat{
			{Name: "hi-lo", Pattern: &patternHiLo, Repeats: 2},
			{Name: "breathe"},
			{Name: "burst", Pattern: &patternDoubleTight},
			{Name: "breathe"},
			{Name: "wave", Pattern: &patternSwaying, Repeats: 2},
			// 第二幕收尾：更密的岩石，连续跳跃的节奏更快。
			{Name: "breathe"},
			{Name: "dash", Run: &runCloudDash},
		},
	},
	{
		Name:       "ACT 3 CAVE",
		Ground:     GroundLava,
		Checkpoint: true,
		Beats: []Beat{
			// 进洞过渡拍：等洞口完全滑进来，期间不排障碍物。
			{Name: "enter"},
			{Name: "corridor", Pattern: &patternCorridor},
			{Name: "breathe"},
			{Name: "stalactites", Pattern: &patternSwayStalac},
			{Name: "breathe"},
			{Name: "squeeze", Pattern: &patternSqueeze},
			{Name: "breathe"},
			{Name: "rubble", Pattern: &patternRubbleRun},
			{Name: "breathe"},
			{Name: "gauntlet", Pattern: &patternRubbleGauntlet},
		},
	},
	{
		Name:       "ACT 4 LAVA",
		Ground:     GroundLava,
		Checkpoint: true,
		Enter: func(s *playScene) {
			if s.lava != nil {
				s.lava.Activate()
			}
		},
		Beats: []Beat{
			// 喷发拍：没有管子，玩家专心往上飞。
			{Name: "erupt-1", HoldTicks: 90, LavaTarget: 300, LavaSpeed: 0.30},
			{Name: "pillars-a", Pattern: &patternPillarA, LavaTarget: 275, LavaSpeed: 0.10},
			{Name: "breathe"},
			{Name: "erupt-2", HoldTicks: 90, LavaTarget: 250, LavaSpeed: 0.35},
			{Name: "pillars-b", Pattern: &patternPillarB},
			{Name: "breathe"},
			{Name: "erupt-3", HoldTicks: 90, LavaTarget: 215, LavaSpeed: 0.40},
			{Name: "escape", Pattern: &patternEscape},
			{Name: "finish"},
		},
	},
}

// validateScript 校验整张剧本：每个模式自身合法，且相邻两组之间的高度差也来得及调整。
// 单元测试会对普通、困难两种难度各跑一遍。
func validateScript(acts []Act, t Tuning) error {
	speedMax := t.speedMax()
	prevCenter := math.NaN()

	for _, a := range acts {
		for _, b := range a.Beats {
			if b.Run != nil {
				// 奔跑段必须落在安全地面上，否则「落地才能跳」会变成持续灼烧。
				if a.Ground != GroundNormal {
					return fmt.Errorf("%s/%s: 奔跑段只能放在普通地面幕", a.Name, b.Name)
				}
				if err := b.Run.Validate(); err != nil {
					return fmt.Errorf("%s/%s: %w", a.Name, b.Name, err)
				}
			}
			if b.Pattern == nil {
				continue
			}
			if err := b.Pattern.Validate(t); err != nil {
				return fmt.Errorf("%s/%s: %w", a.Name, b.Name, err)
			}

			specs := b.Pattern.specs(t)
			if !math.IsNaN(prevCenter) {
				limit := ClimbRate * specs[0].Spacing / speedMax
				if d := math.Abs(specs[0].Center - prevCenter); d > limit+1e-9 {
					return fmt.Errorf("%s/%s: 与上一组的高度差 %.1f 超过可达上限 %.1f",
						a.Name, b.Name, d, limit)
				}
			}
			prevCenter = specs[len(specs)-1].Center
		}
	}
	return nil
}
