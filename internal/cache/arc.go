package cache

// ARC (Megiddo and Modha, 2003) keeps two lists of cached objects, those
// seen once recently (T1) and those seen at least twice (T2), plus two
// "ghost" lists (B1, B2) remembering keys recently evicted from each. A hit
// in a ghost list means that list was evicted from too eagerly, and moves
// the target size p of T1 accordingly. The cache thereby shifts between
// behaving like LRU and behaving like a frequency-based cache.
type ARC struct {
	cap            int
	p              int
	t1, t2, b1, b2 *list
	items          map[uint64]*node // cached and ghost entries
}

const (
	inT1 int8 = iota + 1
	inT2
	inB1
	inB2
)

func NewARC(capacity int) *ARC {
	return &ARC{cap: capacity, t1: newList(), t2: newList(), b1: newList(), b2: newList(), items: make(map[uint64]*node, 2*capacity)}
}
func (c *ARC) Name() string { return "ARC" }
func (c *ARC) Len() int     { return c.t1.n + c.t2.n }

// replace evicts one cached object to a ghost list.
func (c *ARC) replace(hitB2 bool) {
	if c.t1.n > 0 && (c.t1.n > c.p || (hitB2 && c.t1.n == c.p)) {
		n := c.t1.popBack()
		n.where = inB1
		c.b1.pushFront(n)
	} else if c.t2.n > 0 {
		n := c.t2.popBack()
		n.where = inB2
		c.b2.pushFront(n)
	} else {
		n := c.t1.popBack()
		n.where = inB1
		c.b1.pushFront(n)
	}
}

func (c *ARC) Access(key uint64) bool {
	n, ok := c.items[key]
	switch {
	case ok && (n.where == inT1 || n.where == inT2):
		if n.where == inT1 {
			c.t1.remove(n)
		} else {
			c.t2.remove(n)
		}
		n.where = inT2
		c.t2.pushFront(n)
		return true
	case ok && n.where == inB1:
		c.p = min(c.cap, c.p+max(1, c.b2.n/max(1, c.b1.n)))
		c.replace(false)
		c.b1.remove(n)
		n.where = inT2
		c.t2.pushFront(n)
		return false
	case ok && n.where == inB2:
		c.p = max(0, c.p-max(1, c.b1.n/max(1, c.b2.n)))
		c.replace(true)
		c.b2.remove(n)
		n.where = inT2
		c.t2.pushFront(n)
		return false
	}
	// A key seen for the first time in living memory.
	if c.t1.n+c.b1.n == c.cap {
		if c.t1.n < c.cap {
			delete(c.items, c.b1.popBack().key)
			c.replace(false)
		} else {
			delete(c.items, c.t1.popBack().key)
		}
	} else if total := c.t1.n + c.t2.n + c.b1.n + c.b2.n; total >= c.cap {
		if total == 2*c.cap {
			delete(c.items, c.b2.popBack().key)
		}
		c.replace(false)
	}
	n = &node{key: key, where: inT1}
	c.items[key] = n
	c.t1.pushFront(n)
	return false
}
