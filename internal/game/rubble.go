package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// 本文件是第三幕的横向飞石。
//
// 为什么不是「洞顶落石」：角色横向固定（只有 Y 一个自由度），
// 竖直落下的石头会扫过屏幕上每一个高度，玩家无论怎么躲最终都会撞上。
// 改成横向飞行后，飞石只占据一条固定高度的通道，玩家只要在它经过时位于上方或下方即可。

// Rubble 是一枚横向飞来的碎石。
type Rubble struct {
	X, Y float64
	W, H float64
}

// Rect 返回飞石的碰撞盒。
func (r *Rubble) Rect() Rect {
	return Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

// RubbleField 管理屏幕上所有飞石。
type RubbleField struct {
	items []*Rubble
}

// NewRubbleField 创建空的飞石区域。
func NewRubbleField() *RubbleField {
	return &RubbleField{}
}

// Spawn 在指定位置投放一枚飞石。
func (f *RubbleField) Spawn(r Rubble) {
	f.items = append(f.items, &r)
}

// Items 返回当前所有飞石（调用方不应修改内容），供绘制与调试使用。
func (f *RubbleField) Items() []*Rubble {
	return f.items
}

// Clear 清空所有飞石（检查点重开时用）。
func (f *RubbleField) Clear() {
	f.items = nil
}

// Update 让所有飞石向左移动并回收出屏的那些。
// 飞石比世界卷动更快（+RubbleExtraSpeed），保证任何速度下都会稳定地追上来。
func (f *RubbleField) Update(speed float64) {
	move := speed + RubbleExtraSpeed
	alive := f.items[:0]
	for _, r := range f.items {
		r.X -= move
		if r.X+r.W > 0 {
			alive = append(alive, r)
		}
	}
	f.items = alive
}

// Collides 判断给定矩形是否撞到了任意一枚飞石。
func (f *RubbleField) Collides(body Rect) bool {
	for _, r := range f.items {
		if body.Intersects(r.Rect()) {
			return true
		}
	}
	return false
}

// 飞石的配色：深色底 + 亮面 + 拖在身后的尘土。
var (
	rubbleDark  = color.RGBA{R: 0x33, G: 0x2c, B: 0x27, A: 0xff}
	rubbleMid   = color.RGBA{R: 0x54, G: 0x49, B: 0x40, A: 0xff}
	rubbleLight = color.RGBA{R: 0x76, G: 0x68, B: 0x5a, A: 0xff}
)

// Draw 用几个像素方块画出一块崩落的石头，并在右侧留一条尘土拖尾。
// 全部用矢量绘制，不需要新增贴图。
func (r *Rubble) Draw(dst *ebiten.Image) {
	x, y := float32(r.X), float32(r.Y)

	// 主力块与高光面。
	vector.FillRect(dst, x+2, y+5, 20, 16, rubbleMid, false)
	vector.FillRect(dst, x+7, y+1, 13, 24, rubbleLight, false)
	// 暗部，让轮廓更清楚。
	vector.FillRect(dst, x+2, y+19, 20, 5, rubbleDark, false)

	// 向右（身后）的尘土拖尾。
	vector.FillRect(dst, x+22, y+8, 4, 3, rubbleDark, false)
	vector.FillRect(dst, x+24, y+13, 2, 2, rubbleDark, false)
}
