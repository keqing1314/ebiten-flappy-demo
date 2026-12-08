package game

// 本文件集中存放「可调参数」。把数值集中在一处，调手感时只需要改这里。
//
// 坐标系说明：
// Ebitengine 的屏幕坐标原点在【左上角】，x 向右增大，y 向下增大，
// 可以把屏幕当成数学上的第四象限来看——y 越小越靠上。
// 所以「向上跳」在代码里就是给竖直速度一个负值。

const (
	// ScreenWidth、ScreenHeight 是「逻辑分辨率」，也就是游戏内部使用的那块虚拟画布。
	// 绘制代码只需按这个尺寸写，放大/缩小、黑边补全交给引擎的 Layout 处理。
	ScreenWidth  = 640
	ScreenHeight = 360

	// WindowScale 是窗口相对逻辑分辨率的倍数，2 表示默认 1280x720 的窗口。
	WindowScale = 2

	// TPS（Ticks Per Second）是 Update 每秒被调用的次数。
	// 固定 TPS 意味着每个 tick 的时长固定为 1/60 秒，
	// 于是下面所有「每 tick」的物理参数在任何机器上表现都完全一致。
	TPS = 60
)

const (
	// Gravity 是重力加速度，单位：像素/tick²。每个 tick 都把这一值累加到下落速度上。
	Gravity = 0.4
	// JumpVelocity 是拍一次翅膀赋予的竖直速度，负值表示向上。
	JumpVelocity = -6.5
	// MaxFallSpeed 是下落速度上限。没有它的话，速度太快时一帧位移可能超过障碍物宽度，
	// 出现「穿模」（直接从管子里穿过去）。
	MaxFallSpeed = 9.0

	// GroundHeight 是地面高度（像素），地面贴图 80x40，绘制时横向平铺。
	GroundHeight = 40.0
	// GroundTop 是地面上边缘的 y 坐标，也是角色的站立高度。
	GroundTop = ScreenHeight - GroundHeight

	// 熔岩地表火苗的动画帧与每帧持续 tick 数。
	FlameSpacing    = 110.0
	FlameFrameTicks = 7

	// 上涨熔岩的流动帧每帧持续 tick 数：6 帧、8 tick 一帧，约 0.8 秒循环一次。
	LavaFlowFrameTicks = 8

	// 熔岩洞的余烬粒子：数量固定，从熔岩表面升起后逐渐淡出。
	EmberCount   = 35
	EmberRiseMin = 0.6 // 上升速度范围，单位：像素/tick
	EmberRiseMax = 1.4
	EmberSway    = 5.0 // 左右摆动的最大幅度（像素）
	EmberLifeMin = 150 // 寿命范围（tick），60 tick = 1 秒
	EmberLifeMax = 280

	// PlayerX 是角色固定的水平位置（左边缘）。角色只做上下运动，横向不移动。
	PlayerX = 120.0

	// RunFrameTicks 是地面奔跑动画每帧持续的 tick 数。
	// 14 帧 × 3 tick = 42 tick（0.7 秒）跑完一圈，接近原视频约 0.58 秒的步频。
	RunFrameTicks = 3

	// ScrollSpeed 是开局时的卷动速度，单位：像素/tick。
	// 存活时间越长速度越快，曲线见 ScrollSpeedAt。
	ScrollSpeed = 3.0
	// ScrollSpeedMax 是卷动速度上限：再快玩家就来不及反应了，
	// 所以对数曲线最终会停在这个值上（约为开局的 1.7 倍）。
	ScrollSpeedMax = 5.0
	// ScrollSpeedRampTicks 决定提速的快慢：存活到这么多 tick 时，
	// 对数项 ln(1+ticks/ScrollSpeedRampTicks) 正好等于 ln 2。数值越大，前期提速越慢。
	// 一局约 75 秒，600 能让第三、四幕仍然保持加速感。
	ScrollSpeedRampTicks = 600.0
	// ScrollSpeedGain 是对数曲线的系数，决定速度总共能抬升多少。
	ScrollSpeedGain = 1.0

	// 困难模式的卷动速度：提速倍数是普通模式的 HardSpeedGainScale 倍，
	// 速度上限是普通上限的 HardSpeedMaxScale 倍。
	// 手写关卡比随机生成更吃节奏精度，所以上限没有拉到 1.5 倍。
	HardSpeedGainScale = 3.0
	HardSpeedMaxScale  = 1.4
	// PipeWidth 是管子的碰撞宽度，与 wall.png 的宽度（21px）一致。
	PipeWidth = 21.0
	// RandomPipeSpacing 是随机模式下相邻管子的横向间距（像素）。
	// 用像素而不是 tick，速度提升时管子才不会「越玩越稀」。
	RandomPipeSpacing = 300.0
	// PipeGapHeight 是上下两根管子之间的空隙高度，角色要从这里穿过。
	PipeGapHeight = 150.0
	// PipeGapMargin 是空隙中心距离屏幕上/下边缘的最小距离，
	// 避免空隙贴着屏幕边缘生成，玩家完全没有反应时间。
	PipeGapMargin = 25.0
	// MaxGapDelta 限制相邻两根管子空隙中心的高度差。
	// 一次跳跃大约能爬升 50px，如果高度差太大就会出现「根本来不及飞过去」的死局。
	MaxGapDelta = 80.0
)

