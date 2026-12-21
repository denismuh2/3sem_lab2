package structures

import "hash/fnv"

// ChainedHashTable реализует хеш-таблицу методом цепочек.
// Коллизии хранятся в односвязных цепочках узлов.
type ChainedHashTable[V any] struct {
	buckets []chainEntry[V]
	size    int
	probes  uint64
}

type chainEntry[V any] struct {
	key   string
	value V
	next  *chainEntry[V]
}

func NewChainedHashTable[V any](capacity int) *ChainedHashTable[V] {
	if capacity < 4 {
		capacity = 4
	}
	return &ChainedHashTable[V]{buckets: make([]chainEntry[V], capacity)}
}

func hash1(key string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(key))
	return h.Sum64()
}

func hash2(key string) uint64 {
	// Второй независимый seed и дополнительное перемешивание.
	const offset uint64 = 14695981039346656037 ^ 0x9e3779b97f4a7c15
	const prime uint64 = 1099511628211
	x := offset
	for i := 0; i < len(key); i++ {
		x ^= uint64(key[i])
		x *= prime
	}
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return x
}

func (t *ChainedHashTable[V]) bucket(key string) int {
	return int(hash1(key) % uint64(len(t.buckets)))
}

func (t *ChainedHashTable[V]) find(key string) (*chainEntry[V], *chainEntry[V]) {
	index := t.bucket(key)
	var prev *chainEntry[V]
	for node := t.buckets[index].next; node != nil; node = node.next {
		t.probes++
		if node.key == key {
			return node, prev
		}
		prev = node
	}
	return nil, prev
}

func (t *ChainedHashTable[V]) Get(key string) (V, bool) {
	if node, _ := t.find(key); node != nil {
		return node.value, true
	}
	var zero V
	return zero, false
}

func (t *ChainedHashTable[V]) Put(key string, value V) {
	if node, _ := t.find(key); node != nil {
		node.value = value
		return
	}
	if (t.size+1)*10 >= len(t.buckets)*9 {
		t.rehash(len(t.buckets) * 2)
	}
	index := t.bucket(key)
	head := &t.buckets[index]
	head.next = &chainEntry[V]{key: key, value: value, next: head.next}
	t.size++
}

func (t *ChainedHashTable[V]) Delete(key string) bool {
	index := t.bucket(key)
	prev := &t.buckets[index]
	for prev.next != nil {
		t.probes++
		if prev.next.key == key {
			prev.next = prev.next.next
			t.size--
			return true
		}
		prev = prev.next
	}
	return false
}

func (t *ChainedHashTable[V]) rehash(capacity int) {
	old := t.buckets
	t.buckets = make([]chainEntry[V], capacity)
	t.size = 0
	for i := range old {
		for node := old[i].next; node != nil; node = node.next {
			index := t.bucket(node.key)
			head := &t.buckets[index]
			head.next = &chainEntry[V]{key: node.key, value: node.value, next: head.next}
			t.size++
		}
	}
}

func (t *ChainedHashTable[V]) Len() int      { return t.size }
func (t *ChainedHashTable[V]) Capacity() int { return len(t.buckets) }
func (t *ChainedHashTable[V]) LoadFactor() float64 {
	return float64(t.size) / float64(len(t.buckets))
}
func (t *ChainedHashTable[V]) ProbeCount() uint64 { return t.probes }
func (t *ChainedHashTable[V]) ResetProbeCount()   { t.probes = 0 }

// CuckooHashTable реализует двухтабличное хеширование кукушкой.
// Каждый ключ имеет две возможные позиции: одну в каждой таблице.
type CuckooHashTable[V any] struct {
	first  []cuckooEntry[V]
	second []cuckooEntry[V]
	size   int
	probes uint64
	kicks  uint64
}

type cuckooEntry[V any] struct {
	key   string
	value V
	used  bool
}

func NewCuckooHashTable[V any](capacity int) *CuckooHashTable[V] {
	if capacity < 4 {
		capacity = 4
	}
	half := (capacity + 1) / 2
	return &CuckooHashTable[V]{first: make([]cuckooEntry[V], half), second: make([]cuckooEntry[V], half)}
}

