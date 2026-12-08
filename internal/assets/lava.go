package assets

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// 本文件在运行时生成「上涨熔岩」的流动贴图。
//
// 它和 environment 目录里的 ground_lava.png 是两个东西：
//   - ground_lava.png 是熔岩洞的「地面」：冷却的黑色岩壳 + 细小的橙色裂缝，
//     角色站上去会灼烧；
//   - 这里的 LavaFlow 是真正翻滚的熔岩汤：大面积明亮的橙黄色熔体，
//     只有零星的暗色结壳漂在上面。
//
// 贴图使用一组整数频率的正弦噪声合成，因此左右、上下都能无缝平铺；
// 每帧让相位整体前进，循环播放时就是缓慢流动的熔岩。
// 6 帧 × 8 tick ≈ 0.8 秒一圈，和火苗动画的节奏一致。

const (
	// LavaFlowFrameCount 是流动熔岩的循环帧数。
	LavaFlowFrameCount = 6
	// lavaTileSize 是单块流动熔岩贴图的边长（像素）。
	lavaTileSize = 64
)

// lavaWave 是合成噪声的一层正弦波。
// fx、fy 必须是整数，才能保证贴图在两个方向上周期为 1；
// speed 也取整数，播放到第 LavaFlowFrameCount 帧时相位正好回到起点。
type lavaWave struct {
	fx, fy float64
	amp    float64
	phase  float64
	speed  float64
}

// 频率偏向「横向条带」：fy 比 fx 大，噪声就会沿水平方向拉长，
// 看起来像一层层流动的熔岩，而不是一锅均匀的斑点。
var lavaWaves = []lavaWave{
	{fx: 0, fy: 2, amp: 1.00, phase: 0.0, speed: 1},
	{fx: 1, fy: 3, amp: 0.70, phase: 1.2, speed: -1},
	{fx: 2, fy: 1, amp: 0.50, phase: 2.4, speed: 2},
	{fx: 1, fy: 5, amp: 0.40, phase: 0.7, speed: -2},
	{fx: 3, fy: 4, amp: 0.25, phase: 3.6, speed: 1},
}

var (
	lavaCrust  = color.RGBA{R: 0x26, G: 0x0d, B: 0x08, A: 0xff}
	lavaDeep   = color.RGBA{R: 0x7a, G: 0x1c, B: 0x05, A: 0xff}
	lavaHot    = color.RGBA{R: 0xe8, G: 0x4a, B: 0x0a, A: 0xff}
	lavaBright = color.RGBA{R: 0xff, G: 0xa8, B: 0x1e, A: 0xff}
	lavaCore   = color.RGBA{R: 0xff, G: 0xe8, B: 0x7a, A: 0xff}
)

// newLavaFlowFrames 生成一整圈可无缝循环的熔岩流动帧。
func newLavaFlowFrames() []*ebiten.Image {
	frames := make([]*ebiten.Image, LavaFlowFrameCount)
	for f := 0; f < LavaFlowFrameCount; f++ {
		img := image.NewRGBA(image.Rect(0, 0, lavaTileSize, lavaTileSize))
		t := float64(f) / float64(LavaFlowFrameCount)
		for y := 0; y < lavaTileSize; y++ {
			for x := 0; x < lavaTileSize; x++ {
				img.SetRGBA(x, y, lavaPixel(lavaValue(x, y, t)))
			}
		}
		frames[f] = ebiten.NewImageFromImage(img)
	}
	return frames
}

// lavaValue 返回 (x, y) 处在相位 t 时的噪声值，范围 0~1。
func lavaValue(x, y int, t float64) float64 {
	u := 2 * math.Pi * float64(x) / lavaTileSize
	v := 2 * math.Pi * float64(y) / lavaTileSize

	// 一层缓慢移动的扭曲量，让条带不是笔直的水平线。
	// 相位同样按整圈推进，保证 t=1 时与 t=0 完全一致。
	warp := 0.22 * math.Sin(u+2*v-2*math.Pi*t)

	var sum, total float64
	for _, w := range lavaWaves {
		sum += w.amp * math.Sin(w.fx*u+w.fy*v+warp+w.phase+2*math.Pi*w.speed*t)
		total += w.amp
	}
	return math.Min(math.Max(0.5+0.5*sum/total, 0), 1)
}

// lavaPixel 把噪声值映射到熔岩的颜色带：暗色结壳 → 深红 → 橙 → 黄 → 白热。
func lavaPixel(v float64) color.RGBA {
	switch {
	case v < 0.12:
		return mixColor(lavaCrust, lavaDeep, v/0.12)
	case v < 0.34:
		return mixColor(lavaDeep, lavaHot, (v-0.12)/0.22)
	case v < 0.58:
		return mixColor(lavaHot, lavaBright, (v-0.34)/0.24)
	case v < 0.82:
		return mixColor(lavaBright, lavaCore, (v-0.58)/0.24)
	default:
		return lavaCore
	}
}

// mixColor 在两种颜色之间线性插值，t 会自动夹到 0~1。
func mixColor(a, b color.RGBA, t float64) color.RGBA {
	t = math.Min(math.Max(t, 0), 1)
	lerp := func(x, y uint8) uint8 {
		return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5)
	}
	return color.RGBA{
		R: lerp(a.R, b.R),
		G: lerp(a.G, b.G),
		B: lerp(a.B, b.B),
		A: 0xff,
	}
}
