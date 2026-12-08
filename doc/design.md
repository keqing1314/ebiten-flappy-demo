# 关卡与玩法设计

> **状态：v1 已实现。** 代码见 `internal/game/director.go`（导演）、`script.go`（四幕剧本）、
> `pattern.go`（模式与校验）、`rubble.go`（横向飞石）、`lava.go`（熔岩上涨）。
> 实现时用「自动驾驶跑全程」的测试反过来验了每个模式，最终数值比草案更宽松，
> 见 0.1 节；差异原因写在最后一节「实现后的调整」。

相关代码入口：[config.go](../internal/game/config.go)、[director.go](../internal/game/director.go)、
[script.go](../internal/game/script.go)、[pattern.go](../internal/game/pattern.go)、
[pipe.go](../internal/game/pipe.go)、[ground.go](../internal/game/ground.go)、
[scene_play.go](../internal/game/scene_play.go)、[item.go](../internal/game/item.go)。

---

## 0. 一句话总结

把"随机刷管子、撞了扣血、刷到 90 分通关"改成 **四幕、约 65 秒、每幕有独立机制**的一局：
节奏有呼吸（3 难 + 1 易）、障碍有预告（熔岩喷发前 30 tick 闪边）、
失败可归因（撞死 / 烧死）。

---

## 0.1 v1 实现后的最终数值

实现时做了一个「自动驾驶」测试：用「朝空隙中心飞、低了就拍」的简单控制器跑完整张剧本。
它把几处过于激进的数值暴露了出来，根本原因是**一次拍翅固定爬升约 50px**——
要让玩家稳定悬停，缝隙至少要有 `75 + 50`，再留余量就是 140 上下；
摇摆的管子还额外受「缝隙的横向移动速度不能超过爬升速度」的限制。

| 模式 | 根数 | Spacing | Gap | 中心 / 摇摆 |
| --- | --- | --- | --- | --- |
| `warmup` | 3（连排 2 遍） | 340 | 170 | 160, 155, 170 |
| `stairUp` | 4 | 280 | 150 | 115, 140, 165, 190 |
| `breatheGap` | 3 | 300 | 155 / 140 / 155 | 160 |
| `hiLo` | 2 | 340 | 165 | 110, 200 |
| `doubleTight` | 3 | 190 / 190 / 420 | 150 / 140 / 150 | 160 |
| `swaying` | 3 | 300 | 180 | 160 ± 14，waveLen 360 |
| `corridor` | 5 | 260 | 145 | 130, 190 交替 |
| `swayStalac` | 3 | 300 | 180 | 160 ± 14，waveLen 360 |
| `squeeze` | 3 | 280 | 145 | 190, 130, 190 |
| `rubbleRun` | 3 | 320 | 180 | 160, 190, 190 + 飞石 y = 100 |
| `rubbleGauntlet` | 2 | 340 | 160 | 190 + 飞石 y = 85 / 275 |
| `pillarA` | 3 | 300 | 150 | 115, 135, 115 |
| `pillarB` | 2 | 320 | 145 | 110, 145 |
| `escape` | 2 | 340 | 140 | 105, 105 |

关键常量：`BreatheClearance = 220`、`MinPipeGap = 130`、`HardSpeedMaxScale = 1.4`、
`ScrollSpeedRampTicks = 600`。困难模式**不再缩小缝隙**（`GapScale = 1`），只靠速度拉开差距。

实测：一局 52 根管子、约 3900 tick（65 秒）。`sim_test.go` 的自动驾驶会跑完整张剧本，
任何模式变得不可通过都会立刻失败。

---

## 1. 现状诊断

| 现象 | 代码位置 | 为什么会导致"无聊" |
|---|---|---|
| 每 100 tick 固定出一根管子，高度差限制在 ±80 | `PipeInterval`（现为 `RandomPipeSpacing`）/ `MaxGapDelta` | 玩 30 秒后进入条件反射，没有新的信息量 |
| 唯一障碍是直上直下的管子 | [pipe.go](../internal/game/pipe.go) `Pipe` | 所有挑战都是同一种题 |
| 6 颗心 + 60 tick 无敌 | [health.go](../internal/game/health.go) | 撞一下几乎没代价，紧张感被稀释 |
| 道具自动生效 | [item.go](../internal/game/item.go) `itemSpecs` | "路过捡到"而不是"做决定" |
| 熔岩关只是换贴图 + 落地掉血 | [ground.go](../internal/game/ground.go) `SetKind` | 第二关玩法完全没变 |
| 通关 = 刷到 90 分 | [config.go](../internal/game/config.go) `ClearScore` | 目标只是数字变大 |

还有一个隐蔽的数值问题：**管子越玩越稀**。

`PipeInterval` 是 100 tick，而卷动速度从 3 涨到 5，于是相邻管子的横向间距：

| 速度（px/tick） | 间距（px） |
|---|---|
| 3.0 | 300 |
| 4.0 | 400 |
| 5.0 | 500 |

速度变快，但障碍密度反而下降。后期难度只靠"反应时间缩短"支撑，节奏是线性变快而不是变难。
**这就是改成像素间距的直接原因。**

---

## 2. 设计原则

1. **节奏必须有呼吸**：每个难模式后面强制跟一个宽松模式或空窗。
2. **危险必须有预告**：任何会造成伤害的新状态，至少提前 30 tick（0.5 秒）给出视觉信号。
3. **失败必须可归因**：结算画面显示"撞死"还是"烧死"。
4. **不引入摄像机（v1）**：关卡是逐根手写 Y 坐标的，加摄像机会让模式表失去可读性。
5. **手写关卡优先于纯随机**：随机只作为"手写模式内的抖动"存在。
6. **难度来自缝隙高度和节奏密度，不来自拉大高度差**：因为玩家的爬升能力远比想象中富裕（见第 5 节）。

---

## 3. 一局的结构

| 幕 | 分数段 | 时长 | 主题 | 核心机制 |
|---|---|---|---|---|
| 第一幕 天空 | 0–16 | ~20s | 明亮、宽松 | 大缝 → 阶梯 → 呼吸缝 |
| 第二幕 云层 | 16–29 | ~16s | 云、气流 | 一高一低 → 双连击 → 摇摆 |
| 第三幕 熔岩洞 | 29–45 | ~18s | 暗、压迫 | 收窄走廊 → 摇摆钟乳石 → 横向飞石 |
| 第四幕 熔岩湖 | 45–52 | ~12s | 追逐 | **熔岩上涨** + 高位石柱 + 逃生 |

