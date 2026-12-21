package structures

// DList — двусвязный список для порядка использования LRU-кэша.
type DList struct {
	head *DNode
	tail *DNode
	len  int
}

type DNode struct {
	Value string
	prev  *DNode
	next  *DNode
}

func (l *DList) PushBack(value string) *DNode {
	node := &DNode{Value: value, prev: l.tail}
	if l.tail == nil {
		l.head = node
	} else {
		l.tail.next = node
	}
	l.tail = node
	l.len++
	return node
}

func (l *DList) RemoveFront() (string, bool) {
	if l.head == nil {
		return "", false
	}
	node := l.head
	l.head = node.next
	if l.head == nil {
		l.tail = nil
	} else {
		l.head.prev = nil
	}
	node.prev, node.next = nil, nil
	l.len--
	return node.Value, true
}

func (l *DList) MoveToBack(node *DNode) {
	if node == nil || node == l.tail {
		return
	}
	if node.prev != nil {
		node.prev.next = node.next
	} else {
		l.head = node.next
	}
	if node.next != nil {
		node.next.prev = node.prev
	}
	node.prev, node.next = l.tail, nil
	if l.tail != nil {
		l.tail.next = node
	}
	l.tail = node
	if l.head == nil {
		l.head = node
	}
}

func (l *DList) Len() int { return l.len }
