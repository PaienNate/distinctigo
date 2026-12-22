// Ported from distinctipy's colorblind module, MIT License (see LICENSE-distinctipy).
package distinctigo

import "math"

type blindParams struct {
	cpu, cpv, am, ayi float64
}

var rBlind = map[string]blindParams{
	"protan": {0.735, 0.265, 1.273463, -0.073894},
	"deutan": {1.14, -0.14, 0.968437, 0.003331},
	"tritan": {0.171, -0.003, 0.062921, 0.292119},
}

// ColorBlindType selects a color blindness simulation.
type ColorBlindType int

const (
	Normal ColorBlindType = iota
	Protanopia
	Protanomaly
	Deuteranopia
	Deuteranomaly
	Tritanopia
	Tritanomaly
	Achromatopsia
	Achromatomaly
)

func filterColor(rgb Color, cbt ColorBlindType) (Color, bool) {
	switch cbt {
	case Protanopia:
		return blindMK(rgb, "protan"), true
	case Protanomaly:
		return anomylize(rgb, blindMK(rgb, "protan")), true
	case Deuteranopia:
		return blindMK(rgb, "deutan"), true
	case Deuteranomaly:
		return anomylize(rgb, blindMK(rgb, "deutan")), true
	case Tritanopia:
		return blindMK(rgb, "tritan"), true
	case Tritanomaly:
		return anomylize(rgb, blindMK(rgb, "tritan")), true
	case Achromatopsia:
		return monochrome(rgb), true
	case Achromatomaly:
		return anomylize(rgb, monochrome(rgb)), true
	default:
		return rgb, true
	}
}

func rgb2xyz(rgb Color) Color {
	r, g, b := rgb[0], rgb[1], rgb[2]
	return Color{
		0.430574*r + 0.341550*g + 0.178325*b,
		0.222015*r + 0.706655*g + 0.071330*b,
		0.020183*r + 0.129553*g + 0.939180*b,
	}
}

func xyz2rgb(xyz Color) Color {
	x, y, z := xyz[0], xyz[1], xyz[2]
	return Color{
		3.063218*x - 1.393325*y - 0.475802*z,
		-0.969243*x + 1.875966*y + 0.041555*z,
		0.067871*x - 0.228834*y + 1.069251*z,
	}
}

func anomylize(a, b Color) Color {
	const v = 1.75
	const d = v + 1
	return Color{
		(v*b[0] + a[0]) / d,
		(v*b[1] + a[1]) / d,
		(v*b[2] + a[2]) / d,
	}
}

func monochrome(rgb Color) Color {
	z := 0.299*rgb[0] + 0.587*rgb[1] + 0.114*rgb[2]
	return Color{z, z, z}
}

func blindMK(rgb Color, t string) Color {
	const gamma = 2.2
	const wx, wy, wz = 0.312713, 0.329016, 0.358271

	cRGB := Color{
		math.Pow(rgb[0], gamma),
		math.Pow(rgb[1], gamma),
		math.Pow(rgb[2], gamma),
	}

	cXYZ := rgb2xyz(cRGB)
	sumXYZ := cXYZ[0] + cXYZ[1] + cXYZ[2]

	cU, cV := 0.0, 0.0
	if sumXYZ != 0 {
		cU = cXYZ[0] / sumXYZ
		cV = cXYZ[1] / sumXYZ
	}

	nx := wx * cXYZ[1] / wy
	nz := wz * cXYZ[1] / wy
	const dY = 0.0

	p := rBlind[t]
	var clm float64
	if cU < p.cpu {
		clm = (p.cpv - cV) / (p.cpu - cU)
	} else {
		clm = (cV - p.cpv) / (cU - p.cpu)
	}

	clyi := cV - cU*clm
	dU := (p.ayi - clyi) / (clm - p.am)
	dV := clm*dU + clyi

	sX := dU * cXYZ[1] / dV
	sY := cXYZ[1]
	sZ := (1 - (dU + dV)) * cXYZ[1] / dV
	sRGB := xyz2rgb(Color{sX, sY, sZ})

	dX := nx - sX
	dZ := nz - sZ
	dRGB := xyz2rgb(Color{dX, dY, dZ})

	adjust := 0.0
	for i := 0; i < 3; i++ {
		if dRGB[i] == 0 {
			continue
		}
		constVal := 0.0
		if sRGB[i] >= 0 {
			constVal = 1.0
		}
		if adjVal := (constVal - sRGB[i]) / dRGB[i]; adjVal >= 0 && adjVal <= 1 && adjVal > adjust {
			adjust = adjVal
		}
	}

	sR := sRGB[0] + adjust*dRGB[0]
	sG := sRGB[1] + adjust*dRGB[1]
	sB := sRGB[2] + adjust*dRGB[2]

	clamp := func(v float64) float64 {
		switch {
		case v <= 0:
			return 0.0
		case v >= 1:
			return 1.0
		default:
			return math.Pow(v, 1/gamma)
		}
	}
	return Color{clamp(sR), clamp(sG), clamp(sB)}
}