- 总时长约 **65 秒**（实现后实测），**52 根管子**。
- **通关条件 = 剧本播完**（`ClearScore` 已移除，不再按分数判定）。
- 幕与幕之间插一段 3 秒干净空窗；第一幕前的空窗用来教操作。
- **检查点**：第一幕无检查点（开局完整跑一次），第二幕起死亡可从当前幕重开。

### 3.1 检查点与分数公平性

保留分数会让"从第二幕重开"比"从头打"分数更高。二选一：

- 结算分 = `到达最远幕 × 100 + 幕内分数`，排行榜只看这个值；
- 或者只比"最远幕"，不显示总分。

---

## 4. 架构：导演（Director）

### 4.1 要解决的问题

现在"什么时候发生什么"散在四处，而且是隐式依赖：

| 位置 | 职责 |
|---|---|
| [scene_play.go](../internal/game/scene_play.go) `Update` | 用分数算关卡、订阅 `Transitioning()` 暂停生成 |
| 原 `level.go` `LevelAt`（已删除） | 分数 → 关卡，只能表达阈值 |
| [pipe.go](../internal/game/pipe.go) `Update` | 固定 tick 刷管，不认识"一组模式" |
| [ground.go](../internal/game/ground.go) `SetKind` | 只能表达一次性的背景切换 |

导演层把这四个隐式时间表合并成**一张显式剧本**。

### 4.2 数据结构

```go
// PipeSpec 描述一根管子。全部用像素/绝对 Y，不用 tick。
type PipeSpec struct {
	Spacing float64 // 与上一根的横向间距（像素）；第一根用它决定"进场延迟"
	Center  float64 // 空隙中心高度
	Gap     float64 // 0 表示用默认 PipeGapHeight
	WaveAmp float64 // >0 时这根上下摇摆的幅度
	WaveLen float64 // 摇摆周期（像素）
}

type Pattern struct {
	Name  string
	Pipes []PipeSpec
}

// Beat 是一拍：排一组管子，或者一次纯过渡（Pattern == nil）。
type Beat struct {
	Name       string
	Pattern    *Pattern // nil = 空拍
	Repeats    int      // 连续排几次，0 视为 1
	HoldTicks  int      // >0 时固定持续这么多 tick，不等屏幕清空（用于危险空拍）
	LavaTarget float64  // >0 时进入本拍就把熔岩目标设为它（见第 7 节）
	LavaSpeed  float64
	Shake      bool
	Enter      func(*playScene)
}

// Act 是一幕：换地面、换色调、决定是否可重开。
type Act struct {
	Name       string
	Ground     GroundKind
	Checkpoint bool
	Beats      []Beat
	Enter      func(*playScene)
}

type Director struct {
	acts      []Act
	act, beat int
	left      int  // 当前 Beat 还剩几组没排
	waiting   bool // 正在等"排完 + 屏幕清空"
}
```

`Delta`（相邻高度差上限）只保留给"随机生成模式"当作者工具，导演层不使用。

### 4.3 调度循环

```go
func (d *Director) Update(s *playScene) {
	// 1) 等上一拍彻底播完：管子全部生成完 + 右半边清空。
	if d.waiting {
		if s.pipes.Idle() {
			d.waiting = false
			d.nextBeat(s) // 推进 beat / act，调用 Enter、设置熔岩目标
		}
		return
	}

	// 2) 按间距节奏排管：由 PipeField 自己判断间距是否够了。
	if d.left > 0 && s.pipes.CanSpawn() {
		s.pipes.Queue(*d.current().Pattern, s.tuning)
		d.left--
		if d.left == 0 {
			d.waiting = true
		}
	}
}
```

只有两个状态（排版中 / 等清屏），却同时产生三个效果：

- 段与段之间必定有空白 → 呼吸感
- 过渡拍就是单纯等清屏 → 复用同一套逻辑
- 道具减速拖慢管子时，节奏自动等玩家，而不是硬塞管子

### 4.4 PipeField 需要改造的接口

```go
func (f *PipeField) CanSpawn() bool                       // 上一根离右边缘够不够 Spacing
func (f *PipeField) Queue(p Pattern, t Tuning)            // 排一组模式
func (f *PipeField) Idle() bool                           // 队列空 + 屏幕右半边清空
func (f *PipeField) SetSubmergedY(y float64)              // 熔岩面，0 表示无
func (f *PipeField) NextGapBottom(aheadX float64) float64 // 玩家右侧最低的空隙下边缘
```

内部把 `timer int` 改成 `nextSpawnPx float64`（像素间距），并新增 `Tuning`：

```go
type Tuning struct {
	GapScale  float64 // 缝隙高度缩放
	AmpScale  float64 // 摇摆幅度缩放
	SpeedMax  float64 // 当前难度的速度上限，用于校验
}
```

**剧本里不允许出现 `if difficulty == Hard`**，难度只通过 `Tuning` 缩放。

### 4.5 迁移顺序（每步都能玩）

| 步骤 | 改动 | 验收标准 |
|---|---|---|
| 1 | 间距改像素 + `CanSpawn/Queue/Idle`，把现有随机生成包装成 `randomPattern` | 手感和现在几乎一致 |
| 2 | 加 `Director`，写"只有一幕、全是 randomPattern"的等价剧本 | **行为 100% 等价**，无回归 |
| 3 | 删掉 `playScene.Update` 里的 `LevelAt` / `Transitioning` 逻辑 | 熔岩切换仍平滑，路牌仍出现 |
| 4 | 手写第一、二幕模式 | 试玩调参 |
| 5 | `Ground.JumpToKind()`（跳过滑入），供检查点使用 | 重开第三幕不出现 3 秒过渡 |
| 6 | 第三、四幕（摇摆、走廊、飞石、熔岩上涨） | 见第 7 节 |

第 2 步的"等价剧本"最关键：**先换架构不改内容**，确认没有回归，再开始调关卡。
否则手感一变，分不清是架构写错了还是关卡设计错了。

