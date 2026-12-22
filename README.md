# distinctigo

`distinctigo` 是 [distinctipy](https://github.com/alan-turing-institute/distinctipy) 核心算法的 Go 实现，提供一组函数用于生成视觉上彼此可区分的颜色，支持任意数量的颜色生成、排除已有颜色、柔和色调（pastel）、色盲模拟以及并发安全地持续分配颜色。

matplotlib 等常见定性色图通常不超过 20 种颜色；在需要更多颜色的场景下，`distinctigo` 可以生成任意长度的颜色列表，并让每个新颜色尽可能与已有颜色在视觉上不同。

## 与 distinctipy 的对应关系

| distinctipy | distinctigo |
| --- | --- |
| `distinctipy.get_colors(N)` | `distinctigo.GetColors(N, nil, false, 0, distinctigo.DefaultAttempts, distinctigo.Normal, nil)` |
| `distinctipy.get_colors(N, existing_colors)` | `distinctigo.GetColors(N, existingColors, false, 0, distinctigo.DefaultAttempts, distinctigo.Normal, nil)` |
| `distinctipy.get_colors(N, pastel_factor=0.7)` | `distinctigo.GetColors(N, nil, false, 0.7, distinctigo.DefaultAttempts, distinctigo.Normal, nil)` |
| `distinctipy.get_text_color(background_color)` | `distinctigo.GetTextColor(backgroundColor, 0.5)` |
| `distinctipy.invert_colors(colors)` | `distinctigo.InvertColors(colors)` |
| `distinctipy.colorblind.simulate_colors(colors, colorblind_type)` | `distinctigo.Filter(color, distinctigo.Deuteranomaly)` |
| `distinctipy.get_colors(..., colorblind_type)` | `distinctigo.GetColors(..., distinctigo.Deuteranomaly, nil)` |

`color_swatch`、`get_colormap` 等依赖 matplotlib 的可视化辅助功能未包含在本库中。

## 功能

- 生成 N 个视觉上可区分的颜色：`GetColors`
- 生成与已有颜色列表区分度尽可能高的颜色
- 生成柔和色调颜色（`pastelFactor`）
- 为任意背景色选择黑色或白色作为最佳文字颜色：`GetTextColor`
- 反转颜色：`InvertColors`
- 模拟色盲视觉下的颜色，并按色盲类型生成区分度最高的颜色：`Filter`、`ColorBlindType`
- 颜色与 HEX、0-255 RGB 之间的转换：`GetHex`、`HexToRGBFloat`、`GetRGB256`
- 并发安全的持续颜色分配器：`Generator`

## 使用

### 生成一批可区分颜色

```go
import "github.com/PaienNate/distinctigo"

// 生成 36 个视觉上可区分的颜色（默认排除白色与黑色）
colors := distinctigo.GetColors(36, nil, false, 0, distinctigo.DefaultAttempts, distinctigo.Normal, nil)

// 排除已有颜色，并生成柔和色调
existing := []distinctigo.Color{distinctigo.White, distinctigo.Black}
more := distinctigo.GetColors(10, existing, false, 0.7, distinctigo.DefaultAttempts, distinctigo.Normal, nil)

// 转为 HEX 字符串
import (
	"fmt"

	"github.com/PaienNate/distinctigo"
)
}
```

### 色盲场景

```go
// 模拟全色弱下的颜色观感
simulated := distinctigo.Filter(color, distinctigo.Achromatomaly)

// 生成对绿色弱人群尽量可区分的颜色
colors := distinctigo.GetColors(10, nil, false, 0, distinctigo.DefaultAttempts, distinctigo.Deuteranomaly, nil)
```

支持的色盲类型：`Normal`、`Protanopia`、`Protanomaly`、`Deuteranopia`、`Deuteranomaly`、`Tritanopia`、`Tritanomaly`、`Achromatopsia`、`Achromatomaly`。

### 持续分配颜色

`Generator` 可以在已有颜色的基础上持续分配新颜色，所有状态均并发安全，并可通过 `Seed` 复现随机序列：

```go
gen := distinctigo.NewGenerator(distinctigo.GeneratorOptions{
    Existing:     existingColors, // 已有颜色，不会被再次返回
    PastelFactor: distinctigo.StandardPastelFactor,
    Attempts:     distinctigo.DefaultAttempts,
    BatchSize:    10,
    Seed:         42, // 0 表示使用随机种子
    Accept: func(c distinctigo.Color) bool {
        return true // 可选：额外校验，返回 false 会跳过该候选色并重试
    },
})

hex := gen.NextHex() // 内部有缓冲和后台预生成，适合并发调用
```

### 其他辅助函数

```go
c, err := distinctigo.HexToRGBFloat("#002132") // 支持 "#RRGGBB"、"RRGGBB"、"#RGB"、"RGB"
rgb := distinctigo.GetRGB256(c)                // [0, 33, 50]
hex := distinctigo.GetHex(c)                   // "#002132"
dist := distinctigo.ColorDistance(c1, c2)      // 视觉差异度，越大越易区分
```

## 实现说明

颜色以归一化 RGB 三元组 `[3]float64`（分量范围 `[0, 1]`）表示。候选颜色的筛选基于颜色间的视觉距离；默认会在随机采样之外优先考虑 RGB 立方体的角点、面中点和内部点，以尽量扩大颜色差异。

## 参考与致谢

本库算法来自并受以下资料启发（与 distinctipy 一致）：

- **可区分颜色的随机生成**：[Andrew Dewes on GitHub](https://gist.github.com/adewes/5884820)
- **颜色距离度量**：[Thiadmer Riemersma at CompuPhase](https://www.compuphase.com/cmetric.htm)
- **最佳文字颜色**：[Mark Ransom on Stack Overflow](https://stackoverflow.com/a/3943023)
- **色盲滤镜**：[Matthew Wickline and the Human-Computer Interaction Resource Network](http://web.archive.org/web/20090318054431/http://www.nofunc.com/Color_Blindness_Library)
