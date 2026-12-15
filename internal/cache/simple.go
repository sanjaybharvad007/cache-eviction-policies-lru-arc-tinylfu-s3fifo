package cache

import "container/heap"

// FIFO evicts the object that entered first, regardless of use.
type FIFO struct {
	cap   int
	items map[uint64]*node
	q     *list
}

func NewFIFO(capacity int) *FIFO {
	return &FIFO{capacity, make(map[uint64]*node, capacity), newList()}
}
func (c *FIFO) Name() string { return "FIFO" }
func (c *FIFO) Len() int     { return len(c.items) }
func (c *FIFO) Access(key uint64) bool {
	if _, ok := c.items[key]; ok {
		return true
	}
	if len(c.items) >= c.cap {
		delete(c.items, c.q.popBack().key)
	}
	n := &node{key: key}
	c.items[key] = n
	c.q.pushFront(n)
	return false
}

// LRU evicts the object unused for the longest time.
type LRU struct {
	cap   int
	items map[uint64]*node
	q     *list
}

func NewLRU(capacity int) *LRU {
	return &LRU{capacity, make(map[uint64]*node, capacity), newList()}
}
func (c *LRU) Name() string { return "LRU" }
func (c *LRU) Len() int     { return len(c.items) }
func (c *LRU) Access(key uint64) bool {
	if n, ok := c.items[key]; ok {
		c.q.moveFront(n)
		return true
	}
	if len(c.items) >= c.cap {
		delete(c.items, c.q.popBack().key)
	}
	n := &node{key: key}
	c.items[key] = n
	c.q.pushFront(n)
	return false
}

// LFU evicts the object with the fewest uses, breaking ties by least
// recent use. Counts last for as long as the object stays cached.
type LFU struct {
	cap   int
	items map[uint64]*lfuItem
	h     lfuHeap
	clock uint64
}

type lfuItem struct {
	key        uint64
	freq, last uint64
	index      int
}

type lfuHeap []*lfuItem

func (h lfuHeap) Len() int { return len(h) }
func (h lfuHeap) Less(i, j int) bool {
	return h[i].freq < h[j].freq || (h[i].freq == h[j].freq && h[i].last < h[j].last)
}
func (h lfuHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i]; h[i].index, h[j].index = i, j }
func (h *lfuHeap) Push(x any)   { it := x.(*lfuItem); it.index = len(*h); *h = append(*h, it) }
func (h *lfuHeap) Pop() any     { old := *h; it := old[len(old)-1]; *h = old[:len(old)-1]; return it }

func NewLFU(capacity int) *LFU {
	return &LFU{cap: capacity, items: make(map[uint64]*lfuItem, capacity)}
}
func (c *LFU) Name() string { return "LFU" }
func (c *LFU) Len() int     { return len(c.items) }
func (c *LFU) Access(key uint64) bool {
	c.clock++
	if it, ok := c.items[key]; ok {
		it.freq++
		it.last = c.clock
		heap.Fix(&c.h, it.index)
		return true
	}
	if len(c.items) >= c.cap {
		delete(c.items, heap.Pop(&c.h).(*lfuItem).key)
	}
	it := &lfuItem{key: key, freq: 1, last: c.clock}
	c.items[key] = it
	heap.Push(&c.h, it)
	return false
}

// Belady is the offline optimum for unit-size objects: knowing the whole
// trace, evict the object whose next use is farthest away. No real cache
// can do this; it is the ceiling the others are measured against.
type Belady struct {
	cap   int
	next  []int // next[i]: position of the next access to trace[i]'s key
	pos   int
	items map[uint64]*belItem
	h     belHeap
}

type belItem struct {
	key   uint64
	next  int
	index int
}

type belHeap []*belItem

func (h belHeap) Len() int           { return len(h) }
func (h belHeap) Less(i, j int) bool { return h[i].next > h[j].next }
func (h belHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i]; h[i].index, h[j].index = i, j }
func (h *belHeap) Push(x any)        { it := x.(*belItem); it.index = len(*h); *h = append(*h, it) }
func (h *belHeap) Pop() any          { old := *h; it := old[len(old)-1]; *h = old[:len(old)-1]; return it }

// NewBelady prepares the optimum for one specific trace. Access must then
// be called with exactly that trace, in order.
func NewBelady(capacity int, trace []uint64) *Belady {
	next := make([]int, len(trace))
	last := map[uint64]int{}
	for i := len(trace) - 1; i >= 0; i-- {
		if j, ok := last[trace[i]]; ok {
			next[i] = j
		} else {
			next[i] = len(trace) + i // never used again; later positions first among those
		}
		last[trace[i]] = i
	}
	return &Belady{cap: capacity, next: next, items: make(map[uint64]*belItem, capacity)}
}
func (c *Belady) Name() string { return "Belady (optimal)" }
func (c *Belady) Len() int     { return len(c.items) }
func (c *Belady) Access(key uint64) bool {
	nx := c.next[c.pos]
	c.pos++
	if it, ok := c.items[key]; ok {
		it.next = nx
		heap.Fix(&c.h, it.index)
		return true
	}
	if len(c.items) >= c.cap {
		// An object never used again is not worth a slot if the newcomer is.
		if top := c.h[0]; top.next < nx {
			return false
		}
		delete(c.items, heap.Pop(&c.h).(*belItem).key)
	}
	it := &belItem{key: key, next: nx}
	c.items[key] = it
	heap.Push(&c.h, it)
	return false
}