---

## 5. 物理预算

角色贴图 77×75（[player.go](../internal/game/player.go)），`Jump()` 是**直接赋值** `VelY = -6.5`，
早期连拍会浪费已有上升速度。按代码的离散积分（先加重力再移动）计算：

| 量 | 数值 | 推导 |
|---|---|---|
| 一次拍翅净爬升 | **≈ 50px** | 到顶点 16 tick，位移 49.6px |
| 到达顶点时刻 | 16 tick（0.27s） | `VelY` 从 −6.5 涨到 0 |
| 持续爬升速率（每 16 tick 拍一次） | **≈ 3.1 px/tick** | 50px / 16 tick |
| 从静止下落 100px | 22 tick | `0.2n(n+1) = 100` |
| 达到最大下落速度 | 22 tick 后（9 px/tick） | |
| 空隙容错 | `gap − 75`，居中时上下各 ±(gap−75)/2 | 角色高 75 |
| 中心可活动范围 | `[gap/2+25, Top−gap/2−25]`，地面时 `Top=320`，范围宽 `270−gap` | |
| 管子进入视线到抵达玩家 | `443 / 速度` tick | 640→197 共 443px |

可直接使用的容错表：

| gap | 上下各留 | 适用 |
|---|---|---|
| 170 | ±47.5 | 开场教学、喘息 |
| 150 | ±37.5 | 标准 |
| 140 | ±32.5 | 第四幕高位石柱 |
| 135 | ±30 | 第四幕 |
| 130 | ±27.5 | 终局 |
| 125 | ±25 | 第三幕走廊 |
| 110 | ±17.5 | 绝对下限，不要用 |

**关键推论**

1. `MaxGapDelta = 80` 从来不是物理约束。速度 5、间距 300px 时，玩家能爬 186px。
   真正的限制是**同屏可读性**。
2. 想拉开高度差，必须先缩小缝隙（中心范围 = `270 − gap`）。
3. 缩小道具额外给约 +12px 容错。

---

## 6. 模式库

间隔列：`@s5` 指普通模式速度上限，单位 tick（1 秒 = 60 tick）。

### 6.1 第一幕 · 天空

| 模式 | 根数 | Spacing | Gap | 中心序列 | @s3 | @s5 | 意图 |
|---|---|---|---|---|---|---|---|
| `warmup` | 3 | 340 | 170 | 160, 155, 170 | 113t | 68t | 几乎不用动，建立"我在飞"的感觉 |
| `stairUp` | 4 | 280 | 150 | 115, 140, 165, 190 | 93t | 56t | 每根 +25px，逼出"到顶点再拍"的节奏 |
| `breatheGap` | 3 | 300 | 155→130→155 | 160, 160, 160 | 100t | 60t | 同高度收放缝隙，只考精准度 |

`stairUp` 的 +25 正好是一次拍翅（50px）的一半：玩家必须"两次拍翅跨三根管子"。

### 6.2 第二幕 · 云层

| 模式 | 根数 | Spacing | Gap | 中心序列 | @s3 | @s5 | 意图 |
|---|---|---|---|---|---|---|---|
| `hiLo` | 2 | 340 | 165 | **110, 200** | 113t | 68t | Δ90px，第一次真正的垂直冲刺 |
| `doubleTight` | 3 | **190, 190, 420** | 150, **135**, 150 | 160, 160, 160 | 63t / 140t | 38t / 84t | 两根贴身 + 窄缝，末尾 420px 空窗是强制奖励 |
| `swaying` | 3 | 300 | 160 | 160, 160, 160<br>amp ±22, waveLen 220 | 100t | 60t | 读运动轨迹；三根相位错开，看起来像波浪推进 |

`hiLo` 的 110 / 200 是 gap 165（合法范围 107.5–202.5）里的极限值，**贴着边界**。
再加就只能缩 gap。

### 6.3 第三幕 · 熔岩洞

#### 6.3.1 先纠正一个设计问题：垂直落石在固定 X 的游戏里不可躲

最初想把"洞顶落石"做成竖直掉落的危险物，用物理算一遍就会发现它无解：

- 角色 X 固定在 [120, 197]，**只有 Y 一个自由度**；
- 落石沿竖直方向扫过屏幕上每一个 y；
- 它与角色重叠的窗口 ≈ `(77 + 26) / 3.5 ≈ 30 tick`，这 30 tick 里石头下落约 100px；
- 玩家向上最多 **3.1 px/tick**（30 tick 只能爬 93px），向下虽然能到 9 px/tick，但脚下是熔岩地面，最多下移约 75px 就开始灼烧；
- 结论：**只要石头继续往下掉，它迟早会经过你占据的高度**——无解。

所以第三幕的"落石"必须换成**时间可读**的形式：

| 方案 | 机制 | 难度可控性 | 成本 |
|---|---|---|---|
| **横向飞石**（采用） | 沿固定高度从右侧飞向玩家，速度 = 卷动 + 1.0 | 高：玩家只需读一个高度 | 中：新实体 |
| 落石压窄缝隙（可选） | 落石砸在下方石柱顶端，缝隙下边缘上移 | 中：缝隙变窄但仍在 | 中：`Pipe` 加 `gapDelta` |

#### 6.3.2 模式表

第三幕地面是熔岩（[ground.go](../internal/game/ground.go) `GroundLava`），玩家不能贴地。
角色中心的物理上限是 **282.5**（`320 − 75 + 37.5`）；模式里的中心值还要再受
`maxCenter = 295 − Gap/2` 约束（[config.go](../internal/game/config.go) 里 `PipeGapMargin = 25` 的边距）。

| 模式 | 根数 | Spacing | Gap | 中心序列 | @s4.2 | 意图 |
|---|---|---|---|---|---|---|
| `corridor` | 5 | 260 | **125** | 130, 190, 130, 190, 130 | 62t | 窄缝 + 大幅交替，第三幕开场定调 |
| `swayStalac` | 3 | 300 | 150 | 160, 160, 160<br>amp ±25, waveLen 200 | 71t | 读轨迹；相邻相位错开约 100px，像波浪推进 |
| `rubbleRun` | 3 | 320 | 145 | 160, 190, 190<br>+ 飞石 y=105 | 76t | 飞石压顶，逼玩家下沉 |
| `rubbleGauntlet` | 2 | 340 | 145 | 190, 190<br>+ 双石 105 / 255 | 81t | 双石夹道，33px 容差，第三幕高潮 |
| `squeeze` | 3 | 280 | **125** | 190, 130, 190 | 67t | 走廊的镜像变体，避免两遍完全一样 |

