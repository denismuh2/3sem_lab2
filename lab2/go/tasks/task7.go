package tasks

import (
	"errors"
	"fmt"
	"io"

	"dbms/structures"
)

type cacheEntry struct {
	value string
	node  *structures.DNode
}

type lruCache struct {
	capacity int
	order    structures.DList
	index    *structures.ChainedHashTable[*cacheEntry]
}

func newLRUCache(capacity int) *lruCache {
	if capacity < 0 {
		capacity = 0
	}
	return &lruCache{
		capacity: capacity,
		index:    structures.NewChainedHashTable[*cacheEntry](8),
	}
}

func (c *lruCache) Set(key, value string) {
	if c.capacity == 0 {
		return
	}
	if entry, ok := c.index.Get(key); ok {
		entry.value = value
		c.order.MoveToBack(entry.node)
		return
	}
	if c.order.Len() >= c.capacity {
		oldest, ok := c.order.RemoveFront()
		if ok {
			c.index.Delete(oldest)
		}
	}
	node := c.order.PushBack(key)
	c.index.Put(key, &cacheEntry{value: value, node: node})
}

func (c *lruCache) Get(key string) string {
	entry, ok := c.index.Get(key)
	if !ok {
		return "-1"
	}
	c.order.MoveToBack(entry.node)
	return entry.value
}

func runLRU(input io.Reader, output io.Writer) error {
	var capacity, queries int
	if _, err := fmt.Fscan(input, &capacity, &queries); err != nil || capacity < 0 || queries < 0 {
		return errors.New("формат: ёмкость_кэша количество_запросов")
	}
	cache := newLRUCache(capacity)
	printed := false
	for i := 0; i < queries; i++ {
		var command, key string
		if _, err := fmt.Fscan(input, &command, &key); err != nil {
			return fmt.Errorf("не удалось прочитать запрос %d: %w", i+1, err)
		}
		switch command {
		case "SET":
			var value string
			if _, err := fmt.Fscan(input, &value); err != nil {
				return fmt.Errorf("для SET требуется значение: %w", err)
			}
			cache.Set(key, value)
		case "GET":
			if printed {
				fmt.Fprint(output, " ")
			}
			fmt.Fprint(output, cache.Get(key))
			printed = true
		default:
			return fmt.Errorf("неизвестная операция кэша %q", command)
		}
	}
	fmt.Fprintln(output)
	return nil
}
