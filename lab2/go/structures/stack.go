package structures

// Stack — стек LIFO на односвязном списке.
type Stack struct {
	top  *stackNode
	size int
}

type stackNode struct {
	value string
	next  *stackNode
}

func (s *Stack) Push(value string) {
	s.top = &stackNode{value: value, next: s.top}
	s.size++
}

func (s *Stack) Pop() (string, bool) {
	if s.top == nil {
		return "", false
	}
	value := s.top.value
	s.top = s.top.next
	s.size--
	return value, true
}

func (s *Stack) Peek() (string, bool) {
	if s.top == nil {
		return "", false
	}
	return s.top.value, true
}

func (s *Stack) Len() int { return s.size }
