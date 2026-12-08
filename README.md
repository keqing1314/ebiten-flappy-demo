# Flappy Feibi

一个用 **完整 Ebitengine v2**（`github.com/hajimehoshi/ebiten/v2`）重写的入门示例。

最初的版本是基于 [miniten](https://github.com/eihigh/miniten) 的教学 demo——miniten 把窗口、帧循环、
输入、文字都封装好了，适合第一天上手，但看不到引擎真正的样子。
这个版本不再使用任何封装，全部改用 Ebitengine 原生 API，并按真实项目的结构拆分文件。

> 关卡与玩法的设计文档（四幕剧本、节奏化障碍、熔岩追逐）见 [doc/design.md](doc/design.md)。
> 四幕剧本、横向飞石与熔岩上涨已经实现；文档第 8 节的震屏/停顿/擦边连击仍是待办。

## 运行

```bash
go run .
```

编译成单个可执行文件（资源已通过 `go:embed` 打包进去，exe 可独立分发）：

```bash
go build -o ebiten-flappy-demo.exe .
```

环境要求：Go 1.25+。Windows / macOS / Linux 均可直接运行，无需安装任何 SDK 或运行库。

## 操作

| 操作 | 按键 |
| --- | --- |
| 拍翅膀 / 跳跃 / 开始 / 确认菜单选项 | 鼠标左键、触摸、`Space`、`Enter`、`↑`、`W` |
| 切换菜单选项 | `←` / `→` 或 `A` / `D`，也可以直接点击按钮 |
| 暂停 / 继续 | `Esc` 打开暂停菜单；在暂停菜单里再按一次 `Esc` 继续游戏 |
| 切换难度（标题画面） | `←` / `→` 或 `A` / `D`，也可以直接点难度按钮开始 |
| 切换窗口 / 全屏 | `F` 或 `F11`，也可以点击标题画面的 `WINDOWED` / `FULLSCREEN` 按钮 |
| 显示调试信息（FPS/TPS、碰撞盒） | `F1` |
| 返回主界面 / 退出游戏 | 暂停菜单里选择 `MAIN MENU` / `QUIT`；失败/通关画面选择 `RESTART` / `QUIT` |

> 飞行段按一次拍一次翅膀；**奔跑段**（HUD 显示 `RUN & HOP`）只有踩在地上时按才起跳，
> 空中再按无效。跳过一块地面岩石得 1 分。落地前 `RunJumpBufferTicks` 内按下的跳跃会保留到落地瞬间。
>
> 界面文字使用英文：内置的像素字体 PressStart2P 只包含 ASCII 字形。
> 想显示中文，需要在 `internal/assets` 里换成支持中文的字体（例如 M+ 或思源黑体）。

## 血量机制

角色默认有 **6 颗心**，左上角的血条会实时显示剩余血量：满心、半心分别用完整与半心图标表示，
已失去的槽位用半透明图标占位。

| 碰撞对象 | 效果 |
| --- | --- |
| 管子 | 扣半颗心，播放受伤音效 |
| 横向飞石 | 扣半颗心，播放受伤音效 |
| 奔跑段的地面岩石 | 扣半颗心，播放受伤音效 |
| 天花板 | 扣半颗心，角色被贴回屏幕内 |
| 普通地面 | 不扣血，角色被托在地面上 |
| 熔岩地面 | 扣半颗心，角色被托在地面上 |
| 上涨的熔岩 | 持续灼烧：每 18 tick 扣半颗心，不消耗护盾 |

- 撞击后有 60 tick（1 秒）的**无敌时间**，期间角色半透明闪烁，再次碰撞不会扣血。
  没有它的话，角色贴住管子/地面的那几十个 tick 会被连续判定为碰撞，一次失误就掉光所有心。
- 灼烧有自己更短的冷却（`LavaBurnTicks`）：熔岩是持续存在的危险，不能按一次性碰撞来算，
  否则玩家可以「躺在熔岩上蹭」十几秒。
- 有头盔护盾时，撞击优先消耗护盾、不扣心血；灼烧不吃护盾（见下面的「道具」）。
- 血量扣到 0 才算失败：此时播放死亡音效并进入结束画面（最后一击只播死亡音效，不叠受伤音效），
  由玩家选择 `RESTART`（重新开始）或 `QUIT`（退出游戏）。
- 血量、护盾、无敌时间的逻辑集中在 `internal/game/health.go`，与绘制、音效完全解耦，可以直接写单元测试。

## 关卡与地面

屏幕底部始终铺满一条连续滚动的地面（`ground.go`）：贴图 80x40，由
`tools/gen_ground.py` 程序化生成，横向平铺时没有接缝，也不会出现缺口。

一局由 [`internal/game/script.go`](internal/game/script.go) 的剧本驱动，分四幕、约 52 根管子，
外加两段奔跑段的 7 块地面岩石（约 75 秒）：

| 幕 | 主题 | 机制 |
| --- | --- | --- |
| ACT 1 SKY | 天空 | 大缝隙 → 阶梯 → 呼吸缝 → **落地奔跑** |
| ACT 2 CLOUDS | 云层 | 一高一低 → 双连击 → 摇摆的管子 → **落地奔跑（更密）** |
| ACT 3 CAVE | 熔岩洞 | 收窄走廊 → 摇摆石钟乳 → 横向飞石 |
| ACT 4 LAVA | 熔岩湖 | 熔岩上涨 + 高位石柱 → 逃生 |

> 天空和云层两幕的收尾各有一段**奔跑段**：没有管子，角色落回草地，只能用跳跃越过一排岩石。
> 这段时间空中不能拍翅膀（只有踩在地上才能起跳），所以会真正用到 14 帧的奔跑动画。
> 每越过一块岩石得 1 分，HUD 会显示 `RUN & HOP` 提示。

- 导演（`director.go`）按「幕 → 拍」播放剧本：每一拍排一组手写模式，排完后等屏幕右边缘
  空出 `BreatheClearance` 像素再进入下一拍，节奏自带呼吸感；幕之间还能插入没有管子的
  「喷发拍」专门制造紧张时刻。
- 模式由 `pattern.go` 的 `PipeSpec` 逐根描述（间距、空隙中心、空隙高度、摇摆幅度）。
  所有数值都用像素而不是 tick：速度变快只会压缩玩家的反应时间，不会改变模式形状。
- 剧本用 `validateScript` 做几何校验：缝隙不小于 `MinPipeGap`、间距不小于
  `25 × 速度上限`、相邻高度差不超过持续爬升能力、摇摆后的中心不越界。
- 地面是实心的：角色掉到地面顶部会被托住，竖直速度清零，不会陷到画面底部。
- 进入熔岩洞时不会瞬间整块切换：熔岩区域从屏幕右侧出现，随地面同速向左滚动，
  角色真正走进熔岩区域后才开始扣血。交界处会放一段焦黑过渡带，而不是生硬的竖线。
- 天空会被熔岩洞背景从右向左逐渐遮住：滑入时洞窟背景按横条拆开绘制，每条按正弦错开几像素，
  形成起伏的岩石切口，配合一层压暗的阴影过渡；完全进入溶洞后整块贴图一次画出，
  不会残留接缝。洞口区域会清空障碍物并暂停出怪，玩家能先看清洞口再面对石钟乳。
- 熔岩区域内的障碍物换成从洞顶垂下的石钟乳和从地面升起的石笋（共用同一张贴图，
  下半截垂直翻转后当石笋用），熔岩地表会散布跳动的小火苗，洞里飘着余烬粒子。
- 洞口前会出现一块写着 `ACT 3` 的路牌，和地面一起向左滚动，提前提示下一幕。
- 第三幕加入横向飞石（`rubble.go`）：竖直落石在「横向固定、只能上下移动」的游戏里
  无法躲避，所以改成沿固定高度横飞——玩家只要在它经过时位于上方或下方即可。
- 第四幕的熔岩会上涨（`lava.go`）：只在没有管子的喷发拍上涨，并且有安全下限，
  永远不会淹没玩家还需要穿过的缝隙；被熔岩埋掉的管身不再参与碰撞。
- 熔岩洞**不再整体压暗**：这是被熔岩照亮的洞窟，而不是需要提灯的黑山洞。
  底部熔岩提供暖光，石钟乳、余烬和火焰都保持清晰可读。
- 上涨的熔岩使用**独立的一套流动贴图**（运行时生成的 6 帧无缝纹理，见 `assets/lava.go`），
  不和地面的 `ground_lava.png`（冷却岩壳）复用素材；表面还有一条随熔岩流动起伏的亮边。
- 当前幕名显示在分数正下方；剧本播完即通关，复用结束画面的菜单。
- 管子的空隙范围已经扣除了地面高度，保证空隙下边缘始终留在地面之上。

## 道具

道具随机出现在管子空隙的中心，跟着管子一起移动，角色经过时自动拾取。
每根新管子有 30% 的概率携带一个道具，种类按权重随机：

| 道具 | 效果 | 出现条件 | 权重 |
| --- | --- | --- | --- |
| 心 | 恢复 1 颗心（不超过上限，可补满半心） | 血不满时 | 40 |
| 头盔 | 获得 3 层护盾，碰撞只消耗护盾、不扣血 | 护盾未满时 | 30 |
| 缩小 | 角色缩小到 2/3（缩小 1.5 倍），碰撞体积同步变小，持续 5 秒 | 无（重复拾取刷新持续时间） | 20 |
| 减速 | 永久降低卷动速度 0.4 像素/tick（不低于 1.8） | 当前速度 ≥ 3.5 时 | 10 |

- 头盔图标画在血条后面，图案大小与心形一致；每被撞一次就变淡一层，用完消失。
- 缩小有下限（`PlayerMinScale`），不会小到几乎撞不到东西；缩放时角色中心保持不动。
  效果只持续 `ItemShrinkTicks`（5 秒），到期自动恢复原尺寸，期间再捡到会重新计时。
- 减速只在速度够快时才会刷出，并且不会把速度压到 `ScrollSpeedFloor` 以下，避免前期过早变简单。
- 拾取先于碰撞判定：刚捡到的头盔能挡住同一 tick 的碰撞，缩小也能让本 tick 的碰撞盒立刻变小。

**扩展新道具**只需要三步：在 `item.go` 加一个 `ItemKind` 常量、把贴图放进 `internal/assets/images/items`
并在 `assets.go` 里加载、在 `itemSpecs` 表里加一项（权重、出现条件、贴图、`Apply` 效果）。
生成、绘制、拾取流程（`PipeField` / `playScene`）都不需要改动。

## 项目结构

```text
ebiten-flappy-demo/
├── main.go                      程序入口：窗口设置 + 启动游戏循环
├── go.mod / go.sum
├── tools/
│   └── gen_ground.py            程序化生成普通/熔岩地面贴图（需要 Pillow）
└── internal/
    ├── assets/
    │   ├── assets.go            go:embed 加载贴图与字体
    │   ├── lava.go              运行时生成上涨熔岩的流动帧（无缝可平铺）
    │   ├── images/              运行时贴图（嵌入二进制），按用途分组
    │   │   ├── background/      天空、洞窟背景、云朵
    │   │   ├── environment/     土管、地面、熔岩、石钟乳、路牌、火苗
    │   │   ├── player/          菲比飞行与奔跑动画帧
    │   │   ├── items/           四个道具图标
    │   │   └── hud/             满心 / 半心图标
    │   └── source/              原始高清素材（不嵌入二进制）
    ├── game/
    │   ├── game.go              Game：实现 ebiten.Game（Update / Draw / Layout）
    │   ├── scene.go             Scene 接口（画面状态机）
    │   ├── scene_title.go       标题画面
    │   ├── scene_play.go        游戏画面
    │   ├── scene_pause.go       暂停菜单（返回主界面 / 退出游戏）
    │   ├── scene_gameover.go    结束画面（重新开始 / 退出游戏）
    │   ├── player.go            主角：重力 + 跳跃的速度积分
    │   ├── ground.go            地面 / 熔岩洞：平铺滚动、熔岩边界、火焰带、洞窟背景
    │   ├── director.go          关卡导演：按「幕 → 拍」播放剧本
    │   ├── script.go            四幕剧本与全部手写模式
    │   ├── pattern.go           模式数据结构（PipeSpec / Pattern / Tuning）与可达性校验
    │   ├── run.go               奔跑段：地面岩石、生成队列与跳跃校验
    │   ├── rubble.go            第三幕的横向飞石
    │   ├── lava.go              第四幕上涨的熔岩（流动帧 + 起伏表面）
    │   ├── difficulty.go        难度模式与卷动速度曲线
    │   ├── display.go           显示模式（窗口 / 全屏）
    │   ├── health.go            血量、护盾、无敌时间与熔岩灼烧
    │   ├── item.go              道具系统（种类登记表 / 出现条件 / 拾取效果）
    │   ├── pipe.go              管子与管子管理器（按间距生成 / 摇摆 / 计分 / 回收 / 携带道具）
    │   ├── input.go             统一的输入抽象（键盘 / 鼠标 / 触摸）
    │   ├── draw.go              绘制工具（贴图、云层视差、带阴影的文字、调试线框）
    │   ├── rect.go              矩形与 AABB 碰撞
    │   ├── config.go            所有可调参数
    │   ├── game_test.go         纯逻辑单元测试
    │   └── sim_test.go          自动驾驶跑完整张剧本的端到端测试
    └── sound/
        ├── sound.go             合成音效 + 解码内嵌 mp3
        ├── hurt.mp3             受伤音效素材（go:embed 打包）
        └── death.mp3            死亡音效素材（go:embed 打包）
```

## 和 miniten 版本的对应关系

| miniten | Ebitengine |
| --- | --- |
| `miniten.Run(draw)` | 实现 `ebiten.Game` 接口 + `ebiten.RunGame(g)` |
| 全局变量 + `draw()` 里既算又画 | `Update()` 只算逻辑，`Draw()` 只画画面 |
| `miniten.IsClicked()` + 手写 `isPrevClicked` | `inpututil.IsKeyJustPressed` / `IsMouseButtonJustPressed` |
| `miniten.Println(...)` | `text/v2` 渲染真实字体（任意字号、对齐、描边） |
| `miniten.DrawImage("x.png", x, y)` | `ebitenutil` 载入为 `*ebiten.Image` + `DrawImage` + `GeoM` |
| 固定 640x360、无法缩放 | `Layout` 定义逻辑分辨率，窗口可自由拖动缩放，引擎负责等比缩放与黑边 |

## 关键概念（对应到代码）

**游戏循环与 TPS/FPS**
引擎反复调用 `Game.Update`（固定 60 次/秒，由 `ebiten.SetTPS` 决定）和 `Game.Draw`
（由显示器刷新率决定）。两者频率不同，所以**绝不能在 `Draw` 里改状态**，否则游戏速度会随显示器变化。
调试模式下底部会显示实际的 TPS/FPS（见 `game.go`）。

**逻辑分辨率**
`Layout` 固定返回 `640x360`，绘制代码只关心这块虚拟画布，窗口大小、缩放、黑边全部交给引擎。

**速度积分**
`player.go` 用的是 `速度 += 重力；位置 += 速度` 的固定步长积分，
配合 `MaxFallSpeed` 防止高速下落时穿透障碍物。

**碰撞检测**
`rect.go` 实现轴对齐矩形（AABB）相交判定，`pipe.go` 把每根管子拆成上下两个矩形。
按 `F1` 可以看到实际参与判定的矩形。

**角色动画**
主角有两套动画，按「是否踩在地面上」切换（`Player.Grounded`，由场景在落地判定时置位）：

- **飞行姿态**：不是按时间播放的循环动画，而是由竖直速度直接选帧：`Player.Frame` 把
  `VelY ∈ [JumpVelocity, MaxFallSpeed]` 映射到 14 帧中的一帧——起跳和上升时靠前的帧，
  下落越快越靠后。动作和运动完全同步，也不会出现「站着不动还在挥手」的违和感。
- **地面奔跑**：`assets.PlayerRunFrames` 是 14 帧的跑步循环，`RunFrame` 每 `RunFrameTicks` 个
  tick 换一帧、跑完一圈从头再来。世界一直在向左滚动，角色看起来就像沿着地面奔跑；一起跳立刻换回飞行姿态。
  奔跑动画用只在地面上增长的 `runTicks` 驱动：起跳后脚步停住，落地再从第 0 帧开始。
  天空/云层两幕收尾的**奔跑段**会强制使用这套动画——那里空中不能拍翅膀，只有落地才能起跳
  （`RunJumpVelocity`），玩家必须连续跳过一排地面岩石。

两套帧图都缩放到 77x75 的同一块画布上，所以落地、起跳时角色不会跳位。
新增飞行帧只需把图片按顺序放进 `images/player/`，并把 `assets.PlayerFrameCount` 改成新数量；
奔跑帧同理改 `assets.PlayerRunFrameCount`。

飞行帧取自一段飞行动作视频：逐帧抠掉浅色背景后缩放到 77x75。
14 帧的高清原图见 `source/feibi_fly_sheet.png`（7 列 × 2 行），改动后可以重新导出。
奔跑帧取自一段跑步视频：逐帧抠掉浅色背景、按脚底基线对齐后缩放到 77x75。
14 帧的高清原图见 `source/feibi_run_sheet.png`（7 列 × 2 行，正好一圈），改动后可以重新导出。

**难度曲线**
标题画面可以选择难度，两种模式只有卷动速度曲线不同。`difficulty.go` 的 `SpeedAt` 让速度随存活时间按对数增长：

```text
speed = min(该难度上限, ScrollSpeed + ScrollSpeedGain*提速倍数*ln(1+ticks/ScrollSpeedRampTicks))
```

| 模式 | 开局速度 | 提速倍数 | 速度上限 |
| --- | --- | --- | --- |
| `NORMAL` | 3.0 | 1× | 5.0 |
| `HARD` | 3.0 | 3× | 7.5（普通上限的 1.5 倍） |

困难模式开局和普通一样，但提速快 3 倍，约 52 秒到达 7.5 的上限；之后无论玩多久都不会更快。
对数曲线保证了前期提升明显、之后逐渐放缓，上限则保证无论玩多久都不会快到无法反应。
难度由标题画面选择，失败重来时沿用同一难度。

**显示设置**
标题画面下方可以选择 `WINDOWED` / `FULLSCREEN`，也可以在任意画面按 `F` 或 `F11` 切换。
设置保存在 `Game` 里，进入游戏、结束画面后依然有效。
场景代码只修改 `Game.display` 状态，真正的 `ebiten.SetFullscreen` 在同一个 tick 的 `Update` 结束时
由 `applyDisplay` 统一调用——这样纯逻辑单元测试不需要图形环境也能验证按钮与选择逻辑。
全屏时引擎会把 640x360 的逻辑画布等比放大到显示器（保持宽高比，多余区域补黑边），
因此 `Layout` 与所有绘制代码都不需要改动。

**暂停与结束菜单**
`Esc` 不再直接退出程序，而是把当前画面包进 `pauseScene` 并显示 `MAIN MENU` / `QUIT` 两个选项；
再按一次 `Esc` 会恢复原来的场景（暂停期间原场景不会 Update，所以画面保持定格）。
失败画面同样不再「按一下 Space 就直接重开」，而是显示 `RESTART` / `QUIT`，由玩家确认后才执行。
两个菜单都支持 `←` / `→` 切换、`Space` / `Enter` 确认，也可以直接用鼠标/触摸点击按钮。
`pauseScene` 只持有被暂停场景的引用，不复制任何游戏状态，因此可以盖在标题、游戏或失败画面上复用。

**资源打包**
`assets.go` 用 `//go:embed images/*/*.png` 把图片编译进二进制。
主角的 14 张飞行帧 `images/player/feibi_fly0.png` ~ `images/player/feibi_fly13.png` 与 14 张奔跑帧
`images/player/feibi_run0.png` ~ `images/player/feibi_run13.png`，分别取自 `source/feibi_fly_sheet.png`
和 `source/feibi_run_sheet.png`，抠图后统一缩放到 77x75 作为运行时版本。
熔岩洞背景 `images/background/cave_bg.png` 来自一张 AI 概念图：缩放到 640x320，
保留底部的熔岩暖光；运行时**不再叠加整屏压暗**（只在洞口滑入时压暗左侧一小段天空，
避免生硬的竖线）。高清版本见 `source/cave_bg.png`。
两张地面贴图 `images/environment/ground_normal.png` / `images/environment/ground_lava.png`、
石钟乳 `images/environment/stalactite_tip.png`（石钟乳和石笋共用这一张）、
焦黑过渡带 `images/environment/lava_edge.png`、路牌 `images/environment/signpost.png`、
3 帧火苗 `images/environment/lava_flame0~2.png` 和云朵 `images/background/cloud0~1.png`
都由 `tools/gen_ground.py` 直接生成（无需任何外部素材）。
修改脚本里的配色后运行 `py -3 tools/gen_ground.py` 即可重新生成（需要 Pillow）。

上涨熔岩的流动帧（6 张 64x64 的无缝纹理）不占用图片文件，而是在 `internal/assets/lava.go`
里用整数频率的正弦噪声在运行时现算：频率取整数保证左右、上下都能无缝平铺，每帧推进固定相位，
播放起来就是缓慢流动的熔岩。它和地面用的 `ground_lava.png` 是两套完全不同的素材。
`source/ground_normal_alt.png` / `ground_lava_alt.png` 是备用纹理（当前未使用）。
`source/` 子目录不参与 embed，避免把高清原图打进二进制。

**音效**
跳跃、得分音效由 `sound.go` 直接用代码算出 PCM 数据（16 位、双声道、44100Hz），
交给 `audio.NewPlayerFromBytes` 播放：跳跃是一记合成的底鼓（音高快速下滑 + 指数衰减 + 鼓槌短音），
得分是两段方波。受伤、死亡音效 `hurt.mp3` / `death.mp3`
用 `go:embed` 打包进二进制，运行时由 `audio/mp3` 流式解码，并按音频上下文的采样率重采样。
没有音频设备时会自动静音，不影响游戏。

## 可调参数

都在 [`internal/game/config.go`](internal/game/config.go)：

| 参数 | 含义 | 默认值 |
| --- | --- | --- |
| `ScreenWidth` / `ScreenHeight` | 逻辑分辨率 | 640 x 360 |
| `WindowScale` | 窗口相对逻辑分辨率的倍数 | 2 |
| `TPS` | 每秒逻辑更新次数 | 60 |
| `Gravity` | 重力加速度（像素/tick²） | 0.4 |
| `JumpVelocity` | 每次拍翅膀的初速度 | -6.5 |
| `MaxFallSpeed` | 下落速度上限 | 9.0 |
| `GroundHeight` | 地面高度（像素） | 40 |
| `FlameSpacing` | 熔岩地面相邻火苗的间距（像素） | 110 |
| `FlameFrameTicks` | 火苗动画每帧持续时间（tick） | 7 |
| `EmberCount` | 熔岩洞余烬粒子数量 | 45 |
| `EmberRiseMin` / `EmberRiseMax` | 余烬上升速度范围（像素/tick） | 0.6 / 1.4 |
| `EmberLifeMin` / `EmberLifeMax` | 余烬寿命范围（tick） | 150 / 280 |
| `ScrollSpeed` | 开局卷动速度（像素/tick） | 3.0 |
| `ScrollSpeedMax` | 卷动速度上限（存活再久也不会超过） | 5.0 |
| `ScrollSpeedRampTicks` | 提速的时间尺度（tick），越大前期提速越慢 | 600 |
| `ScrollSpeedGain` | 对数曲线的增速系数 | 1.0 |
| `HardSpeedGainScale` | 困难模式的提速倍数 | 3.0 |
| `HardSpeedMaxScale` | 困难模式上限相对普通上限的倍数 | 1.4 |
| `RandomPipeSpacing` | 随机模式下相邻管子的横向间距（像素） | 300 |
| `PipeGapHeight` | 默认空隙高度 | 150 |
| `MaxGapDelta` | 随机模式下相邻管子空隙中心的最大高度差 | 80 |
| `BreatheClearance` | 两拍之间留给玩家的空窗（像素） | 220 |
| `MinPipeGap` | 任何模式允许的最小缝隙 | 130 |
| `PatternMinSpacingPerSpeed` | 间距下限 / 速度上限 | 25 |
| `ClimbRate` | 持续爬升速率（像素/tick），用于校验高度差 | 3.1 |
| `RubbleExtraSpeed` | 飞石相对卷动的额外速度 | 1.0 |
| `RubbleMargin` | 飞石与角色之间要求的安全边距 | 8 |
| `RunJumpVelocity` | 奔跑段的起跳初速度（比拍翅膀更高） | -8.2 |
| `RunMinSpeed` / `RunMaxSpeed` | 奔跑段的世界速度区间（太慢跳不过去，太快来不及落地） | 3.4 / 5.0 |
| `RunHitScale` | 奔跑段碰撞盒宽度相对贴图的比例（宽容判定） | 0.6 |
| `RunJumpBufferTicks` | 落地前按下的跳跃保留多久（起跳缓冲） | 6 |
| `MaxRunHazardH` / `MaxRunHazardW` | 地面岩石的最大高度 / 宽度 | 28 / 30 |
| `MinRunSpacing` | 相邻地面岩石的最小间距（落地后的调整时间） | 240 |
| `LavaFlowFrameTicks` | 上涨熔岩流动动画每帧持续时间（tick） | 8 |
| `LavaRiseMinTop` | 熔岩面能升到的最高位置（越小越高） | 215 |
| `LavaGapClearance` | 熔岩面与还需穿越的缝隙之间保留的距离 | 20 |
| `LavaBurnTicks` / `LavaBurnDamage` | 灼烧冷却（tick）/ 每次扣多少半心 | 18 / 1 |
| `MaxHearts` | 初始血量（心数） | 6 |
| `InvulnTicks` | 受伤后的无敌时间（tick） | 60 |
| `HeartSize` | HUD 上心形图标的显示尺寸 | 22 |
| `ItemSpawnChance` | 每根管子携带道具的概率 | 0.3 |
| `ItemSize` | 道具的显示尺寸 / 碰撞盒边长 | 40 |
| `ItemHelmetCharges` / `MaxShield` | 头盔免疫次数 / 护盾上限 | 3 / 3 |
| `ItemShrinkScale` / `PlayerMinScale` | 缩小比例 / 缩小下限 | 2/3 |
| `ItemShrinkTicks` | 缩小持续时间（tick） | 300（5 秒） |
| `ItemSlowAmount` | 单次减速量（像素/tick） | 0.4 |
| `ScrollSpeedFloor` | 减速后的速度下限 | 1.8 |
| `ItemSlowMinSpeed` | 减速道具出现的速度门槛 | 3.5 |

## 测试

```bash
go test ./...
```

覆盖的是不依赖窗口/GPU 的纯逻辑：矩形碰撞、跳跃与重力、管子按像素间距生成、计分与回收、
血量机制（无敌时间内不重复扣血、灼烧有独立冷却且不吃护盾、血量耗尽才判负、
撞天花板会扣血并把角色贴回屏幕内），地面与关卡（普通地面安全站立、熔岩区域随地面滚入、
被熔岩淹没的管身不再碰撞、熔岩的安全下限不会堵死缝隙），道具（护盾吸收碰撞、回血封顶、
缩小下限、出现条件与拾取），随存活时间提升的卷动速度（对数增长、增速逐渐放缓、始终不超过上限），
难度曲线（两种模式同起点、困难提速 3 倍且上限为普通的 1.4 倍），剧本校验（缝隙、间距、
高度差、飞石通道全部可达），奔跑段（岩石生成、计分、碰撞、模式校验、空中不能起跳），
以及标题画面的按钮布局、显示模式选择、暂停/失败菜单的选项切换。

还有一个「自动驾驶」端到端测试：用简单的「朝空隙中心飞、低了就拍」控制器无伤跑完整张剧本，
它同时覆盖了摇摆管子、横向飞石与熔岩上涨——只要关卡设计出现死局，这个测试就会立刻失败。
这类逻辑抽成纯函数后，测试跑得飞快，也不需要图形环境。

## 可以继续练手的点

- 背景无缝滚动（两张图接力平移，用 `GeoM` 平移）
- 用 `audio.NewInfiniteLoop` 加一段循环背景音乐
- 把最高分写进本地 JSON 文件，实现真正的「一直保存」
- 把显示模式也写进本地配置，让下次启动时保持上次的选择
- 碰撞盒可视化做成可切换的开关，观察「视觉边缘」和「判定边缘」的差异
- 试试 `ebiten.SetCursorMode`、`ebiten.SetFullscreen`、自定义着色器（`Kage`）
