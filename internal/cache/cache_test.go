package cache

import (
	"math/rand"
	"testing"

	"github.com/sanjaybharvad007/cache-eviction-policies-lru-arc-tinylfu-s3fifo/internal/trace"
)

func hits(p Policy, t []uint64) int {
	h := 0
	for _, k := range t {
		if p.Access(k) {
			h++
		}
	}
	return h
}

// Slow, obviously correct versions of the three classical policies.
func reference(kind string, capacity int, t []uint64) int {
	type entry struct{ in, last, freq int }
	items := map[uint64]*entry{}
	h := 0
	for i, k := range t {
		if e, ok := items[k]; ok {
			h++
			e.last = i
			e.freq++
			continue
		}
		if len(items) >= capacity {
			var victim uint64
			best := [2]int{1 << 62, 1 << 62}
			for key, e := range items {
				score := [2]int{e.in, 0}
				if kind == "lru" {
					score = [2]int{e.last, 0}
				} else if kind == "lfu" {
					score = [2]int{e.freq, e.last}
				}
				if score[0] < best[0] || (score[0] == best[0] && score[1] < best[1]) {
					best, victim = score, key
				}
			}
			delete(items, victim)
		}
		items[k] = &entry{i, i, 1}
	}
	return h
}

func TestClassicalPoliciesMatchReferenceImplementations(t *testing.T) {
	for seed := int64(0); seed < 5; seed++ {
		tr := trace.Zipf(20000, 500, 0.9, seed)
		for _, capacity := range []int{1, 7, 50, 300} {
			for _, name := range []string{"fifo", "lru", "lfu"} {
				if got, want := hits(New(name, capacity), tr), reference(name, capacity, tr); got != want {
					t.Fatalf("%s capacity %d seed %d: %d hits, reference %d", name, capacity, seed, got, want)
				}
			}
		}
	}
}

func TestNoPolicyExceedsItsCapacityOrMissesAPresentKey(t *testing.T) {
	traces := map[string][]uint64{"zipf": trace.Zipf(60000, 3000, 1.0, 1), "churn": trace.Churn(60000, 3000, 1.0, 20, 2), "scan": trace.Scan(60000, 3000, 1.0, 200, 3)}
	for tn, tr := range traces {
		for _, capacity := range []int{1, 2, 3, 10, 64, 500} {
			for _, name := range Names {
				p := New(name, capacity)
				for i, k := range tr {
					hit := p.Access(k)
					if p.Len() > capacity {
						t.Fatalf("%s on %s: %d objects in a cache of %d at request %d", name, tn, p.Len(), capacity, i)
					}
					if !hit && name != "tinylfu" && !p.Access(k) { // TinyLFU may refuse admission; the rest must now hold k
						t.Fatalf("%s on %s capacity %d: key not present right after being admitted", name, tn, capacity)
					}
				}
			}
		}
	}
}

func TestNothingBeatsBelady(t *testing.T) {
	for seed := int64(0); seed < 4; seed++ {
		for _, tr := range [][]uint64{trace.Zipf(40000, 2000, 0.8, seed), trace.Churn(40000, 2000, 1.0, 10, seed), trace.Scan(40000, 2000, 1.0, 100, seed)} {
			for _, capacity := range []int{5, 50, 400} {
				best := hits(NewBelady(capacity, tr), tr)
				for _, name := range Names {
					if h := hits(New(name, capacity), tr); h > best {
						t.Fatalf("%s got %d hits, more than the optimum's %d (capacity %d)", name, h, best, capacity)
					}
				}
			}
		}
	}
}

// Belady checked against exhaustive search over every eviction choice.
func TestBeladyIsOptimalOnSmallTraces(t *testing.T) {
	rng := rand.New(rand.NewSource(5))
	var search func(tr []uint64, i int, cache []uint64, capacity int) int
	search = func(tr []uint64, i int, cache []uint64, capacity int) int {
		if i == len(tr) {
			return 0
		}
		for _, k := range cache {
			if k == tr[i] {
				return 1 + search(tr, i+1, cache, capacity)
			}
		}
		if len(cache) < capacity {
			return search(tr, i+1, append(append([]uint64{}, cache...), tr[i]), capacity)
		}
		best := search(tr, i+1, cache, capacity) // do not admit
		for j := range cache {
			next := append([]uint64{}, cache...)
			next[j] = tr[i]
			if h := search(tr, i+1, next, capacity); h > best {
				best = h
			}
		}
		return best
	}
	for trial := 0; trial < 60; trial++ {
		tr := make([]uint64, 14)
		for i := range tr {
			tr[i] = uint64(rng.Intn(5))
		}
		for _, capacity := range []int{1, 2, 3} {
			if got, want := hits(NewBelady(capacity, tr), tr), search(tr, 0, nil, capacity); got != want {
				t.Fatalf("trace %v capacity %d: Belady %d, exhaustive %d", tr, capacity, got, want)
			}
		}
	}
}

func TestScansDoNotFlushFrequencyAwarePolicies(t *testing.T) {
	tr := trace.Scan(200000, 5000, 1.0, 2000, 7)
	lru := hits(NewLRU(500), tr)
	for _, name := range []string{"arc", "tinylfu", "s3fifo"} {
		if h := hits(New(name, 500), tr); h <= lru {
			t.Errorf("%s: %d hits on a workload with scans, LRU %d", name, h, lru)
		}
	}
}

func TestSketchCountsAndAges(t *testing.T) {
	s := newSketch(1000)
	for i := 0; i < 9; i++ {
		s.add(42)
	}
	if e := s.estimate(42); e < 9 || s.estimate(7) != 0 {
		t.Fatalf("estimates: %d for a key added 9 times, %d for one never added", e, s.estimate(7))
	}
	for i := 0; i < 10000; i++ {
		s.add(uint64(1000 + i))
	}
	if e := s.estimate(42); e >= 9 {
		t.Fatalf("old count did not fade: %d", e)
	}
}

// Objects used twice go to ARC's frequent list, which a flood of one-time
// keys cannot touch. LRU loses them all.
func TestARCProtectsReusedObjectsFromAFloodOfNewOnes(t *testing.T) {
	arc, lru := NewARC(100), NewLRU(100)
	for _, c := range []Policy{arc, lru} {
		for round := 0; round < 2; round++ {
			for k := uint64(0); k < 50; k++ {
				c.Access(k)
			}
		}
		for k := uint64(1000); k < 6000; k++ {
			c.Access(k)
		}
	}
	if arc.t2.n != 50 {
		t.Fatalf("%d of 50 reused objects left in the frequent list", arc.t2.n)
	}
	kept := func(c Policy) int {
		n := 0
		for k := uint64(0); k < 50; k++ {
			if c.Access(k) {
				n++
			}
		}
		return n
	}
	if a, l := kept(arc), kept(lru); a != 50 || l != 0 {
		t.Fatalf("after the flood ARC still holds %d of 50 and LRU %d", a, l)
	}
}

func TestUnknownPolicy(t *testing.T) {
	if New("nope", 10) != nil {
		t.Fatal("unknown name should give nil")
	}
}
