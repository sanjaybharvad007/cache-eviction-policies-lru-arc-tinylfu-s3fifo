// Package cache implements cache eviction policies over unit-size objects
// identified by a 64-bit key.
package cache

// Policy is a cache of at most Capacity objects. Access looks a key up,
// admits it if absent (evicting as the policy sees fit), and reports
// whether it was already present.
type Policy interface {
	Name() string
	Access(key uint64) (hit bool)
	Len() int
}

type node struct {
	key        uint64
	prev, next *node
	freq       int
	where      int8 // which internal queue holds the node; meaning is per policy
}

// list is a doubly linked list with a sentinel; front is most recent.
type list struct {
	root node
	n    int
}

func newList() *list {
	l := &list{}
	l.root.prev, l.root.next = &l.root, &l.root
	return l
}

func (l *list) pushFront(n *node) {
	n.prev, n.next = &l.root, l.root.next
	n.prev.next, n.next.prev = n, n
	l.n++
}

func (l *list) remove(n *node) {
	n.prev.next, n.next.prev = n.next, n.prev
	n.prev, n.next = nil, nil
	l.n--
}

func (l *list) moveFront(n *node) { l.remove(n); l.pushFront(n) }

func (l *list) back() *node {
	if l.n == 0 {
		return nil
	}
	return l.root.prev
}

func (l *list) popBack() *node {
	n := l.back()
	if n != nil {
		l.remove(n)
	}
	return n
}