数值自检：

| 检查项 | 计算 | 结论 |
|---|---|---|
| `corridor` 高度差 | Δ60 vs `3.1 × 260 / 7.0 = 115` | ✓ |
| `swayStalac` 活动范围 | `160 ± 25 = [135, 185]`，gap 150 合法区间 `[100, 220]` | ✓ |
| `rubbleRun` 中心 160/190 | gap 145 合法区间 `[97.5, 222.5]` | ✓ |
| `squeeze` 中心 | gap 125 合法区间 `[87.5, 232.5]` | ✓ |

#### 6.3.3 飞石（Rubble）

```go
// RubbleSpec 是剧本里对飞石的描述。
type RubbleSpec struct {
	OffsetPx float64 // 相对上一根管子生成位置的横向偏移（越大越靠左）
	Y        float64 // 飞行高度（顶部）
}

type Rubble struct {
	X, Y float64
	W, H float64
}
```

规则：

- 尺寸 **26×26**，碰撞盒与贴图一致（不是管子那种"略小于贴图"的处理，因为它小而清晰）。
- 水平速度 = **当前卷动速度 + 1.0**，即相对玩家以约 5.2 px/tick 逼近（s=4.2）。
  用"卷动速度 + 常数"而不是固定速度，才能保证任意速度下它都稳定地"追上来"。
- 从右边缘生成，完全移出屏幕后回收（复用 `pipes[:0]` 那种切片复用写法）。
- 碰撞走**普通受伤路径**（消耗护盾、触发 60 tick 无敌），**不计分**。
- **同屏最多 2 枚**，且只出现在中间有空档的模式里（认知负荷控制）。
- `OffsetPx` 用像素而不是 tick，理由和间距一致：速度变化时飞石相对管子的位置不变。

**通道约束（必须写进测试）**：飞石占据 `[y, y+26]`，玩家半高 37.5，安全边距 8px。

```
可通过 ⇔ 其一成立：
    Center ≤ y − 37.5 − 8            // 从上方通过
    Center ≥ y + 26 + 37.5 + 8       // 从下方通过
```

飞石配置：

| 配置 | 飞石 Y | 占据区间 | 允许的中心 | 配合的缝隙中心 | 强制动作 |
|---|---|---|---|---|---|
| `rubbleHigh` | 105 | 105–131 | ≥ 176.5 | 190 | 压顶，逼玩家下沉 |
| `rubbleLow` | 255 | 255–281 | ≤ 209.5 | 190 | 贴地，封住下沉空间 |
| `rubbleLane` | 105 + 255 | 105–131 / 255–281 | 176.5–209.5 | 190 | 双石夹道，33px 容差（第三幕高潮） |

第三幕的两拍：

```
rubbleRun      : 3 根管子，中间夹 1 枚 rubbleHigh（OffsetPx 160）
rubbleGauntlet : 2 根管子，中间夹 rubbleLane 两枚（OffsetPx 120 / 260）
```

**绘制**：复用 `stalactite_tip.png`，旋转 −90° 让尖端指向飞行方向，缩放到 26×26，
再叠 3 帧逐渐消失的尘土尾迹（几个 1–2px 灰方块）。**不需要新素材。**

#### 6.3.4 黑暗

| 参数 | 值 | 理由 |
|---|---|---|
| 压暗强度 | **0.55** | 0.65 太高，高速下来不及反应；0.55 时管子仍是"45% 亮度"，看得见但看不清 |
| 光晕半径 | **190px** | s=4.2 时约 45 tick（0.75s）的预警窗口 |
| 渐入时长 | **300 tick（5s）** | 进场时突然变黑会打断节奏 |
| 失败风险 | 光晕太小 → 管子"突然出现" | 若试玩觉得难，优先把半径加到 220，而不是降低压暗强度 |

实现：以角色为圆心，每 2px 画一圈 1px 的暗色边，alpha 从 0 递增到 0.55
（约 95 次 `vector.FillRect`，60fps 无压力）。这个"逐条压暗"的技巧
[ground.go](../internal/game/ground.go) 的洞口阴影已经在用了。

**角色、熔岩火焰、HUD 不参与压暗**，否则会失去可读性。

#### 6.3.5 可选：落石压窄缝隙

如果还想保留"竖直落石"的视觉，可以做这个版本——它不会造成死局：

1. 预警 40 tick：下方石柱顶端出现阴影 + 落点尘土。
2. 石块落下（复用 `stalactite_tip` 竖直绘制）。
3. 砸中后缝隙下边缘 **上移 25px**，持续 180 tick（3s），随后石块滚落消失。
4. gap 145 → 120，仍高于 110 的下限，所以玩家始终有路可走。

```go
RockShrinkWarnTicks = 40
RockShrinkAmount    = 25.0
RockShrinkTicks     = 180
```

#### 6.3.6 时长与分数核算

| 拍 | 内容 | 时长 |
|---|---|---|
| `caveEnter` | 过渡，无管子（复用 `Transitioning()`） | ~180t (3s) |
| `corridor` | 5 根 × 62t | 310t |
| `breathe` | 空窗 | 40t |
| `swayStalac` | 3 根 × 71t | 213t |
| `breathe` | 空窗 | 40t |
| `squeeze` | 3 根 × 67t | 201t |
| `breathe` | 空窗 | 40t |
| `rubbleRun` | 3 根 × 76t | 228t |
| `breathe` | 空窗 | 40t |
| `rubbleGauntlet` | 2 根 × 81t | 162t |
| **合计** | **16 根管子** | **≈ 1454t ≈ 24s**（含 Banner 约 26s） |

分数预算：第一幕 16 + 第二幕 13 + 第三幕 16 + 第四幕 7 = **52 根管子**，与第 3 节一致。

### 6.4 第四幕 · 熔岩湖

