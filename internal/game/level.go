package game

// Level 是关卡编号，由分数决定：
//   - 0 ~ 99 分：第一关，普通地面；
//   - 100 ~ 249 分：第二关，熔岩地面；
//   - 达到 250 分：通关（在 playScene 里优先于关卡切换处理）。
type Level int

const (
	LevelOne Level = iota + 1
	LevelTwo
)

// LevelAt 返回当前分数所在的关卡。
func LevelAt(score int) Level {
	if score < LevelTwoScore {
		return LevelOne
	}
	return LevelTwo
}

// Name 返回关卡名（内置像素字体只有 ASCII 字形）。
func (l Level) Name() string {
	if l == LevelTwo {
		return "LEVEL 2"
	}
	return "LEVEL 1"
}

// GroundKind 返回这一关使用的地面类型。
func (l Level) GroundKind() GroundKind {
	if l == LevelTwo {
		return GroundLava
	}
	return GroundNormal
}
