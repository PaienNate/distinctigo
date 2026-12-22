# distinctigo

_distinctigo_ 是一个轻量级 Go 包，提供用于生成视觉上彼此可区分的颜色的函数。

matplotlib 等常见定性色图通常不超过 20 种颜色，但在某些应用中，需要更多彼此明显不同的颜色。_distinctigo_ 可以生成任意长度的颜色切片，并且每个新加入的颜色都会尽可能与切片中已有颜色在视觉上保持区分。

_distinctigo_ 是 [distinctipy](https://github.com/alan-turing-institute/distinctipy) 的 Go 移植版本。

## 安装

_distinctigo_ 面向 Go 语言设计，可通过 `go get` 安装：

```shell
go get github.com/PaienNate/distinctigo
```

也可以克隆仓库并在本地使用：

```shell
git clone https://github.com/PaienNate/distinctigo.git
cd distinctigo
go test ./...
```

### 可选依赖

_distinctigo_ 没有第三方依赖。在 Python 版本中依赖 matplotlib 的可视化辅助功能（如 `distinctipy.color_swatch`、`distinctipy.get_colormap`）未包含在 _distinctigo_ 中；可以通过 `distinctigo.GetHex` 将颜色转换为 `#RRGGBB` 字符串进行展示。

## 用法与示例

_distinctigo_ 可以：

- 生成 N 个视觉上可区分的颜色：`distinctigo.GetColors(N, nil, false, 0, distinctigo.DefaultAttempts, distinctigo.Normal, nil)`
- 生成与已有颜色列表区分度尽可能高的颜色：`distinctigo.GetColors(N, existingColors, false, 0, distinctigo.DefaultAttempts, distinctigo.Normal, nil)`
- 生成柔和色调颜色：`distinctigo.GetColors(N, nil, false, 0.7, distinctigo.DefaultAttempts, distinctigo.Normal, nil)`
- 为任意背景色选择黑色或白色作为最佳文字颜色：`distinctigo.GetTextColor(backgroundColor, 0.5)`
- 反转颜色：`distinctigo.InvertColors(colors)`
- 模拟色盲人群看到的颜色效果：`distinctigo.Filter(colour, distinctigo.Deuteranomaly)`
- 尝试为色盲人群生成区分度尽可能高的颜色：`distinctigo.GetColors(N, existingColors, false, 0, distinctigo.DefaultAttempts, distinctigo.Deuteranomaly, nil)`
- 以并发安全的方式增量分配颜色：`distinctigo.NewGenerator(distinctigo.GeneratorOptions{...})`
- 在颜色与十六进制字符串或 8 位 RGB 值之间转换：`distinctigo.GetHex(colour)`、`distinctigo.HexToRGBFloat(hex)`、`distinctigo.GetRGB256(colour)`

例如，生成 N = 36 个视觉上可区分的颜色：

```go
package main

import (
	"fmt"

	"github.com/PaienNate/distinctigo"
)

func main() {
	// 要生成的颜色数量
	const N = 36

	// 生成 N 个视觉上可区分的颜色
	colors := distinctigo.GetColors(N, nil, false, 0, distinctigo.DefaultAttempts, distinctigo.Normal, nil)

	// 以十六进制字符串打印颜色
	for _, c := range colors {
		fmt.Println(distinctigo.GetHex(c))
	}
}
```

更详细的用法和示例输出可查看 `distinctigo_test.go` 中的测试，以及上游的
[examples.ipynb](https://github.com/alan-turing-institute/distinctipy/blob/main/examples.ipynb)
和 [examples gallery](https://github.com/alan-turing-institute/distinctipy/tree/main/examples)。

## 参考

_distinctigo_ 的实现深受以下网络资料和 Stack Overflow 回答的启发。具体包括：

- **可区分颜色的随机生成：** [Andrew Dewes on GitHub](https://gist.github.com/adewes/5884820)
- **颜色距离度量：** [Thiadmer Riemersma at CompuPhase](https://www.compuphase.com/cmetric.htm)
- **背景色的最佳文字颜色：** [Mark Ransom on Stack Overflow](https://stackoverflow.com/a/3943023)
- **色盲滤镜：** [Matthew Wickline and the Human-Computer Interaction Resource Network](http://web.archive.org/web/20090318054431/http://www.nofunc.com/Color_Blindness_Library) (web archive)

## 引用 distinctipy

_distinctigo_ 是 distinctipy 的 Go 移植版本。如需引用 distinctipy，请参考 Zenodo 上该软件包的存档：https://doi.org/10.5281/zenodo.3985191

## 许可

_distinctigo_ 基于 MIT License 发布（见 [LICENSE](LICENSE)）。
本项目基于 distinctipy，distinctipy 采用 MIT License，
Copyright (c) 2019 The Alan Turing Institute
（见 [LICENSE-distinctipy](LICENSE-distinctipy)）。
