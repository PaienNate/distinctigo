package distinctigo

import (
	"sync"
	"testing"
)

func TestHexRoundTrip(t *testing.T) {
	cases := map[string]string{
		"#002132": "#002132",
		"#FFFFFF": "#FFFFFF",
		"000000":  "#000000",
		"#abc":    "#AABBCC",
		"ABCDEF":  "#ABCDEF",
	}
	for in, want := range cases {
		c, err := HexToRGBFloat(in)
		if err != nil {
			t.Fatalf("HexToRGBFloat(%q): %v", in, err)
		}
		if got := GetHex(c); got != want {
			t.Fatalf("round trip %q -> %q, want %q", in, got, want)
		}
	}
	if _, err := HexToRGBFloat("#12"); err == nil {
		t.Fatal("expected error for short hex")
	}
	if _, err := HexToRGBFloat("#zzzzzz"); err == nil {
		t.Fatal("expected error for invalid hex")
	}
}

func TestDistinctColorAvoidsExcluded(t *testing.T) {
	exclude := []Color{White, Black}
	c := DistinctColor(exclude, 0, DefaultAttempts, Normal, nil)
	for _, e := range exclude {
		if colorsEqual(c, e) {
			t.Fatalf("generated color %v equals excluded color %v", c, e)
		}
	}
}

func TestDistinctColorDefaults(t *testing.T) {
	// nAttempts <= 0 and pastel != 0 must still return a non-black color
	// that differs from the excluded color.
	exclude := []Color{White}
	c := DistinctColor(exclude, 0.5, 0, Normal, nil)
	for i := 0; i < 3; i++ {
		if c[i] < 0 || c[i] > 1 {
			t.Fatalf("color out of range: %v", c)
		}
	}
	if colorsEqual(c, White) {
		t.Fatal("generated color equals excluded color")
	}
}

func TestGetColors(t *testing.T) {
	exclude := []Color{White, Black}
	colors := GetColors(10, exclude, false, 0.5, DefaultAttempts, Normal, nil)
	if len(colors) != 10 {
		t.Fatalf("expected 10 colors, got %d", len(colors))
	}
	seen := map[string]bool{}
	for _, c := range colors {
		hex := GetHex(c)
		if seen[hex] {
			t.Fatalf("duplicate color %s", hex)
		}
		seen[hex] = true
		for _, e := range exclude {
			if colorsEqual(c, e) {
				t.Fatalf("returned excluded color %v", c)
			}
		}
	}

	withExcluded := GetColors(3, exclude, true, 0.5, DefaultAttempts, Normal, nil)
	if len(withExcluded) != 5 {
		t.Fatalf("expected 5 colors, got %d", len(withExcluded))
	}
}

func TestPointsOfInterestNotAliased(t *testing.T) {
	if len(PointsOfInterest) != len(Corners)+len(MidFace)+len(Interior) {
		t.Fatalf("unexpected point count: %d", len(PointsOfInterest))
	}
	// Mutating PointsOfInterest must not change Corners.
	orig := Corners[0]
	PointsOfInterest[0] = Color{0.123, 0.456, 0.789}
	if Corners[0] != orig {
		t.Fatal("PointsOfInterest aliases Corners")
	}
	PointsOfInterest[0] = orig
}

func TestGeneratorSkipsExistingAndIsUnique(t *testing.T) {
	existing := []Color{{0.5, 0.5, 0.5}}
	g := NewGenerator(GeneratorOptions{
		Existing:     existing,
		PastelFactor: 0.5,
		Attempts:     50,
		BatchSize:    4,
		Seed:         42,
	})

	const n = 40
	seen := make(map[string]bool, n)
	for i := 0; i < n; i++ {
		hex := g.NextHex()
		if seen[hex] {
			t.Fatalf("duplicate generated color %s", hex)
		}
		seen[hex] = true
		if hex == GetHex(existing[0]) {
			t.Fatalf("returned existing color %s", hex)
		}
	}
}

func TestGeneratorConcurrentUnique(t *testing.T) {
	g := NewGenerator(GeneratorOptions{
		Existing:     []Color{{0, 0, 0}, {1, 1, 1}},
		PastelFactor: 0.5,
		Attempts:     50,
		BatchSize:    5,
		Seed:         7,
	})

	const goroutines = 16
	const perGoroutine = 10
	results := make([][]string, goroutines)
	var wg sync.WaitGroup
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = make([]string, perGoroutine)
			for j := 0; j < perGoroutine; j++ {
				results[i][j] = g.NextHex()
			}
		}(i)
	}
	wg.Wait()

	seen := make(map[string]bool)
	for _, list := range results {
		for _, hex := range list {
			if seen[hex] {
				t.Fatalf("duplicate color %s returned to concurrent callers", hex)
			}
			seen[hex] = true
		}
	}
	if len(seen) != goroutines*perGoroutine {
		t.Fatalf("expected %d unique colors, got %d", goroutines*perGoroutine, len(seen))
	}
}

func TestGeneratorDeterministicSeed(t *testing.T) {
	newGen := func() *Generator {
		return NewGenerator(GeneratorOptions{
			Existing:     []Color{White, Black},
			PastelFactor: 0.5,
			Attempts:     50,
			BatchSize:    3,
			Seed:         123,
		})
	}
	g1, g2 := newGen(), newGen()
	for i := 0; i < 10; i++ {
		h1, h2 := g1.NextHex(), g2.NextHex()
		if h1 != h2 {
			t.Fatalf("seeded generators diverged at %d: %s != %s", i, h1, h2)
		}
	}
}

func TestGeneratorAccept(t *testing.T) {
	var rejected []string
	g := NewGenerator(GeneratorOptions{
		PastelFactor: 0.5,
		Attempts:     50,
		Seed:         5,
		Accept: func(c Color) bool {
			hex := GetHex(c)
			if len(rejected) == 0 {
				rejected = append(rejected, hex)
				return false
			}
			return true
		},
	})
	hex := g.NextHex()
	if len(rejected) != 1 {
		t.Fatalf("expected Accept to reject one candidate, rejected %d", len(rejected))
	}
	if hex == rejected[0] {
		t.Fatalf("returned rejected color %s", hex)
	}
}