| 模式 | 根数 | Spacing | Gap | 中心序列 | 意图 |
|---|---|---|---|---|---|
| `pillarA` | 3 | 300 | 140 | 115, 135, 115 | 熔岩上涨后的第一组，全部高位 |
| `pillarB` | 2 | 320 | 135 | 110, 145 | 垂直变化加剧 |
| `escape` | 2 | 340 | 130 | 105, 105 | 终局，只需要稳住 |

### 6.5 空窗（breathe）判定

不要写死秒数，用屏幕空间断言：

```
最右那根管子 x < ScreenWidth − 220  →  这一拍结束
```

220px 在 s=5 时是 44 tick（0.73s），s=3 时 73 tick（1.2s）。**速度越快空窗越短，这是对的。**
（草案里写的是 140px，实现时发现不够玩家完成一次 80px 的高度调整，最终定为 220px。）

### 6.6 速度曲线调整

现在是 `ScrollSpeed + ln(1+ticks/900)`：15 秒 +1.0、60 秒 +1.7、之后基本封顶 5.0。
按两分钟的时长，后半程没有加速感。

建议 `ScrollSpeedRampTicks` 从 **900 → 600**，让第三、四幕落在 4.2–4.6。

### 6.7 调参规则

| 想要 | 改哪个 | 约束 |
|---|---|---|
| 更紧张但不变刁钻 | `Gap` −10 | 每次约 ±5px 容错；不低于 110 |
| 节奏更快 | `Spacing` −40 | 不低于 `25 × 速度上限` |
| 更多思考 | `Δcenter` ↑ 且 `Spacing` ↑ | `Δcenter / Spacing ≤ 0.35` |
| 手忙脚乱 | `WaveAmp` ↑、`WaveLen` ↓ | `Center ± WaveAmp` 不能出合法区间 |
| 压迫感更重 | 不动管子，改速度曲线 | — |

---

## 7. 熔岩上涨系统

第四幕的核心，也是唯一需要新系统的部分。

### 7.1 三个前置决策

**决策 1：不做纵向摄像机（v1）。**
关卡是逐根手写绝对 Y 的；引入摄像机后所有模式都得改成世界坐标，可读性会崩。
代价是熔岩涨上来后可活动区变小，但按尺寸算完全可玩：

| 熔岩面 `Top` | 玩家中心允许区间 | 可用高度 |
|---|---|---|
| 320（地面） | 37.5 ~ 282.5 | 245px |
| 250 | 37.5 ~ 212.5 | 175px |
| 215 | 37.5 ~ 177.5 | 140px |

**决策 2：熔岩伤害单独算，不复用 `Hurt()`。**
管子的伤害是"一次性"的，熔岩是"持续性"的。现有 `InvulnTicks=60` 意味着站在熔岩里要 12 秒才死，太宽松。

```go
LavaBurnTicks  = 18 // 灼烧冷却
LavaBurnDamage = 1  // 每次扣 1 半心 → 站在熔岩里约 3.6 秒死亡
```

灼烧**不消耗护盾**（护盾挡撞击），但会触发闪烁提示。

**决策 3：上涨只发生在"没有管子"的时刻。**
玩家必须能说出一句规则："熔岩涨的时候，天上没管子，我专心往上飞。"
所以 `Beat` 需要 `HoldTicks`（固定时长的危险空拍），喷发拍约 90 tick（1.5s）。

### 7.2 LavaRise

关键帧驱动：熔岩向剧本设定的目标高度**逼近**，而不是按固定速度一直涨。
这样调关卡只是改几个数字，不会出现"涨过头"。

```go
type LavaRise struct {
	Top    float64 // 当前熔岩面（屏幕 y），越小人越高
	Target float64 // 剧本设定的目标
	Speed  float64 // 逼近目标的速度 px/tick
	Floor  float64 // 安全下限：熔岩不允许涨到这个值以上，每 tick 重算
	Active bool
	burn   int // 灼烧冷却
	shake  int // 震屏剩余
}
```

```go
func (l *LavaRise) Update(s *playScene) {
	// 1) 向目标移动
	if l.Top > l.Target {
		l.Top = max(l.Target, l.Top-l.Speed)
	}
	// 2) 安全夹紧：绝不允许淹没玩家还需要穿过的缝隙
	if l.Top < l.Floor {
		l.Top = l.Floor
	}
}
```

### 7.3 Floor：防死局的核心

```go
// 在所有还位于玩家右侧的管子里，找最低的空隙下边缘
Floor = max(pipes.NextGapBottom(playerX) + LavaGapClearance, LavaRiseMinTop)

LavaGapClearance = 20
LavaRiseMinTop   = 215
```

两个由此自动获得的性质：

1. **熔岩永远不会堵死你还需要穿的洞**，不需要人工校验每一拍。
2. **穿过去之后约束消失，熔岩可以"追着"涨过刚才那根管子**，压迫感自然产生。

### 7.4 关键帧

起点 320，终点 215，共 105px，分三次喷发，每次 30–35px（≈ 0.7 次拍翅，单次可轻松应对）。

| Beat | 类型 | 时长 | 目标 | 速度 | 内容 |
|---|---|---|---|---|---|
| 1 | eruption | 90t | 320 → 300 | 0.30 | 无管子，震屏 + 低频轰响 |
| 2 | `pillarA` | — | 300 → 275（渗涨） | 0.10 | gap 140，中心 115/135/115 |
| 3 | breathe | — | 保持 | — | 140px 空窗 |
| 4 | eruption | 90t | → 250 | 0.35 | 震屏 + 火星迸射 |
| 5 | `pillarB` | — | 保持 250 | — | gap 135，中心 110/145 |
| 6 | eruption | 90t | → 215 | 0.40 | 最后一次，最快 |
| 7 | `escape` | — | 保持 215 | — | gap 130，中心 105/105 |
| 8 | finish | — | 停止 | — | 出口路牌出现 → 结算 |

安全自检（`Floor` 与目标的一致性）：

