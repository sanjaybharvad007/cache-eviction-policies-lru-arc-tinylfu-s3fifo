// Package trace generates synthetic request streams.
package trace

import (
	"math"
	"math/rand"
)

// zipf draws ranks 0..n-1 with probability proportional to 1/(rank+1)^alpha,
// for any alpha > 0, by inverting a precomputed cumulative distribution.
type zipf struct {
	cdf []float64
	rng *rand.Rand
}

func newZipf(rng *rand.Rand, n int, alpha float64) *zipf {
	cdf := make([]float64, n)
	sum := 0.0
	for i := range cdf {
		sum += math.Pow(float64(i+1), -alpha)
		cdf[i] = sum
	}
	for i := range cdf {
		cdf[i] /= sum
	}
	return &zipf{cdf, rng}
}

func (z *zipf) next() int {
	u := z.rng.Float64()
	lo, hi := 0, len(z.cdf)-1
	for lo < hi {
		mid := (lo + hi) / 2
		if z.cdf[mid] < u {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// Zipf is a stationary workload: object popularity never changes.
func Zipf(n, objects int, alpha float64, seed int64) []uint64 {
	rng := rand.New(rand.NewSource(seed))
	z := newZipf(rng, objects, alpha)
	perm := rng.Perm(objects) // so that popular keys are not the small numbers
	out := make([]uint64, n)
	for i := range out {
		out[i] = uint64(perm[z.next()])
	}
	return out
}

// Churn models a catalogue with releases: popularity follows a Zipf law
// over ranks, but which object holds each rank keeps changing. Every
// `every` requests a brand-new object enters at a random high rank and
// everything below it slides down one place.
func Churn(n, objects int, alpha float64, every int, seed int64) []uint64 {
	rng := rand.New(rand.NewSource(seed))
	z := newZipf(rng, objects, alpha)
	rank := make([]uint64, objects)
	for i := range rank {
		rank[i] = uint64(i)
	}
	next := uint64(objects)
	out := make([]uint64, n)
	for i := range out {
		if i > 0 && i%every == 0 {
			at := rng.Intn(max(1, objects/100)) // a new release lands in the top 1%
			copy(rank[at+1:], rank[at:objects-1])
			rank[at] = next
			next++
		}
		out[i] = rank[z.next()]
	}
	return out
}

// Scan mixes a Zipf workload with occasional sequential sweeps over cold
// objects that are each requested once: a crawler, a backup, a batch job.
// Sweeps make up about a fifth of all requests.
func Scan(n, objects int, alpha float64, scanLen int, seed int64) []uint64 {
	rng := rand.New(rand.NewSource(seed))
	z := newZipf(rng, objects, alpha)
	perm := rng.Perm(objects)
	cold := uint64(objects)
	out := make([]uint64, 0, n)
	for len(out) < n {
		for i := 0; i < 4*scanLen && len(out) < n; i++ {
			out = append(out, uint64(perm[z.next()]))
		}
		for i := 0; i < scanLen && len(out) < n; i++ {
			out = append(out, cold)
			cold++
		}
	}
	return out
}

// Distinct counts the different keys in a trace.
func Distinct(t []uint64) int {
	seen := make(map[uint64]struct{}, len(t)/4)
	for _, k := range t {
		seen[k] = struct{}{}
	}
	return len(seen)
}
