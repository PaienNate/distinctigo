// Package distinctigo generates visually distinct colors.
//
// It is a Go port of distinctipy (https://github.com/alan-turing-institute/distinctipy),
// which is licensed under the MIT License (see LICENSE-distinctipy). Colors are
// represented as normalized RGB triples with each component in [0, 1].
package distinctigo

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// Color is a normalized RGB color, each component in [0, 1].
type Color = [3]float64

// Predefined points of interest in the RGB cube.
var (
	White   = Color{1.0, 1.0, 1.0}
	Black   = Color{0.0, 0.0, 0.0}
	Red     = Color{1.0, 0.0, 0.0}
	Green   = Color{0.0, 1.0, 0.0}
	Blue    = Color{0.0, 0.0, 1.0}
	Cyan    = Color{0.0, 1.0, 1.0}
	Yellow  = Color{1.0, 1.0, 0.0}
	Magenta = Color{1.0, 0.0, 1.0}
)

// Deprecated aliases kept for compatibility with the original package.
var (
	WHITE   = White
	BLACK   = Black
	RED     = Red
	GREEN   = Green
	BLUE    = Blue
	CYAN    = Cyan
	YELLOW  = Yellow
	MAGENTA = Magenta
)

// Corners of the RGB cube.
var Corners = []Color{White, Black, Red, Green, Blue, Cyan, Yellow, Magenta}

// Midpoints of the RGB cube faces.
var MidFace = []Color{
	{0.0, 0.5, 0.0}, {0.0, 0.0, 0.5}, {0.0, 1.0, 0.5}, {0.0, 0.5, 1.0},
	{0.0, 0.5, 0.5}, {0.5, 0.0, 0.0}, {0.5, 0.5, 0.0}, {0.5, 1.0, 0.0},
	{0.5, 0.0, 0.5}, {0.5, 0.0, 1.0}, {0.5, 1.0, 0.5}, {0.5, 1.0, 1.0},
	{0.5, 0.5, 1.0}, {1.0, 0.5, 0.0}, {1.0, 0.0, 0.5}, {1.0, 0.5, 0.5},
	{1.0, 1.0, 0.5}, {1.0, 0.5, 1.0},
}

// Points inside the RGB cube.
var Interior = []Color{
	{0.5, 0.5, 0.5}, {0.75, 0.5, 0.5}, {0.25, 0.5, 0.5}, {0.5, 0.75, 0.5},
	{0.5, 0.25, 0.5}, {0.5, 0.5, 0.75}, {0.5, 0.5, 0.25},
}

// PointsOfInterest is the union of Corners, MidFace and Interior.
// It is built in a fresh slice so the source slices are never aliased.
var PointsOfInterest = func() []Color {
	points := make([]Color, 0, len(Corners)+len(MidFace)+len(Interior))
	points = append(points, Corners...)
	points = append(points, MidFace...)
	points = append(points, Interior...)
	return points
}()

// colorEpsilon is the tolerance used when checking whether two colors are the same.
const colorEpsilon = 1e-9

var seedCounter uint64

// newSeed returns a process-unique seed so that rand.NewSource never receives
// the same value twice, even when called within the same clock tick.
func newSeed() int64 {
	n := atomic.AddUint64(&seedCounter, 1)
	return time.Now().UnixNano() ^ int64(n*0x9e3779b97f4a7c15)
}

// ensureRNG returns rng, or a new randomly seeded generator when rng is nil.
func ensureRNG(rng *rand.Rand) *rand.Rand {
	if rng == nil {
		return rand.New(rand.NewSource(newSeed()))
	}
	return rng
}

// StandardPastelFactor is the default pastel factor used by distinctipy.
const StandardPastelFactor = 0.5

// DefaultAttempts is the default number of random colors sampled per color.
const DefaultAttempts = 300

// GetRandomColor returns a random RGB color. When pastelFactor > 0 the color
// is softened (mixed towards white). The returned components are in [0, 1].
func GetRandomColor(pastelFactor float64, rng *rand.Rand) Color {
	rng = ensureRNG(rng)
	if pastelFactor < 0 {
		pastelFactor = 0
	}
	pf := 1.0 + pastelFactor
	return Color{
		(rng.Float64() + pastelFactor) / pf,
		(rng.Float64() + pastelFactor) / pf,
		(rng.Float64() + pastelFactor) / pf,
	}
}

// ColorDistance returns a perceptual distance between two RGB colors.
// Reference: https://www.compuphase.com/cmetric.htm
func ColorDistance(c1, c2 Color) float64 {
	meanR := (c1[0] + c2[0]) / 2
	deltaR := c1[0] - c2[0]
	deltaG := c1[1] - c2[1]
	deltaB := c1[2] - c2[2]
	return (2+meanR)*deltaR*deltaR + 4*deltaG*deltaG + (3-meanR)*deltaB*deltaB
}

// Filter applies a color blindness simulation filter to rgb.
func Filter(rgb Color, cbt ColorBlindType) Color {
	if cbt == Normal {
		return rgb
	}
	filtered, ok := filterColor(rgb, cbt)
	if !ok {
		return rgb
	}
	return filtered
}

