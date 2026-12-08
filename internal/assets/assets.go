// Package assets 负责加载游戏需要的资源：贴图与字体。
//
// 资源文件通过 go:embed 编译进二进制文件，因此编译出来的单个 exe 就能独立运行，
// 不需要再把 png 文件拷来拷去（这也是 Ebitengine 项目常见的发布方式）。
package assets

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"io/fs"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// imageFS 把 images 目录下按用途分组的 png 打进程序里。
// 注意：embed 只能包含当前目录及其子目录，所以资源文件必须放在本包内部。
// 原始高清素材放在 source/ 子目录中，不会被这条通配规则嵌入二进制。
//
//go:embed images/*/*.png
var imageFS embed.FS

// PlayerFrameCount 是主角飞行姿态的帧数，对应 images/player/feibi_fly0.png ~ feibi_fly13.png。
// 这 14 帧是从一段飞行动作视频中逐帧抽出的一个完整循环，绘制时按角色的竖直速度选择。
const PlayerFrameCount = 14

// PlayerRunFrameCount 是主角在地面上奔跑的动画帧数，对应 images/player/feibi_run0.png ~ feibi_run13.png。
// 这 14 帧正好构成一整圈跑步循环，播放顺序即文件序号。
const PlayerRunFrameCount = 14

// LavaFlameFrameCount 是熔岩地表火苗的动画帧数，对应 images/environment/lava_flame0.png ~ lava_flame2.png。
const LavaFlameFrameCount = 3

// Assets 是加载完成的资源集合。
//
// 贴图在加载时就已经解码并上传到 GPU（*ebiten.Image），
// 之后每一帧只需要调用 DrawImage，开销很小。
type Assets struct {
	Sky       *ebiten.Image // 背景，640x360，正好铺满逻辑画布
	Wall      *ebiten.Image // 土管，21x361
	Player    *ebiten.Image // 主角菲比的第一帧，77x75（标题画面用）
	Heart     *ebiten.Image // 血条图标（满心），1920x1920，绘制时按 HUD 尺寸缩放
	HeartHalf *ebiten.Image // 血条图标（半心），1920x1920，绘制时按 HUD 尺寸缩放

	// 地面贴图（80x40），由 tools/gen_ground.py 程序化生成，横向平铺时没有接缝。
	GroundNormal *ebiten.Image // 普通地面
	GroundLava   *ebiten.Image // 熔岩地面

	// 熔岩洞的场景资源。背景来自一张 AI 概念图，其余由 tools/gen_ground.py 生成。
	Cave          *ebiten.Image   // 洞窟背景，640x320，只覆盖地面上方的画面
	StalactiteTip *ebiten.Image   // 石钟乳贴图，41x120，下半截垂直翻转后当石笋用
	LavaEdge      *ebiten.Image   // 普通地面与熔岩地面的焦黑过渡带，44x40
	Signpost      *ebiten.Image   // 指向第二关的路牌，84x104
	LavaFlames    []*ebiten.Image // 熔岩地表跳动的火苗动画帧

	// LavaFlow 是上涨熔岩自身的流动动画帧（运行时程序化生成，可无缝平铺）。
	// 它和 GroundLava 是不同的素材：前者是翻滚的熔岩汤，后者是冷却的岩壳地面。
	LavaFlow []*ebiten.Image

	// Clouds 是天空的云朵贴图（两种尺寸），按视差滚动绘制。
	Clouds []*ebiten.Image

	// PlayerFrames 是主角的飞行姿态动画帧（77x75），
	// 由一段飞行动作视频逐帧抠图得到（原始帧见 source/feibi_fly_sheet.png）。
	PlayerFrames []*ebiten.Image
	// PlayerRunFrames 是主角在地面奔跑的动画帧（77x75），一个循环的 14 个动作，
	// 由一段跑步视频逐帧抠图得到（原始帧见 source/feibi_run_sheet.png）。
	PlayerRunFrames []*ebiten.Image

	// 道具图标（都是 1024x1024，绘制时按 ItemSize 缩放）。
	ItemHeart  *ebiten.Image // 恢复一颗心
	ItemHelmet *ebiten.Image // 头盔：免疫若干次碰撞
	ItemShrink *ebiten.Image // 缩小角色
	ItemSlow   *ebiten.Image // 降低卷动速度

	playerSource image.Image            // 未上传 GPU 的原始图像，用作窗口图标
	fontSource   *text.GoTextFaceSource // 字体源，可反复创建不同字号的样式
}

