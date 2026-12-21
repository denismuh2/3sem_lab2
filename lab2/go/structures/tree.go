package structures

// BST — бинарное дерево поиска без балансировки.
type BST struct {
	root *bstNode
	size int
}

type bstNode struct {
	value       int64
	left, right *bstNode
}

func (t *BST) Insert(value int64) bool {
	if t.root == nil {
		t.root = &bstNode{value: value}
		t.size++
		return true
	}
	for node := t.root; ; {
		if value == node.value {
			return false
		}
		if value < node.value {
			if node.left == nil {
				node.left = &bstNode{value: value}
				t.size++
				return true
			}
			node = node.left
		} else {
			if node.right == nil {
				node.right = &bstNode{value: value}
				t.size++
				return true
			}
			node = node.right
		}
	}
}

// BranchesInOrder возвращает значения узлов с двумя детьми по возрастанию.
func (t *BST) BranchesInOrder() []int64 {
	result := make([]int64, 0)
	stack := make([]*bstNode, 0)
	current := t.root
	for current != nil || len(stack) > 0 {
		for current != nil {
			stack = append(stack, current)
			current = current.left
		}
		current = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if current.left != nil && current.right != nil {
			result = append(result, current.value)
		}
		current = current.right
	}
	return result
}
