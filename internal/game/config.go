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

	// 熔岩洞的余烬粒子：数量固定，从熔岩表面升起后逐渐淡出。
	EmberCount   = 35
	EmberRiseMin = 0.6 // 上升速度范围，单位：像素/tick
	EmberRiseMax = 1.4
	EmberSway    = 5.0 // 左右摆动的最大幅度（像素）
	EmberLifeMin = 150 // 寿命范围（tick），60 tick = 1 秒
	EmberLifeMax = 280

	// 第一关（分数 < LevelTwoScore）是普通地面，第二关换成熔岩地面；
	// 达到 ClearScore 分即通关。
	LevelTwoScore = 5 // 这里是测试的时候才设置为5，正常是50
	ClearScore    = 90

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
	ScrollSpeedRampTicks = 900.0
	// ScrollSpeedGain 是对数曲线的系数，决定速度总共能抬升多少。
	ScrollSpeedGain = 1.0

	// 困难模式的卷动速度：提速倍数是普通模式的 HardSpeedGainScale 倍，
	// 速度上限是普通上限的 HardSpeedMaxScale 倍。
	HardSpeedGainScale = 3.0
	HardSpeedMaxScale  = 1.5
	// PipeWidth 是管子的碰撞宽度，与 wall.png 的宽度（21px）一致。
	PipeWidth = 21.0
	// PipeInterval 是每隔多少个 tick 生成一根新管子。
	PipeInterval = 100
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
