package cache

// sketch is a count-min sketch of 4-bit counters: an approximate count of
// how often each key has been seen, in far less memory than exact counts.
// When the total reaches a limit every counter is halved, so old popularity
// fades.
type sketch struct {
	rows       [4][]uint8
	mask       uint64
	adds, size int
}

func newSketch(capacity int) *sketch {
	n := 1
	for n < 2*capacity {
		n <<= 1
	}
	s := &sketch{mask: uint64(n - 1), size: 10 * capacity}
	for i := range s.rows {
		s.rows[i] = make([]uint8, n)
	}
	return s
}

func mix(key, seed uint64) uint64 {
	x := key + seed*0x9e3779b97f4a7c15
	x ^= x >> 33
	x *= 0xff51afd7ed558ccd
	x ^= x >> 33
	x *= 0xc4ceb9fe1a85ec53
	return x ^ x>>33
}

func (s *sketch) add(key uint64) {
	for i := range s.rows {
		if c := &s.rows[i][mix(key, uint64(i+1))&s.mask]; *c < 15 {
			*c++
		}
	}
	if s.adds++; s.adds >= s.size {
		for i := range s.rows {
			for j := range s.rows[i] {
				s.rows[i][j] >>= 1
			}
		}
		s.adds /= 2
	}
}

func (s *sketch) estimate(key uint64) uint8 {
	m := uint8(15)
	for i := range s.rows {
		if c := s.rows[i][mix(key, uint64(i+1))&s.mask]; c < m {
			m = c
		}
	}
	return m
}

// TinyLFU is W-TinyLFU (Einziger, Friedman, Manes, 2017), the design of the
// Caffeine cache. New objects enter a small LRU window (1% of capacity).
// An object leaving the window is admitted to the main cache only if the
// sketch says it has been seen more often than the object the main cache
// would evict to make room. The main cache is a segmented LRU: a probation
// segment for objects hit once since admission and a protected segment
// (80%) for the rest.
type TinyLFU struct {
	cap, windowCap, protectedCap int
	window, probation, protected *list
	items                        map[uint64]*node
	sk                           *sketch
}

const (
	inWindow int8 = iota + 1
	inProbation
	inProtected
)

func NewTinyLFU(capacity int) *TinyLFU {
	w := max(1, capacity/100)
	main := capacity - w
	return &TinyLFU{cap: capacity, windowCap: w, protectedCap: main * 8 / 10, window: newList(), probation: newList(),
		protected: newList(), items: make(map[uint64]*node, capacity), sk: newSketch(capacity)}
}
func (c *TinyLFU) Name() string { return "W-TinyLFU" }
func (c *TinyLFU) Len() int     { return len(c.items) }

func (c *TinyLFU) Access(key uint64) bool {
	c.sk.add(key)
	if n, ok := c.items[key]; ok {
		switch n.where {
		case inWindow:
			c.window.moveFront(n)
		case inProbation:
			c.probation.remove(n)
			n.where = inProtected
			c.protected.pushFront(n)
			if c.protected.n > c.protectedCap {
				d := c.protected.popBack()
				d.where = inProbation
				c.probation.pushFront(d)
			}
		case inProtected:
			c.protected.moveFront(n)
		}
		return true
	}
	n := &node{key: key, where: inWindow}
	c.items[key] = n
	c.window.pushFront(n)
	if c.window.n <= c.windowCap {
		return false
	}
	cand := c.window.popBack()
	if c.probation.n+c.protected.n < c.cap-c.windowCap {
		cand.where = inProbation
		c.probation.pushFront(cand)
		return false
	}
	victim := c.probation.back()
	if victim == nil {
		victim = c.protected.back()
	}
	if victim != nil && c.sk.estimate(cand.key) > c.sk.estimate(victim.key) {
		if victim.where == inProbation {
			c.probation.remove(victim)
		} else {
			c.protected.remove(victim)
		}
		delete(c.items, victim.key)
		cand.where = inProbation
		c.probation.pushFront(cand)
	} else {
		delete(c.items, cand.key)
	}
	return false
}