| 模式 | gap / 中心 | 空隙下边缘 | Floor | 该拍熔岩目标 | 结论 |
|---|---|---|---|---|---|
| `pillarA` | 140 / 115 | 185 | 205 | 275 | 275 ≥ 205 ✓ |
| `pillarB` | 135 / 145 | 212.5 | 232.5 | 250 | 250 ≥ 232.5 ✓ |
| `escape` | 130 / 105 | 170 | 190 | 215 | 215 ≥ 190 ✓ |

### 7.5 交互

**熔岩是"会托人"的地面**：脚下碰到时向上托起 + 灼烧，而不是像管子那样只扣血。

```go
if body.Bottom() > l.Top {
	s.player.Y = l.Top - body.H
	s.player.VelY = min(s.player.VelY, 0) // 只失去下落，不被弹飞
	burn = true
}
```

由此产生一个合法但高风险的选择：**短暂"骑"在熔岩上喘息**（画面是站在火里），代价是 3.6 秒内必死。

**被淹没的管子必须失效**，否则玩家会被看不见的管子撞死：

```go
bottom := p.BottomRect()
bottom.H = min(bottom.H, f.submergedY-bottom.Y) // 夹到熔岩面
if bottom.H > 0 && r.Intersects(bottom) { return true }
```

绘制时熔岩画在管子之后，天然盖住埋掉的部分。

**检查点**：第四幕死亡从第四幕重开，熔岩重置为 320，跳过第一次喷发。

### 7.6 绘制顺序

```
背景 → 云 → 洞窟 → 余烬 → 管子 → 熔岩（边缘 + 熔岩体 + 火焰）
     → 路牌 → 玩家 → 灼烧覆盖层
```

| 元素 | 做法 | 素材 |
|---|---|---|
| 熔岩面 | `LavaEdge` 平铺在 `Top` | 已有 |
| 熔岩体 | 从 `Top` 向下平铺 `ground_lava.png` | 已有 |
| 火焰 | `Ground.drawFlames` 参数化为 `drawFlamesAt(dst, frames, surfaceY, offset, ticks)` | 已有 |
| 余烬 | `Embers.Update` 增加 `surface` 参数 | 小改 |
| 玩家被淹没 | 玩家之后叠一层半透明橙红 | `vector.FillRect` |

`Embers.spawn` 里的 `GroundTop` 要换成传入的 `surface`（共 3 处硬编码需要参数化）。

### 7.7 风险

| 风险 | 对策 |
|---|---|
| 玩家"骑"熔岩逃课 | 灼烧 3.6 秒必死；必要时 `LavaBurnTicks` 降到 12 |
| 熔岩面与火焰贴图错位 | 火焰 y 用 `surfaceY - h + 2`，与现有地面公式一致 |
| `Floor` 漏算刚进屏幕的管子 | 判定用 `X + PipeWidth > playerX`，包含屏幕外的管子 |
| 震屏影响碰撞 | 只偏移绘制，不偏移逻辑坐标 |
| 与 `Ground.lavaOn` 状态重复 | 第三幕用 `Ground`（横向滑入），第四幕用 `LavaRise`；伤害统一为"脚是否低于 `LavaRise.Top`" |

---

## 8. 反馈层

原则：**不同事件用不同强度的反馈**，否则"受伤"会被噪音淹没。

### 8.1 总表

| 事件 | 停顿 | 震屏 | 闪屏 | 音效 | 粒子 |
|---|---|---|---|---|---|
| 拍翅 | 0 | 0 | 0 | 现有 kick | 0 |
| 穿管得分 | 0 | 0 | 0 | 现有 score | 0 |
| 擦边穿管 | 0 | 0 | 0 | score 降调 0.5 | 8 火星 |
| 受伤（管子/天花板） | **3t** | 2px / 6t | 白 0.30 → 0 | hurt | 6 碎屑 |
| 灼烧 | 0 | 0 | 橙晕 0.15 | hurt（0.5 音量） | 无 |
| 道具拾取 | 0 | 0 | 0 | 短 blip | 6 点 + HUD 弹跳 |
| 幕切换 | 0 | 0 | 无 | 无 | Banner |
| 熔岩喷发 | 0 | 1px / 持续 | 无 | 低频轰鸣 | 火星迸射 |
| 死亡 | **12t** | 3px / 10t | 黑 0.35 | death | 12 碎屑 |

数值依据：

- 停顿 3 tick = 50ms，低于 100ms 不会被感知为操作延迟，但足够产生"打到了"的感觉；
  超过 5 tick（83ms）开始觉得卡。
- 震屏 2px 在 2 倍窗口上是 4 个物理像素，刚好可见；超过 3px 像素画会糊。

### 8.2 震屏实现

Ebitengine 没有内置摄像机，世界直接画在 `screen` 上，所以要加一层离屏缓冲：

```go
type Effects struct {
	world *ebiten.Image // 640x360，一次性分配

	shakeAmp   float64
	shakeTicks int
	shakeTotal int
	hitStop    int
}
```

```go
// 世界先画到离屏缓冲，再带偏移贴到屏幕；HUD 画在未偏移的图层上。
offX, offY := fx.ShakeOffset()
op := &ebiten.DrawImageOptions{}
op.GeoM.Translate(offX, offY)
screen.DrawImage(fx.world, op)
s.drawHUD(g, screen)
```

两个必须处理的坑：

1. **背景露黑边**：背景正好 640×360，偏移后左边露黑。背景按 `1.02` 缩放居中画，或给 ±4px 过扫。
2. **判定与画面不能不同步**：震屏**只偏移绘制**。

震动方向用固定表，避免高频随机看起来像撕裂：

```go
var shakeTable = [...]struct{ x, y float64 }{
	{1, -1}, {-1, 1}, {1, 1}, {-1, -1}, {2, 0}, {0, 2},
}
```

### 8.3 停顿（hitstop）

```go
func (s *playScene) Update(g *Game) error {
	if s.fx.hitStop > 0 {
		s.fx.hitStop--
		// 物理全部冻结；health.Update 也要跳过，
		// 否则无敌时间会在停顿期间偷偷走掉。
		return nil
	}
	...
}
```

**不要用"改时间步长"或"慢动作"实现停顿**：物理是固定步长、参数按 1/60 秒调好的，改步长等于悄悄改玩法。

### 8.4 擦边与连击

擦边判定（按现有尺寸推导）：

