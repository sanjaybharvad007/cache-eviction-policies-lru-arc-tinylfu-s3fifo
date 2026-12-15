package cache

// S3FIFO (Yang, Zhang, Qiu, Yue, Rashmi, 2023) uses only FIFO queues, so
// a hit changes nothing but a small counter. New objects enter a small
// queue (10% of capacity). An object evicted from the small queue moves to
// the main queue if it was used more than once while there; otherwise it
// leaves the cache and its key goes to a ghost queue. A miss on a ghost key
// goes straight to the main queue. The main queue gives used objects
// another pass, lowering their counter each time.
type S3FIFO struct {
	cap, smallCap, mainCap int
	small, main, ghost     *list
	items                  map[uint64]*node // cached and ghost entries
	cached                 int
}

const (
	inSmall int8 = iota + 1
	inMain
	inGhost
)

func NewS3FIFO(capacity int) *S3FIFO {
	s := max(1, capacity/10)
	return &S3FIFO{cap: capacity, smallCap: s, mainCap: capacity - s, small: newList(), main: newList(), ghost: newList(),
		items: make(map[uint64]*node, 2*capacity)}
}
func (c *S3FIFO) Name() string { return "S3-FIFO" }
func (c *S3FIFO) Len() int     { return c.cached }

func (c *S3FIFO) evictMain() {
	for {
		n := c.main.popBack()
		if n == nil {
			return
		}
		if n.freq > 0 {
			n.freq--
			c.main.pushFront(n)
			continue
		}
		delete(c.items, n.key)
		c.cached--
		return
	}
}

func (c *S3FIFO) evictSmall() {
	for {
		n := c.small.popBack()
		if n == nil {
			c.evictMain()
			return
		}
		if n.freq > 1 {
			n.where, n.freq = inMain, 0
			c.main.pushFront(n)
			if c.main.n > c.mainCap {
				c.evictMain()
				return
			}
			continue
		}
		n.where = inGhost
		c.ghost.pushFront(n)
		c.cached--
		if c.ghost.n > c.mainCap {
			delete(c.items, c.ghost.popBack().key)
		}
		return
	}
}

func (c *S3FIFO) Access(key uint64) bool {
	n, ok := c.items[key]
	if ok && n.where != inGhost {
		if n.freq < 3 {
			n.freq++
		}
		return true
	}
	if c.cached >= c.cap {
		if c.small.n >= c.smallCap {
			c.evictSmall()
		} else {
			c.evictMain()
		}
	}
	// Making room may have pushed this very key out of the ghost queue.
	if n, ok = c.items[key]; ok { // remembered in the ghost queue: skip the small queue
		c.ghost.remove(n)
		n.where, n.freq = inMain, 0
		c.main.pushFront(n)
	} else {
		n = &node{key: key, where: inSmall}
		c.items[key] = n
		c.small.pushFront(n)
	}
	c.cached++
	return false
}

// New returns a policy by name, or nil.
func New(name string, capacity int) Policy {
	switch name {
	case "fifo":
		return NewFIFO(capacity)
	case "lru":
		return NewLRU(capacity)
	case "lfu":
		return NewLFU(capacity)
	case "arc":
		return NewARC(capacity)
	case "tinylfu":
		return NewTinyLFU(capacity)
	case "s3fifo":
		return NewS3FIFO(capacity)
	}
	return nil
}

// Names lists the online policies in the order they are reported.
var Names = []string{"fifo", "lru", "lfu", "arc", "tinylfu", "s3fifo"}