// DistinctColor generates a color that is as distinct as possible from
// excludeColors. When pastelFactor > 0, softer colors are generated (the
// predefined cube points are only used when pastelFactor == 0). nAttempts
// controls the number of random samples; values <= 0 fall back to
// DefaultAttempts.
//
// Reference: https://gist.github.com/adewes/5884820
func DistinctColor(excludeColors []Color, pastelFactor float64, nAttempts int, colorblindType ColorBlindType, rng *rand.Rand) Color {
	rng = ensureRNG(rng)
	if pastelFactor < 0 {
		pastelFactor = 0
	}
	if nAttempts <= 0 {
		nAttempts = DefaultAttempts
	}

	if len(excludeColors) == 0 {
		return GetRandomColor(pastelFactor, rng)
	}

	filteredExclude := excludeColors
	if colorblindType != Normal {
		filteredExclude = make([]Color, len(excludeColors))
		for i, c := range excludeColors {
			filteredExclude[i] = Filter(c, colorblindType)
		}
	}

	bestDistance := -1.0
	bestColor := GetRandomColor(pastelFactor, rng)

	consider := func(candidate Color) {
		compareColor := candidate
		if colorblindType != Normal {
			compareColor = Filter(candidate, colorblindType)
		}
		dist := minDistance(compareColor, filteredExclude)
		if dist > bestDistance {
			bestDistance = dist
			bestColor = candidate
		}
	}

	// Predefined points are only considered in the default (non-pastel) mode.
	if pastelFactor == 0 {
		for _, c := range PointsOfInterest {
			if !containsColor(excludeColors, c) {
				consider(c)
			}
		}
	}

	for i := 0; i < nAttempts; i++ {
		consider(GetRandomColor(pastelFactor, rng))
	}

	return bestColor
}

// GetColors generates nColors visually distinct colors, avoiding excludeColors.
// When excludeColors is nil, White and Black are excluded. If returnExcluded
// is true the result also contains excludeColors (in their original order).
func GetColors(nColors int, excludeColors []Color, returnExcluded bool,
	pastelFactor float64, nAttempts int, colorblindType ColorBlindType, rng *rand.Rand) []Color {

	rng = ensureRNG(rng)

	if excludeColors == nil {
		excludeColors = []Color{White, Black}
	}

	colors := make([]Color, len(excludeColors), len(excludeColors)+max(nColors, 0))
	copy(colors, excludeColors)

	for i := 0; i < nColors; i++ {
		colors = append(colors, DistinctColor(colors, pastelFactor, nAttempts, colorblindType, rng))
	}

	if returnExcluded {
		return colors
	}
	out := make([]Color, nColors)
	copy(out, colors[len(excludeColors):])
	return out
}

// max returns the larger of a and b.
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// GetTextColor returns black or white depending on the background brightness.
func GetTextColor(backgroundColor Color, threshold float64) Color {
	r, g, b := backgroundColor[0], backgroundColor[1], backgroundColor[2]
	if r*0.299+g*0.587+b*0.114 > threshold {
		return Black
	}
	return White
}

// InvertColors inverts each color to the opposite corner of the RGB cube.
func InvertColors(colors []Color) []Color {
	inverted := make([]Color, len(colors))
	for i, c := range colors {
		var r, g, b float64
		if c[0] <= 0.5 {
			r = 1.0
		}
		if c[1] <= 0.5 {
			g = 1.0
		}
		if c[2] <= 0.5 {
			b = 1.0
		}
		inverted[i] = Color{r, g, b}
	}
	return inverted
}

func containsColor(colors []Color, target Color) bool {
	for _, c := range colors {
		if colorsEqual(c, target) {
			return true
		}
	}
	return false
}

func colorsEqual(a, b Color) bool {
	return math.Abs(a[0]-b[0]) < colorEpsilon &&
		math.Abs(a[1]-b[1]) < colorEpsilon &&
		math.Abs(a[2]-b[2]) < colorEpsilon
}

// GetRGB256 converts a normalized color to 8-bit RGB values in [0, 255].
func GetRGB256(color Color) [3]int {
	return [3]int{
		clampByte(color[0]),
		clampByte(color[1]),
		clampByte(color[2]),
	}
}

func clampByte(v float64) int {
	if math.IsNaN(v) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 255
	}
	return int(math.Round(v * 255))
}

// GetHex converts a normalized color to an uppercase "#RRGGBB" string.
func GetHex(color Color) string {
	rgb := GetRGB256(color)
	return fmt.Sprintf("#%02X%02X%02X", rgb[0], rgb[1], rgb[2])
}

// HexToRGBFloat parses "#RRGGBB", "RRGGBB", "#RGB" or "RGB" into a
// normalized RGB color.
func HexToRGBFloat(hex string) (Color, error) {
	hex = strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(hex) != 3 && len(hex) != 6 {
		return Color{}, fmt.Errorf("invalid hex color %q: expected 3 or 6 hex digits", hex)
	}
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	var rgb Color
	for i := 0; i < 3; i++ {
		component := hex[i*2 : i*2+2]
		val, err := strconv.ParseUint(component, 16, 8)
		if err != nil {
			return Color{}, fmt.Errorf("invalid hex component %q: %w", component, err)
		}
		rgb[i] = float64(val) / 255.0
	}
	return rgb, nil
}

func minDistance(color Color, compareSet []Color) float64 {
	minDist := math.MaxFloat64
	for _, c := range compareSet {
		if dist := ColorDistance(color, c); dist < minDist {
			minDist = dist
		}
	}
	return minDist
}