```
边缘距离 = 37.5 − |角色中心Y − 缝隙中心Y|      // 37.5 = (150 − 75) / 2
擦边 ⇔ 边缘距离 ≤ 12px
```

在 [pipe.go](../internal/game/pipe.go) `scored = true` 的那一刻把"缝隙中心 + 角色中心"回传给场景，
由场景判定奖励（要读角色状态，所以不放 `PipeField`）。

| 连击 | 每根得分 | 显示 |
|---|---|---|
| 0–4 | 1 | 不显示 |
| 5–9 | **2** | `COMBO x5` 白色 |
| 10+ | **3** | `COMBO x10` 橙黄 + 脉冲 |

- **受伤即归零**（含灼烧），这是它成为风险回报的关键。
- 数字变化：6 tick 内 `1.0 → 1.3 → 1.0` 缩放。
- 归零：变红 + 缩到 0.6 后消失。
- 连击数字放分数正下方（y ≈ 44）；`LEVEL` 文字挪到左上角血条下方，避免抢位置。

### 8.5 飘字与粒子

| 元素 | 参数 |
|---|---|
| `+1` 飘字 | 30 tick 上升 24px；前 10 tick alpha 1，后 20 tick 线性到 0 |
| 触发条件 | **只在有奖励时**（擦边 / 倍率），普通 +1 不飘，否则屏幕变弹幕 |
| 字体 | `fontSmall`，带现有 `drawText` 阴影 |
| 擦边火星 | 8 个 1–2px 方块，沿管壁垂直扩散，寿命 18 tick，重力 0.15 |
| 道具拾取 | 6 个方块径向飞出，寿命 14 tick |
| HUD 弹跳 | 6 tick 内 `size = 基础 × (1 + 0.3·sin(πt/6))` |
| 死亡碎屑 | 12 个方块全向飞散，寿命 40 tick，受重力 |

### 8.6 音频

[sound.go](../internal/sound/sound.go) 的音效是**代码合成**的（`render(waveform, seconds, volume)`），
所以连击音高阶梯不需要重采样，加载时直接生成几个变体：

```go
var comboSteps = []float64{880, 988, 1175, 1320, 1760}

s.combo = make([]*audio.Player, len(comboSteps))
for i, hz := range comboSteps {
	s.combo[i] = ctx.NewPlayerFromBytes(render(twoTone(hz, hz*1.5), 0.10, 0.30))
}
```

| 音效 | 频率 | 时长 | 音量 |
|---|---|---|---|
| jump | 现有底鼓 | 0.18s | 0.7 |
| score | 880 → 1320 | 0.16s | 0.35 |
| combo | 880 / 988 / 1175 / 1320 / 1760 | 0.10s | 0.30 |
| near-miss | 现有 score，音量 0.18 | — | 0.18 |
| blip | 660 → 990 方波 | 0.08s | 0.30 |
| rumble | 40Hz 正弦 + 噪声 | 1.5s | 0.25 |

混音规则：

- 同一 tick 有受伤音效时跳过分数音效。
- 同时播放的播放器上限 5 个，避免削波。

### 8.7 幕切换演出

| 元素 | 参数 |
|---|---|
| Banner | 幕名右侧滑入 20 tick，停留 60，滑出 20；y = 96，`fontSmall` |
| 色调过渡 | 背景 `ColorScale` 在 40 tick 内插值（天空偏暖 → 洞窟偏冷 → 熔岩偏红） |
| 路牌 | 文字改成 `acts[i+1].Name`，位置沿用现有实现 |

### 8.8 熔岩预警

喷发前 **30 tick** 必须给出信号，否则玩家会觉得被偷袭：

1. 熔岩面上方 1px 白热闪边，alpha 以 12 tick 为周期脉冲（0.2 → 0.9）。
2. 每 10 tick 轻微抖动 1px。
3. 表面火星密度临时翻倍。
4. rumble 从第 1 tick 就开始播，不要等上涨。

### 8.9 死亡归因

```go
type DeathCause int

const (
	CauseCrash DeathCause = iota // 撞击
	CauseLava                    // 灼烧
)
```

结算画面显示 `CRASHED` / `BURNED`。**玩家知道"我为什么死"是耐玩度的基础。**

### 8.10 可访问性

在 [display.go](../internal/game/display.go) 的全局设置里加：

```go
ScreenShake bool    // 默认 true
FlashScale  float64 // 0..1，闪屏与晕影统一乘以它
```

对光敏感的玩家是硬需求。

---

## 9. 实现路线图

| 阶段 | 内容 | 验收 |
|---|---|---|
| 0 | 间距像素化 + `Pattern/Queue/Idle`，随机生成包装成 `randomPattern` | 手感与现在一致 |
| 1 | `Director` + 单幕等价剧本 | 行为 100% 等价 |
| 2 | 第一、二幕模式接入 | 能完整跑完两幕 |
| 3 | `Effects`（震屏/停顿）+ 擦边 + 连击 + 音阶 | 手感明显提升 |
| 4 | 第三幕（走廊/摇摆/飞石/黑暗） | 落地 + 可通关 |
| 5 | 第四幕（`LavaRise` + 喷发拍 + 灼烧） | 熔岩不堵死缝隙 |
| 6 | 演出、结算归因、检查点、可访问性开关 | 完整一局 |

建议文件划分：

```
internal/game/director.go   导演与 Beat/Act 调度
internal/game/script.go     剧本数据（Act 表）
internal/game/pattern.go    PipeSpec / Pattern / Tuning
internal/game/rubble.go     横向飞石
internal/game/lava.go       LavaRise
internal/game/effects.go    震屏、停顿、离屏缓冲
internal/game/combo.go      擦边、连击、飘字
```

---

## 10. 测试清单

对整张剧本做数据校验（不需要图形环境，放进 [game_test.go](../internal/game/game_test.go)）：

