package structures

// Queue — очередь FIFO на односвязном списке.
type Queue struct {
	head *queueNode
	tail *queueNode
	size int
}

type queueNode struct {
	value string
	next  *queueNode
}

func (q *Queue) Push(value string) {
	node := &queueNode{value: value}
	if q.tail == nil {
		q.head = node
	} else {
		q.tail.next = node
	}
	q.tail = node
	q.size++
}

func (q *Queue) Pop() (string, bool) {
	if q.head == nil {
		return "", false
	}
	node := q.head
	q.head = node.next
	if q.head == nil {
		q.tail = nil
	}
	q.size--
	return node.value, true
}

func (q *Queue) Peek() (string, bool) {
	if q.head == nil {
		return "", false
	}
	return q.head.value, true
}

func (q *Queue) Len() int { return q.size }
