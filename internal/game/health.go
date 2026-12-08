package game

// HalfHeartsPerHeart 是一颗心对应的半心数量。
// 血量内部以半颗心为单位存储，整数运算就能精确表示半血。
const HalfHeartsPerHeart = 2

// Health 记录玩家的血量，以及受伤后的短暂无敌时间。
//
// 无敌时间（i-frames）是「可以挨好几次打」这类玩法必不可少的一环：
// 角色撞到管子后，管子还要继续向左移动几十个 tick 才能从角色身上移过去，
// 这期间每一 tick 都会被判定为碰撞。如果没有无敌时间，一次碰撞就会把 6 颗心全部扣光。
type Health struct {
	halfHearts int // 剩余血量（单位：半颗心）
	maxHearts  int // 血量上限（单位：颗心）
	invuln     int // 剩余的无敌时间（tick），0 表示可以被再次伤害
	shield     int // 头盔提供的剩余免疫次数
	burn       int // 灼烧伤害的冷却（tick），与撞击无敌分开计算
}

// NewHealth 创建满血状态。
func NewHealth(max int) *Health {
	return &Health{halfHearts: max * HalfHeartsPerHeart, maxHearts: max}
}

// Update 每个 tick 调用一次，让无敌时间倒计时。
func (h *Health) Update() {
	if h.invuln > 0 {
		h.invuln--
	}
	if h.burn > 0 {
		h.burn--
	}
}

// Burn 处理一次熔岩灼烧。
//
// 与 Hurt 的区别：
//   - 冷却很短（LavaBurnTicks），因为熔岩是持续存在的危险，不是一次性碰撞；
//   - 不消耗护盾，头盔只挡撞击。
func (h *Health) Burn() bool {
	if h.burn > 0 || h.Dead() {
		return false
	}
	h.burn = LavaBurnTicks
	h.halfHearts -= LavaBurnDamage
	return true
}

// Burning 报告是否刚刚被灼烧过（用于闪烁提示）。
func (h *Health) Burning() bool { return h.burn > 0 }

// Hurt 处理一次碰撞：有护盾时消耗一层护盾，否则扣半颗心。
// 处于无敌时间中或已经死亡时返回 false，表示这次碰撞没有生效。
func (h *Health) Hurt() bool {
	if h.invuln > 0 || h.Dead() {
		return false
	}
	h.invuln = InvulnTicks
	if h.shield > 0 {
		h.shield--
		return true
	}
	h.halfHearts--
	return true
}

// AddShield 增加护盾层数（头盔道具），最多 MaxShield 层。
func (h *Health) AddShield(n int) {
	h.shield = min(h.shield+n, MaxShield)
}

// ShieldCharges 返回剩余护盾层数。
func (h *Health) ShieldCharges() int {
	return h.shield
}

// Heal 恢复 n 颗心（回血道具），不会超过上限。返回实际恢复的半心数。
func (h *Health) Heal(n int) int {
	before := h.halfHearts
	h.halfHearts = min(h.halfHearts+n*HalfHeartsPerHeart, h.MaxHalfHearts())
	return h.halfHearts - before
}

// HalfHearts 返回剩余血量（单位：半颗心）。
func (h *Health) HalfHearts() int { return h.halfHearts }

// Max 返回血量上限（单位：颗心）。
func (h *Health) Max() int { return h.maxHearts }

// MaxHalfHearts 返回血量上限（单位：半颗心）。
func (h *Health) MaxHalfHearts() int { return h.maxHearts * HalfHeartsPerHeart }

// Dead 报告血量是否已经耗尽。
func (h *Health) Dead() bool { return h.halfHearts <= 0 }

// Invulnerable 报告当前是否处于受伤后的无敌时间。
func (h *Health) Invulnerable() bool { return h.invuln > 0 }
