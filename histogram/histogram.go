package histogram

type Histogram struct {
	Bounds []float64
	Counts []int
}

func New(b []float64) *Histogram { return &Histogram{Bounds: b, Counts: make([]int, len(b)+1)} }
func (h *Histogram) Observe(v float64) {
	i := 0
	for i < len(h.Bounds) && v > h.Bounds[i] {
		i++
	}
	h.Counts[i]++
}