func (t *CuckooHashTable[V]) Capacity() int { return len(t.first) + len(t.second) }
func (t *CuckooHashTable[V]) Len() int      { return t.size }
func (t *CuckooHashTable[V]) LoadFactor() float64 {
	return float64(t.size) / float64(t.Capacity())
}
func (t *CuckooHashTable[V]) ProbeCount() uint64 { return t.probes }
func (t *CuckooHashTable[V]) KickCount() uint64  { return t.kicks }
func (t *CuckooHashTable[V]) ResetProbeCount()   { t.probes, t.kicks = 0, 0 }

func (t *CuckooHashTable[V]) positions(key string) (int, int) {
	m := uint64(len(t.first))
	a := int(hash1(key) % m)
	b := int(hash2(key) % m)
	if a == b && len(t.second) > 1 {
		b = (b + 1) % len(t.second)
	}
	return a, b
}

func (t *CuckooHashTable[V]) find(key string) (int, int, bool) {
	a, b := t.positions(key)
	t.probes++
	if t.first[a].used && t.first[a].key == key {
		return a, -1, true
	}
	t.probes++
	if t.second[b].used && t.second[b].key == key {
		return -1, b, true
	}
	return -1, -1, false
}

func (t *CuckooHashTable[V]) Get(key string) (V, bool) {
	a, b, ok := t.find(key)
	if ok {
		if a >= 0 {
			return t.first[a].value, true
		}
		return t.second[b].value, true
	}
	var zero V
	return zero, false
}

func (t *CuckooHashTable[V]) Put(key string, value V) {
	if a, b, ok := t.find(key); ok {
		if a >= 0 {
			t.first[a].value = value
		} else {
			t.second[b].value = value
		}
		return
	}

	newEntry := cuckooEntry[V]{key: key, value: value, used: true}
	if (t.size+1)*10 >= t.Capacity()*9 {
		entries := t.entries()
		entries = append(entries, newEntry)
		t.rebuild(entries, len(t.first)*2)
		return
	}
	if ok, displaced := t.insertWithoutResize(newEntry); ok {
		t.size++
		return
	} else {
		// При неудачной серии вытеснений вся таблица, кроме последнего
		// вытесненного элемента, остаётся размещённой. Добавляем его
		// к сохранённым элементам и перестраиваем таблицу большего размера.
		entries := t.entries()
		entries = append(entries, displaced)
		t.rebuild(entries, len(t.first)*2)
	}
}

func (t *CuckooHashTable[V]) insertWithoutResize(entry cuckooEntry[V]) (bool, cuckooEntry[V]) {
	current := entry
	inFirst := true
	limit := 4 * (len(t.first) + len(t.second))
	for i := 0; i < limit; i++ {
		t.kicks++
		if inFirst {
			index, _ := t.positions(current.key)
			t.probes++
			if !t.first[index].used {
				t.first[index] = current
				return true, cuckooEntry[V]{}
			}
			t.first[index], current = current, t.first[index]
			inFirst = false
		} else {
			_, index := t.positions(current.key)
			t.probes++
			if !t.second[index].used {
				t.second[index] = current
				return true, cuckooEntry[V]{}
			}
			t.second[index], current = current, t.second[index]
			inFirst = true
		}
	}
	return false, current
}

func (t *CuckooHashTable[V]) entries() []cuckooEntry[V] {
	entries := make([]cuckooEntry[V], 0, t.size)
	for _, entry := range t.first {
		if entry.used {
			entries = append(entries, entry)
		}
	}
	for _, entry := range t.second {
		if entry.used {
			entries = append(entries, entry)
		}
	}
	return entries
}

func (t *CuckooHashTable[V]) rebuild(entries []cuckooEntry[V], newHalf int) {
	for attempts := 0; attempts < 16; attempts++ {
		t.first = make([]cuckooEntry[V], newHalf)
		t.second = make([]cuckooEntry[V], newHalf)
		t.size = 0
		allPlaced := true
		for _, entry := range entries {
			if ok, _ := t.insertWithoutResize(entry); !ok {
				allPlaced = false
				break
			}
			t.size++
		}
		if allPlaced {
			return
		}
		newHalf *= 2
	}
	panic("cuckoo hashing: не удалось перестроить таблицу")
}

func (t *CuckooHashTable[V]) Delete(key string) bool {
	a, b, ok := t.find(key)
	if !ok {
		return false
	}
	if a >= 0 {
		t.first[a] = cuckooEntry[V]{}
	} else {
		t.second[b] = cuckooEntry[V]{}
	}
	t.size--
	return true
}
