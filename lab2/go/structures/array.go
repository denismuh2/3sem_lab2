package structures

// IntArray — динамический массив целых чисел.
type IntArray struct {
	data []int64
	size int
}

func (a *IntArray) grow() {
	newCapacity := 4
	if len(a.data) > 0 {
		newCapacity = len(a.data) * 2
	}
	newData := make([]int64, newCapacity)
	copy(newData, a.data[:a.size])
	a.data = newData
}

func (a *IntArray) Append(value int64) {
	if a.size == len(a.data) {
		a.grow()
	}
	a.data[a.size] = value
	a.size++
}

func (a *IntArray) Get(index int) (int64, bool) {
	if index < 0 || index >= a.size {
		return 0, false
	}
	return a.data[index], true
}

func (a *IntArray) Len() int { return a.size }

func (a *IntArray) Values() []int64 { return append([]int64(nil), a.data[:a.size]...) }
