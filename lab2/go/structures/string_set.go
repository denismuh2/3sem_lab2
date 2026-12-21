package structures

import "hash/fnv"

// StringSet — АТД «множество» на хеш-таблице с методом цепочек.
type StringSet struct {
	buckets []StringList
	size    int
}

func NewStringSet() *StringSet {
	return &StringSet{buckets: make([]StringList, 8)}
}

func setHash(value string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(value))
	return h.Sum64()
}

func (s *StringSet) bucket(value string) int {
	return int(setHash(value) % uint64(len(s.buckets)))
}

func (s *StringSet) rehash() {
	old := s.buckets
	s.buckets = make([]StringList, len(old)*2)
	for i := range old {
		old[i].ForEach(func(value string) {
			s.buckets[s.bucket(value)].PushFront(value)
		})
	}
}

// Add возвращает true, если элемент действительно добавлен.
func (s *StringSet) Add(value string) bool {
	if s.Contains(value) {
		return false
	}
	if (s.size+1)*4 >= len(s.buckets)*3 {
		s.rehash()
	}
	s.buckets[s.bucket(value)].PushFront(value)
	s.size++
	return true
}

// Remove возвращает true, если элемент был в множестве.
func (s *StringSet) Remove(value string) bool {
	if s.buckets[s.bucket(value)].Remove(value) {
		s.size--
		return true
	}
	return false
}

func (s *StringSet) Contains(value string) bool {
	return s.buckets[s.bucket(value)].Contains(value)
}

func (s *StringSet) Len() int { return s.size }

func (s *StringSet) ForEach(visit func(string)) {
	for i := range s.buckets {
		s.buckets[i].ForEach(visit)
	}
}