// 空隙中心的取值范围。空隙的上边缘必须留在屏幕内，下边缘必须留在地面之上
// （再留出 margin），因此中心点的活动范围是 [上半段, 下半段]。
const (
	minGapCenter = PipeGapHeight/2 + PipeGapMargin
	maxGapCenter = ScreenHeight - GroundHeight - PipeGapHeight/2 - PipeGapMargin
)

// 血量与 HUD。
const (
	// MaxHearts 是初始血量（心数）。撞到管子、天花板、地板各扣半颗心，
	// 全部扣光才算失败。
	MaxHearts = 6

	// InvulnTicks 是受伤后的无敌时间（单位：tick，60 tick = 1 秒）。
	// 角色和管子重叠的状态往往要持续几十个 tick（管子从角色身上移过去需要时间），
	// 没有无敌时间的话一次碰撞就会掉光所有心。
	InvulnTicks = 60

	// HeartSize 是 HUD 上血条图标的显示尺寸（像素），贴图本身是 1024x1024，绘制时缩放。
	// HeartGap 是相邻两颗心的间距。
	HeartSize = 22.0
	HeartGap  = 6.0
	// HeartMarginX、HeartMarginY 是血条距离画面左上角的边距。
	HeartMarginX = 10.0
	HeartMarginY = 10.0

	// ShieldIconSize、ShieldIconOffsetY 是 HUD 上头盔图标的画布尺寸与垂直偏移。
	// 头盔贴图的图案只占画布高度的约 9/16（心形约占 7/8），所以画布要比心形图标大一些，
	// 再稍微上移，图案看起来才和心一样大、并排在同一行。
	ShieldIconSize    = 34.0
	ShieldIconOffsetY = -4.0
)

// 道具。
const (
	// ItemSpawnChance 是每根新管子携带道具的概率。
	ItemSpawnChance = 0.3
	// ItemSize 是道具在画面上的显示尺寸，同时也是它的碰撞盒边长。
	// 道具贴图四周留白较多，实际可见的图案大约是它的 2/3。
	ItemSize = 40.0

	// ItemHelmetCharges 是捡到一次头盔获得的免疫次数，MaxShield 是护盾层数上限。
	// 有护盾时碰撞只消耗护盾、不扣心血。
	ItemHelmetCharges = 3
	MaxShield         = 3

	// ItemShrinkScale 把角色缩小到原尺寸的 2/3（即缩小 1.5 倍）。
	// PlayerMinScale 是缩小的下限：再小就几乎撞不到东西了，道具会变成无敌。
	ItemShrinkScale = 1.0 / 1.5
	PlayerMinScale  = ItemShrinkScale
	// ItemShrinkTicks 是缩小效果的持续时间（5 秒），到期后角色自动恢复原尺寸。
	ItemShrinkTicks = 5 * TPS

	// ItemSlowAmount 是每个减速道具带来的永久减速量（像素/tick），
	// 减速不会把速度压到 ScrollSpeedFloor 以下。
	ItemSlowAmount   = 0.4
	ScrollSpeedFloor = 1.8
	// ItemSlowMinSpeed 是减速道具出现所需的最低卷动速度：
	// 速度还不够快时刷出减速道具没有意义，所以只在速度达标后才可能出现。
	ItemSlowMinSpeed = 3.5
)

