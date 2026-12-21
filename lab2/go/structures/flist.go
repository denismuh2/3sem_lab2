package structures

// StringList — простейший односвязный список, используемый в цепочках хеш-таблицы.
type StringList struct {
	head *stringNode
	len  int
}

type stringNode struct {
	value string
	next  *stringNode
}

func (l *StringList) PushFront(value string) {
	l.head = &stringNode{value: value, next: l.head}
	l.len++
}

func (l *StringList) Remove(value string) bool {
	if l.head == nil {
		return false
	}
	if l.head.value == value {
		l.head = l.head.next
		l.len--
		return true
	}
	for prev := l.head; prev.next != nil; prev = prev.next {
		if prev.next.value == value {
			prev.next = prev.next.next
			l.len--
			return true
		}
	}
	return false
}

func (l *StringList) Contains(value string) bool {
	for node := l.head; node != nil; node = node.next {
		if node.value == value {
			return true
		}
	}
	return false
}

func (l *StringList) ForEach(visit func(string)) {
	for node := l.head; node != nil; node = node.next {
		visit(node.value)
	}
}

func (l *StringList) Len() int { return l.len }
