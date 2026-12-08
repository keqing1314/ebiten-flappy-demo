package game

import (
	"fmt"
	"math"
)

// 本文件定义「一组手写管子」的数据结构，以及把它们应用到实际关卡时需要的难度缩放。
//
// 所有数值都用像素 / 绝对屏幕 Y，不用 tick：卷动速度、减速道具都不会改变模式的形状，
// 只会改变玩家面对它的时间窗口。

// PipeSpec 描述一根管子。
type PipeSpec struct {
	// Spacing 是与上一根的横向间距（像素）。模式的第一根用 Pattern.Lead 代替。
	Spacing float64
	// Center 是空隙中心的高度。
	Center float64
	// Gap 是空隙高度，0 表示使用默认的 PipeGapHeight。
	Gap float64
	// WaveAmp、WaveLen 让管子整体做正弦上下摇摆：幅度（像素）与周期（像素）。
	// WaveAmp 为 0 表示不摇摆。
	WaveAmp float64
	WaveLen float64
	// Rubble 是这根管子生成之后、出现在它左侧的飞石。
	Rubble []RubbleSpec
}

// RubbleSpec 描述一枚横向飞石。
type RubbleSpec struct {
	// OffsetPx 是相对这根管子生成位置（屏幕右边缘）的横向偏移，越大越靠左。
	OffsetPx float64
	// Y 是飞行高度（碰撞盒顶部）。
	Y float64
}

// Pattern 是一组按顺序生成的管子。
type Pattern struct {
	Name string
	// Lead 是这个模式的第一根管子与「上一拍最后一根」之间的间距。
	// 0 表示使用 BreatheClearance（刚好接上导演留出的空窗）。
	Lead  float64
	Pipes []PipeSpec
}

// Tuning 是难度对模式的缩放。剧本里不允许出现 if difficulty == Hard，
// 所有差异都从这里进入。
type Tuning struct {
	GapScale float64 // 缝隙高度缩放，0 视为 1
	AmpScale float64 // 摇摆幅度缩放，0 视为 1
	SpeedMax float64 // 该难度的速度上限，0 视为 ScrollSpeedMax
}

// TuningFor 返回某个难度对应的模式缩放。
func TuningFor(d Difficulty) Tuning {
	if d == DifficultyHard {
		return Tuning{
			// 缝隙高度不再缩小：一次拍翅固定爬升约 50px，再窄就只剩「运气」。
			// 困难模式靠更快的卷动和更大的摇摆幅度拉开差距。
			GapScale: 1,
			// 摇摆幅度不再放大：速度已经拉满，再加大幅度会让移动的缝隙快到追不上。
			AmpScale: 1,
			SpeedMax: ScrollSpeedMax * HardSpeedMaxScale,
		}
	}
	return Tuning{GapScale: 1, AmpScale: 1, SpeedMax: ScrollSpeedMax}
}

func (t Tuning) gapScale() float64 {
	if t.GapScale <= 0 {
		return 1
	}
	return t.GapScale
}

func (t Tuning) ampScale() float64 {
	if t.AmpScale <= 0 {
		return 1
	}
	return t.AmpScale
}

func (t Tuning) speedMax() float64 {
	if t.SpeedMax <= 0 {
		return ScrollSpeedMax
	}
	return t.SpeedMax
}

// specs 返回按难度缩放后的管子列表。
// 第一根的 Spacing 被替换成 Lead，剩下的保持模式内间距。
func (p *Pattern) specs(t Tuning) []PipeSpec {
	lead := p.Lead
	if lead <= 0 {
		lead = BreatheClearance
	}

	out := make([]PipeSpec, len(p.Pipes))
	for i, sp := range p.Pipes {
		gap := sp.Gap
		if gap <= 0 {
			gap = PipeGapHeight
		}
		gap = math.Max(gap*t.gapScale(), MinPipeGap)

		out[i] = sp
		out[i].Gap = gap
		out[i].WaveAmp = sp.WaveAmp * t.ampScale()
		if i == 0 {
			out[i].Spacing = lead
		}
	}
	return out
}

// gapRange 返回某个缝隙高度下，空隙中心允许的取值范围。
// 与 config.go 里的 minGapCenter / maxGapCenter 是同一套公式，只是可以传任意 gap。
func gapRange(gap float64) (minCenter, maxCenter float64) {
	minCenter = gap/2 + PipeGapMargin
	maxCenter = ScreenHeight - GroundHeight - gap/2 - PipeGapMargin
	return
}

// Validate 检查一个模式是否「一定可以通过」。
//
// 三条硬性约束，任何一条被破坏都会出现必死局面：
//  1. 缝隙不能太窄；
//  2. 间距不能太密（玩家来不及完成一次完整的上下调整）；
//  3. 相邻两根的高度差必须在速度上限下爬得上去。
//
// 另外还会检查摇摆后的中心值不会越界。
func (p *Pattern) Validate(t Tuning) error {
	speedMax := t.speedMax()
	specs := p.specs(t)
	prevCenter := math.NaN()

	for i, sp := range specs {
		if sp.Gap < MinPipeGap-1e-9 {
			return fmt.Errorf("%s[%d]: 缝隙 %.1f 小于下限 %.1f", p.Name, i, sp.Gap, MinPipeGap)
		}
		if minSpacing := PatternMinSpacingPerSpeed * speedMax; sp.Spacing < minSpacing-1e-9 {
			return fmt.Errorf("%s[%d]: 间距 %.1f 小于下限 %.1f", p.Name, i, sp.Spacing, minSpacing)
		}
		if !math.IsNaN(prevCenter) {
			limit := ClimbRate * sp.Spacing / speedMax
			if d := math.Abs(sp.Center - prevCenter); d > limit+1e-9 {
				return fmt.Errorf("%s[%d]: 高度差 %.1f 超过可达上限 %.1f", p.Name, i, d, limit)
			}
		}

		lo, hi := gapRange(sp.Gap)
		if lo > sp.Center-sp.WaveAmp+1e-9 || sp.Center+sp.WaveAmp > hi+1e-9 {
			return fmt.Errorf("%s[%d]: 中心 %.1f±%.1f 越过合法范围 [%.1f, %.1f]",
				p.Name, i, sp.Center, sp.WaveAmp, lo, hi)
		}

		for _, r := range sp.Rubble {
			if !rubblePassable(r.Y, sp.Center) {
				return fmt.Errorf("%s[%d]: 飞石 y=%.1f 会堵死通道（缝隙中心 %.1f）", p.Name, i, r.Y, sp.Center)
			}
		}

		prevCenter = sp.Center
	}
	return nil
}

// rubblePassable 报告在这个飞石高度下，玩家能否从它上方或下方通过。
//
// 角色半高 37.5，再加上 RubbleMargin 的安全边距：
//
//	Center ≤ y − 37.5 − Margin          从上方通过
//	Center ≥ y + RubbleH + 37.5 + Margin 从下方通过
func rubblePassable(rubbleY, center float64) bool {
	const halfPlayer = 75.0 / 2
	return center <= rubbleY-halfPlayer-RubbleMargin ||
		center >= rubbleY+RubbleH+halfPlayer+RubbleMargin
}