```go
// 1) 缝隙不会窄到必死
assert Gap >= 130
// 2) 间距不会密到无法反应
assert Spacing >= 25 * speedMax        // 普通 5.0，困难 7.0
// 3) 高度差在速度上限下仍可爬
assert |Δcenter| <= 3.1 * Spacing / speedMax
// 4) 中心值（含摇摆）不越界
assert minCenter(Gap) <= Center ± WaveAmp <= maxCenter(Gap, 当前熔岩面)
// 5) 熔岩永远不淹没还需穿越的缝隙
assert LavaTop >= NextGapBottom(playerX) + 20
// 6) 飞石不会把通道堵死（每枚飞石都要有可通行的中心）
assert 存在 center 满足 center <= y - 45.5 || center >= y + 26 + 45.5
// 7) 同屏飞石不超过 2
assert len(rubble) <= 2
```

行为测试：

```go
// 停顿期间物理不变
before := player.Y; advance(3, withHitStop); assert player.Y == before
// 连击倍率
assert scorePerPipe(4) == 1
assert scorePerPipe(5) == 2
assert scorePerPipe(10) == 3
// 擦边阈值
assert nearMiss(edgeDist: 12) == true
assert nearMiss(edgeDist: 12.5) == false
// 震屏偏移有界
assert |ShakeOffset()| <= shakeAmp
// 站在熔岩里约 4 秒内死亡
assert deadWithin(LavaBurnTicks * 12 + 5)
```

调试模式额外画两条线：

- 红线 = `LavaRise.Top`
- 黄线 = `LavaRise.Floor`（一眼看出"为什么熔岩卡住不涨了"）

---

## 11. 新增常量一览

```go
// 导演 / 间距
const (
	PatternMinSpacingPerSpeed = 25.0  // Spacing 至少是速度上限的 25 倍
	BreatheClearance          = 220.0 // 空窗判定：最右管子离右边缘的距离
	MinPipeGap                = 130.0 // 任何模式允许的最小缝隙
	ClimbRate                 = 3.1   // 持续爬升速率，用于校验高度差
)

// 熔岩
const (
	LavaRiseMinTop    = 215.0
	LavaGapClearance  = 20.0
	LavaBurnTicks     = 18
	LavaBurnDamage    = 1
	LavaWarnTicks     = 30
)

// 第三幕：飞石与黑暗
const (
	RubbleW             = 26.0
	RubbleH             = 26.0
	RubbleExtraSpeed    = 1.0 // 相对卷动额外速度
	RubbleMargin        = 8.0 // 通道安全边距
	CaveDarkAlpha       = 0.55
	CaveLightRadius     = 190.0
	CaveDarkFadeTicks   = 300
	RockShrinkWarnTicks = 40
	RockShrinkAmount    = 25.0
	RockShrinkTicks     = 180
)

// 手感
const (
	HitStopTicks    = 3
	DeathStopTicks  = 12
	ShakeHitAmp     = 2.0
	ShakeHitTicks   = 6
	ShakeDeathAmp   = 3.0
	ShakeDeathTicks = 10
	NearMissPx      = 12.0
	ComboStep1      = 5  // 达到 5 连击，单根得分 +1
	ComboStep2      = 10 // 达到 10 连击，单根得分 +2（封顶）
	PopupTicks      = 30
	PopupRise       = 24.0
)
```

需要调整的现有常量：

| 常量 | 现在 | 建议 |
|---|---|---|
| `PipeInterval` | 100 tick | 删除，改为模式内 `Spacing`（像素） |
| `MaxGapDelta` | 80 | 只留给随机模式作者工具 |
| `ScrollSpeedRampTicks` | 900 | **600**（已改） |
| `ClearScore` | 90 | 已移除，通关改由剧本播完判定 |
| `HardSpeedMaxScale` | 1.5（上限 7.5） | **1.4（7.0）**（已改） |
| `InvulnTicks` | 60 | 保留，但熔岩走独立的 `LavaBurnTicks` |

---

## 12. 未决问题

1. **纵向摄像机**：第四幕是否值得做"摄像机随熔岩上移"的演出？会让模式表从绝对 Y 改成世界 Y，成本明显上升。
2. **道具二选一**：管子上同时挂两个图标，按位置拾取。能让"捡道具"变成"选道具"。
3. **局内三选一升级**：每 15 分弹一张升级卡（轻 roguelite）。会显著增加重玩价值，但也会稀释"纯技巧"定位。
4. **检查点与排行榜**：见 3.1，需要先定结算口径。（v1 已实现：从当前幕重开，分数退回本幕开头。）
5. **存档**：最高分/最远幕写进本地 JSON，与 README 里的"可以继续练手的点"合并实现。
6. **反馈层**（第 8 节）里的震屏、停顿、擦边连击：v1 尚未接入，留到下一轮。

---

## 13. 实现后的调整

写代码时有一件事改变了所有数值的推导：**一次拍翅固定爬升约 50px，而且无法「小拍」**。
`Jump()` 直接把速度赋成 −6.5，所以无论玩家怎么操作，一次拍翅就是 50px 的垂直位移。
由此得到两个硬约束：

1. **能稳定悬停的最小缝隙 ≈ 75 + 50 = 125px**，再留边距就是 140。草案里的 125–130 缝隙
   在纸面上「有 ±25 容差」，实际等于把整个拍翅幅度都用来对抗误差，几乎必碰。
2. **摇摆的缝隙还有额外限制**：它的横向移动速度不能超过玩家的爬升速度。
   `amp × 2π × speed / waveLen` 在速度为 7 时必须明显小于 3.1，所以 `waveLen` 从 220 提到 360，
   摇摆幅度从 ±22 降到 ±14。

其它调整：

- `BreatheClearance` 140 → **220**：140px 在速度上限下只有 28 tick，不够完成一次 80px 的高度调整。
- 困难模式**不再缩小缝隙**（`GapScale` 1.0）：按 0.9 缩放后最窄缝隙只有 112px，物理上无法稳定通过。
  难度改为由速度（上限 7.0）承担。
- `ScrollSpeedRampTicks` 900 → **600**：一局只有 65 秒，900 的曲线后半程几乎没有加速感。
- 剧本最终 52 根管子、约 3900 tick；普通难度下「自动驾驶」可以无伤跑完。

验证方式也写进了测试：`sim_test.go` 用同一个控制器跑完整张剧本，
任何模式被改成不可通过都会立刻失败，比人工试玩更早发现问题。
它同时覆盖飞石通道和熔岩上涨：熔岩的安全下限一旦算错，自动驾驶就会在第四幕撞死。
