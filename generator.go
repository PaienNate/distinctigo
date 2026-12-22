package distinctigo

import (
	"math/rand"
	"sync"
)

// GeneratorOptions configures a Generator.
type GeneratorOptions struct {
	// Existing colors that must not be returned, e.g. colors already stored
	// in a database. They are also used as the exclusion set for generation.
	Existing []Color

	// PastelFactor in [0, 1]; 0 keeps vivid colors, larger values soften them.
	// Negative values are treated as 0.
	PastelFactor float64

	// Attempts is the number of random samples per generated color.
	// Values <= 0 default to DefaultAttempts.
	Attempts int

	// ColorBlindType is the simulated color blindness when ranking candidates.
	ColorBlindType ColorBlindType

	// BatchSize is how many colors are generated ahead of time.
	// Values <= 0 default to 10.
	BatchSize int

	// Seed seeds the internal random source. Zero uses a random seed.
	Seed int64

	// Accept, when set, is called for each generated candidate. Returning
	// false excludes that candidate and makes the generator try again.
	Accept func(Color) bool
}

// Generator allocates visually distinct colors. It is safe for concurrent use.
type Generator struct {
	cfg GeneratorOptions

	// mu guards the fields below.
	mu          sync.Mutex
	colors      []Color // existing colors followed by generated colors
	next        int     // index of the next unallocated generated color
	prefetching bool

	// computeMu serializes generation so that concurrent callers never
	// generate the same color from the same snapshot. The random source is
	// also only used while computeMu is held.
	computeMu sync.Mutex
	rng       *rand.Rand
}

// NewGenerator creates a Generator seeded with the given options.
func NewGenerator(opts GeneratorOptions) *Generator {
	if opts.Attempts <= 0 {
		opts.Attempts = DefaultAttempts
	}
	if opts.BatchSize <= 0 {
		opts.BatchSize = 10
	}
	if opts.PastelFactor < 0 {
		opts.PastelFactor = 0
	}

	seed := opts.Seed
	if seed == 0 {
		seed = newSeed()
	}
	rng := rand.New(rand.NewSource(seed))

	colors := make([]Color, len(opts.Existing))
	copy(colors, opts.Existing)

	return &Generator{
		cfg:    opts,
		colors: colors,
		next:   len(colors),
		rng:    rng,
	}
}

// Len returns the number of colors currently held (existing plus generated).
func (g *Generator) Len() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return len(g.colors)
}

// MarkUsed records a color as used so it will not be generated again.
// It is a no-op when an equivalent color is already recorded.
func (g *Generator) MarkUsed(c Color) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !containsColor(g.colors, c) {
		g.colors = append(g.colors, c)
	}
}

// Next returns the next distinct color. When the pre-generated buffer is
// exhausted, the color is generated synchronously and a single background
// prefetch is scheduled to refill it.
func (g *Generator) Next() Color {
	if c, ok := g.pop(); ok {
		return c
	}

	g.computeMu.Lock()

	// Another goroutine may have produced colors while we waited.
	g.mu.Lock()
	c, ok := g.popLocked()
	g.mu.Unlock()
	if ok {
		g.computeMu.Unlock()
		return c
	}

	nextColor, ok := g.generateLocked()
	if !ok {
		g.computeMu.Unlock()
		return g.fallback()
	}

	g.mu.Lock()
	g.colors = append(g.colors, nextColor)
	g.next = len(g.colors)
	startPrefetch := !g.prefetching
	if startPrefetch {
		g.prefetching = true
	}
	g.mu.Unlock()

	g.computeMu.Unlock()

	if startPrefetch {
		go g.prefetch()
	}
	return nextColor
}

// NextHex returns the next distinct color formatted as "#RRGGBB".
func (g *Generator) NextHex() string {
	return GetHex(g.Next())
}

// pop takes the next buffered color, scheduling a prefetch when the buffer
// runs low.
func (g *Generator) pop() (Color, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.popLocked()
}

// popLocked is pop for callers that already hold g.mu.
func (g *Generator) popLocked() (Color, bool) {
	if g.next >= len(g.colors) {
		return Color{}, false
	}
	c := g.colors[g.next]
	g.next++

	if !g.prefetching && len(g.colors)-g.next < g.cfg.BatchSize {
		g.prefetching = true
		go g.prefetch()
	}
	return c, true
}

// generateLocked generates one color using the current colors as exclusions.
// The caller must hold computeMu.
func (g *Generator) generateLocked() (Color, bool) {
	g.mu.Lock()
	snapshot := make([]Color, len(g.colors))
	copy(snapshot, g.colors)
	g.mu.Unlock()

	const maxRejectedAttempts = 32
	excluded := snapshot
	for i := 0; i < maxRejectedAttempts; i++ {
		c := DistinctColor(excluded, g.cfg.PastelFactor, g.cfg.Attempts, g.cfg.ColorBlindType, g.rng)
		if g.cfg.Accept == nil || g.cfg.Accept(c) {
			return c, true
		}
		excluded = append(excluded, c)
	}
	return Color{}, false
}

func (g *Generator) fallback() Color {
	return GetRandomColor(g.cfg.PastelFactor, g.rng)
}

// prefetch generates one batch of colors in the background.
func (g *Generator) prefetch() {
	g.computeMu.Lock()
	defer g.computeMu.Unlock()
	defer func() {
		g.mu.Lock()
		g.prefetching = false
		g.mu.Unlock()
	}()

	for i := 0; i < g.cfg.BatchSize; i++ {
		c, ok := g.generateLocked()
		if !ok {
			break
		}
		g.mu.Lock()
		g.colors = append(g.colors, c)
		g.mu.Unlock()
	}
}