// 关卡剧本（导演）与模式校验。
const (
	// BreatheClearance 是两拍之间额外留给玩家的空窗（像素）。
	// 它也决定「这一拍结束」的判定：最右那根管子要退到右边缘以内这么远。
	// 220px 在速度上限下约 44 tick，足够完成一次 80px 的高度调整。
	BreatheClearance = 220.0
	// MinPipeGap 是任何模式允许的最小缝隙。
	// 角色高 75，而一次拍翅固定爬升约 50px，所以缝隙至少要有 75+50+边距；
	// 再窄就变成纯运气而不是技巧。
	MinPipeGap = 130.0
	// PatternMinSpacingPerSpeed 是管子间距下限与速度上限的比值。
	// 间距太密时玩家来不及完成一次完整的上下调整。
	PatternMinSpacingPerSpeed = 25.0
	// ClimbRate 是持续爬升速率（像素/tick）：每 16 tick 拍一次翅膀，平均约 3.1。
	// 用来校验「相邻管子的高度差在速度上限下仍然爬得上去」。
	ClimbRate = 3.1
)

// 飞石（第三幕的横向障碍物）。
const (
	RubbleW = 26.0
	RubbleH = 26.0
	// RubbleExtraSpeed 是飞石相对卷动的额外速度。
	// 用「卷动 + 常数」而不是固定速度，才能保证任何速度下它都稳定地追上来。
	RubbleExtraSpeed = 1.0
	// RubbleMargin 是飞石与角色之间要求的安全边距。
	RubbleMargin = 8.0
)

// 奔跑段（地面跑跳）。
//
// 奔跑段里空中不能再拍翅膀，只有踩在地上才能起跳，所以角色会踏踏实实地沿着地面跑，
// 玩家只需要在障碍物前按一下跳过去。跳跃比飞行时的拍翅更高、更慢，
// 留出足够的时间从一块岩石上越过去。
const (
	// RunJumpVelocity 是奔跑段的起跳初速度（负值向上）。
	// 8.2 对应约 84px 的跳跃高度、41 tick 的滞空时间，比飞行时的拍翅膀更高，
	// 留出足够的时间从岩石上方越过去。
	RunJumpVelocity = -8.2
	// RunMinSpeed、RunMaxSpeed 是奔跑段的世界速度区间。
	// 下限防止减速道具把地面压到「一次跳跃跨不过一块石头」，
	// 上限保证困难模式后段不会快到「刚落地就撞上下一块石头」——
	// 奔跑段是节奏关，不是速度关。
	RunMinSpeed = 3.4
	RunMaxSpeed = 5.0
	// RunHitScale 是奔跑段碰撞盒的宽度比例。
	// 贴图里的角色比身体宽，留一点视觉余量，跳跃时机才不需要精确到帧。
	RunHitScale = 0.6
	// RunJumpBufferTicks 是奔跑段的起跳缓冲：落地前 6 tick 内按下的跳跃
	// 会保留到落地那一刻再触发，连续跳跃时不需要精确卡在落地帧上按。
	RunJumpBufferTicks = 6
	// MaxRunHazardH、MaxRunHazardW 是单个地面障碍物的最大尺寸。
	// 再高就跳不过去，再宽就会让「跑过去」变成只能贴着顶端蹭过去。
	MaxRunHazardH = 28.0
	MaxRunHazardW = 30.0
	// MinRunSpacing 是相邻两块地面障碍的最小间距：
	// 落回地面之后要留出再次起跳的时间。按 RunMaxSpeed 计算，
	// 240px 约等于 48 tick，比一次 41 tick 的跳跃多出 7 tick 的调整时间。
	MinRunSpacing = 240.0
)

// 熔岩上涨。
const (
	// LavaRiseMinTop 是熔岩面能升到的最高位置（越小越高），
	// 用它保证最后仍留下约 140px 的可飞行高度。
	LavaRiseMinTop = 215.0
	// LavaGapClearance 是熔岩面与「玩家还需要穿过的缝隙下边缘」之间保留的距离。
	LavaGapClearance = 20.0
	// LavaBurnTicks、LavaBurnDamage 是站在熔岩里时的灼烧节奏：
	// 约 3.6 秒烧完 6 颗心，比管子的一次性伤害快得多。
	LavaBurnTicks  = 18
	LavaBurnDamage = 1
	// LavaWarnTicks 是喷发前给出预警的时长。
	LavaWarnTicks = 30
)
