# distinctigo

_distinctigo_ is a lightweight Go package providing functions to generate
colours that are visually distinct from one another.

Commonly available qualitative colormaps provided by the likes of matplotlib
generally have no more than 20 colours, but for some applications it is useful
to have many more colours that are clearly different from one another.
_distinctigo_ can generate slices of colours of any length, with each new colour
added to the slice being as visually distinct from the pre-existing colours in
the slice as possible.

_distinctigo_ is a Go port of
[distinctipy](https://github.com/alan-turing-institute/distinctipy).

## Installation

_distinctigo_ is designed for Go and can be installed with `go get` by running:

```shell
go get github.com/PaienNate/distinctigo
```

Alternatively clone the repo and use it locally:

```shell
git clone https://github.com/PaienNate/distinctigo.git
cd distinctigo
go test ./...
```

### Optional Dependencies

_distinctigo_ has no third-party dependencies. Visualisation helpers such as
`distinctipy.color_swatch` and `distinctipy.get_colormap` depend on matplotlib
in the Python package and are not included in _distinctigo_; colours can be
converted to `#RRGGBB` strings with `distinctigo.GetHex` for display.

## Usage and Examples

_distinctigo_ can:

- Generate N visually distinct colours: `distinctigo.GetColors(N, nil, false, 0, distinctigo.DefaultAttempts, distinctigo.Normal, nil)`
- Generate colours that are distinct from an existing list of colours: `distinctigo.GetColors(N, existingColors, false, 0, distinctigo.DefaultAttempts, distinctigo.Normal, nil)`
- Generate pastel colours: `distinctigo.GetColors(N, nil, false, 0.7, distinctigo.DefaultAttempts, distinctigo.Normal, nil)`
- Select black or white as the best font colour for any background colour: `distinctigo.GetTextColor(backgroundColor, 0.5)`
- Invert colours: `distinctigo.InvertColors(colors)`
- Simulate how colours look for someone with colourblindness: `distinctigo.Filter(colour, distinctigo.Deuteranomaly)`
- Attempt to generate colours as distinct as possible for someone with colourblindness: `distinctigo.GetColors(N, existingColors, false, 0, distinctigo.DefaultAttempts, distinctigo.Deuteranomaly, nil)`
- Allocate colours incrementally in a concurrency-safe way: `distinctigo.NewGenerator(distinctigo.GeneratorOptions{...})`
- Convert between colours and hex strings or 8-bit RGB values: `distinctigo.GetHex(colour)`, `distinctigo.HexToRGBFloat(hex)`, `distinctigo.GetRGB256(colour)`

For example, to create N = 36 visually distinct colours:

```go
package main

import (
	"fmt"

	"github.com/PaienNate/distinctigo"
)

func main() {
	// number of colours to generate
	const N = 36

	// generate N visually distinct colours
	colors := distinctigo.GetColors(N, nil, false, 0, distinctigo.DefaultAttempts, distinctigo.Normal, nil)

	// print the colours as hex strings
	for _, c := range colors {
		fmt.Println(distinctigo.GetHex(c))
	}
}
```

More detailed usage and example output can be found in the tests in
`distinctigo_test.go` and the upstream
[examples.ipynb](https://github.com/alan-turing-institute/distinctipy/blob/main/examples.ipynb)
and [examples gallery](https://github.com/alan-turing-institute/distinctipy/tree/main/examples).

## References

_distinctigo_ was heavily influenced and inspired by several web sources and
stack overflow answers. In particular:

- **Random generation of distinct colours:** [Andrew Dewes on GitHub](https://gist.github.com/adewes/5884820)
- **Colour distance metric:** [Thiadmer Riemersma at CompuPhase](https://www.compuphase.com/cmetric.htm)
- **Best text colour for background:** [Mark Ransom on Stack Overflow](https://stackoverflow.com/a/3943023)
- **Colourblindness Filters:** [Matthew Wickline and the Human-Computer Interaction Resource Network](http://web.archive.org/web/20090318054431/http://www.nofunc.com/Color_Blindness_Library) (web archive)

## Citing distinctipy

_distinctigo_ is a Go port of distinctipy. If you would like to cite distinctipy,
please refer to the upload of the package on Zenodo: https://doi.org/10.5281/zenodo.3985191

## Licence

_distinctigo_ is released under the MIT License (see [LICENSE](LICENSE)).
It is based on distinctipy, which is licensed under the MIT License,
Copyright (c) 2019 The Alan Turing Institute
(see [LICENSE-distinctipy](LICENSE-distinctipy)).