// Load 读取全部资源。任何一个资源缺失都会返回错误，方便尽早发现问题。
func Load() (*Assets, error) {
	dir, err := fs.Sub(imageFS, "images")
	if err != nil {
		return nil, fmt.Errorf("定位内嵌图片目录失败: %w", err)
	}

	a := &Assets{}

	// NewImageFromFileSystem 会解码 png 并生成可供 GPU 使用的 *ebiten.Image。
	// 第二个返回值是原始 image.Image，这里只有窗口图标用得上。
	if a.Sky, _, err = loadImage(dir, "background/sky.png"); err != nil {
		return nil, err
	}
	if a.Wall, _, err = loadImage(dir, "environment/wall.png"); err != nil {
		return nil, err
	}
	if a.GroundNormal, _, err = loadImage(dir, "environment/ground_normal.png"); err != nil {
		return nil, err
	}
	if a.GroundLava, _, err = loadImage(dir, "environment/ground_lava.png"); err != nil {
		return nil, err
	}
	if a.Cave, _, err = loadImage(dir, "background/cave_bg.png"); err != nil {
		return nil, err
	}
	if a.StalactiteTip, _, err = loadImage(dir, "environment/stalactite_tip.png"); err != nil {
		return nil, err
	}
	if a.LavaEdge, _, err = loadImage(dir, "environment/lava_edge.png"); err != nil {
		return nil, err
	}
	if a.Signpost, _, err = loadImage(dir, "environment/signpost.png"); err != nil {
		return nil, err
	}
	for _, name := range []string{"background/cloud0.png", "background/cloud1.png"} {
		img, _, err := loadImage(dir, name)
		if err != nil {
			return nil, err
		}
		a.Clouds = append(a.Clouds, img)
	}
	a.LavaFlames = make([]*ebiten.Image, LavaFlameFrameCount)
	for i := 0; i < LavaFlameFrameCount; i++ {
		name := fmt.Sprintf("environment/lava_flame%d.png", i)
		img, _, err := loadImage(dir, name)
		if err != nil {
			return nil, err
		}
		a.LavaFlames[i] = img
	}
	// 主角的动画帧：第 0 帧同时用作标题画面贴图和窗口图标。
	a.PlayerFrames = make([]*ebiten.Image, PlayerFrameCount)
	for i := 0; i < PlayerFrameCount; i++ {
		name := fmt.Sprintf("player/feibi_fly%d.png", i)
		img, src, err := loadImage(dir, name)
		if err != nil {
			return nil, err
		}
		a.PlayerFrames[i] = img
		if i == 0 {
			a.Player = img
			a.playerSource = src
		}
	}
	// 地面奔跑动画：14 帧循环，画布与飞行帧一致，切换时角色不会跳位。
	a.PlayerRunFrames = make([]*ebiten.Image, PlayerRunFrameCount)
	for i := 0; i < PlayerRunFrameCount; i++ {
		name := fmt.Sprintf("player/feibi_run%d.png", i)
		img, _, err := loadImage(dir, name)
		if err != nil {
			return nil, err
		}
		a.PlayerRunFrames[i] = img
	}
	if a.Heart, _, err = loadImage(dir, "hud/heart_full.png"); err != nil {
		return nil, err
	}
	if a.HeartHalf, _, err = loadImage(dir, "hud/heart_half.png"); err != nil {
		return nil, err
	}
	if a.ItemHeart, _, err = loadImage(dir, "items/item_heart.png"); err != nil {
		return nil, err
	}
	if a.ItemHelmet, _, err = loadImage(dir, "items/item_helmet.png"); err != nil {
		return nil, err
	}
	if a.ItemShrink, _, err = loadImage(dir, "items/item_shrink.png"); err != nil {
		return nil, err
	}
	if a.ItemSlow, _, err = loadImage(dir, "items/item_slow.png"); err != nil {
		return nil, err
	}

	// 上涨熔岩的流动帧：周期性噪声在运行时现算，不占用图片资源。
	a.LavaFlow = newLavaFlowFrames()

	// 使用 Ebitengine 官方示例自带的像素字体 PressStart2P。
	// 它只包含 ASCII 字形，所以界面上的文字使用英文（中文需要另外引入中文字体）。
	if a.fontSource, err = text.NewGoTextFaceSource(bytes.NewReader(fonts.PressStart2P_ttf)); err != nil {
		return nil, fmt.Errorf("解析字体失败: %w", err)
	}

	return a, nil
}

// loadImage 从内嵌的 images 目录解码一张 png，并统一补上出错文件的路径。
func loadImage(dir fs.FS, name string) (*ebiten.Image, image.Image, error) {
	img, src, err := ebitenutil.NewImageFromFileSystem(dir, name)
	if err != nil {
		return nil, nil, fmt.Errorf("加载 %s 失败: %w", name, err)
	}
	return img, src, nil
}

// NewFace 用内嵌字体创建一个指定字号（单位：像素）的文字样式。
// GoTextFace 本身很轻量，同一个字体源可以创建任意多个不同字号的样式。
func (a *Assets) NewFace(size float64) *text.GoTextFace {
	return &text.GoTextFace{Source: a.fontSource, Size: size}
}

// Icon 返回用于设置窗口图标的图像。
func (a *Assets) Icon() image.Image {
	return a.playerSource
}
