package assets

import (
	"math"
	"testing"
)

// TestLavaFlowTileIsSeamless 验证流动熔岩贴图在左右、上下都能无缝平铺。
// 平铺时第 N 列/行会接回第 0 列/行，所以两者的采样值必须相同。
func TestLavaFlowTileIsSeamless(t *testing.T) {
	for _, phase := range []float64{0, 1.0 / LavaFlowFrameCount, 0.37} {
		for i := 0; i < lavaTileSize; i++ {
			if a, b := lavaValue(0, i, phase), lavaValue(lavaTileSize, i, phase); math.Abs(a-b) > 1e-9 {
				t.Fatalf("左右接缝处不一致 y=%d phase=%v: %v vs %v", i, phase, a, b)
			}
			if a, b := lavaValue(i, 0, phase), lavaValue(i, lavaTileSize, phase); math.Abs(a-b) > 1e-9 {
				t.Fatalf("上下接缝处不一致 x=%d phase=%v: %v vs %v", i, phase, a, b)
			}
		}
	}
}

// TestLavaFlowAnimationLoops 验证动画在 LavaFlowFrameCount 帧之后回到起点，
// 并且相邻帧确实有变化（否则看起来就是静止的）。
func TestLavaFlowAnimationLoops(t *testing.T) {
	for y := 0; y < lavaTileSize; y++ {
		for x := 0; x < lavaTileSize; x++ {
			start := lavaValue(x, y, 0)
			loop := lavaValue(x, y, 1) // t=1 等于一整圈之后的 t=0
			if math.Abs(start-loop) > 1e-9 {
				t.Fatalf("动画没有无缝循环 x=%d y=%d: %v vs %v", x, y, start, loop)
			}
		}
	}

	changed := false
	for y := 0; y < lavaTileSize && !changed; y++ {
		for x := 0; x < lavaTileSize; x++ {
			a := lavaValue(x, y, 0)
			b := lavaValue(x, y, 1.0/LavaFlowFrameCount)
			if math.Abs(a-b) > 1e-6 {
				changed = true
				break
			}
		}
	}
	if !changed {
		t.Fatal("相邻两帧完全相同，熔岩不会流动")
	}
}
