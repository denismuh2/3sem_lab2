package tasks

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"

	"dbms/structures"
)

func hashBenchmark(output io.Writer) error {
	sizes := []int{1000, 5000, 10000}
	fmt.Fprintln(output, "n,method,insert_us,hit_avg_probes,miss_avg_probes,capacity")
	for _, n := range sizes {
		chain := structures.NewChainedHashTable[int](n)
		start := time.Now()
		for i := 0; i < n; i++ {
			chain.Put("person_"+strconv.Itoa(i), i)
		}
		chainInsert := time.Since(start).Microseconds()
		chain.ResetProbeCount()
		for i := 0; i < n; i++ {
			if _, ok := chain.Get("person_" + strconv.Itoa(i)); !ok {
				return errors.New("ошибка проверки хеш-таблицы с цепочками")
			}
		}
		chainHits := float64(chain.ProbeCount()) / float64(n)
		chain.ResetProbeCount()
		for i := 0; i < n; i++ {
			_, _ = chain.Get("missing_" + strconv.Itoa(i))
		}
		chainMisses := float64(chain.ProbeCount()) / float64(n)
		fmt.Fprintf(output, "%d,chaining,%d,%.3f,%.3f,%d\n", n, chainInsert, chainHits, chainMisses, chain.Capacity())

		cuckoo := structures.NewCuckooHashTable[int](n)
		start = time.Now()
		for i := 0; i < n; i++ {
			cuckoo.Put("person_"+strconv.Itoa(i), i)
		}
		cuckooInsert := time.Since(start).Microseconds()
		cuckoo.ResetProbeCount()
		for i := 0; i < n; i++ {
			if _, ok := cuckoo.Get("person_" + strconv.Itoa(i)); !ok {
				return errors.New("ошибка проверки хеш-таблицы кукушкой")
			}
		}
		cuckooHits := float64(cuckoo.ProbeCount()) / float64(n)
		cuckoo.ResetProbeCount()
		for i := 0; i < n; i++ {
			_, _ = cuckoo.Get("missing_" + strconv.Itoa(i))
		}
		cuckooMisses := float64(cuckoo.ProbeCount()) / float64(n)
		fmt.Fprintf(output, "%d,cuckoo,%d,%.3f,%.3f,%d\n", n, cuckooInsert, cuckooHits, cuckooMisses, cuckoo.Capacity())
	}
	return nil
}

func hashResizeDemo(input io.Reader, output io.Writer) error {
	var initialCapacity, n int
	if _, err := fmt.Fscan(input, &initialCapacity, &n); err != nil || initialCapacity < 4 || n < 0 {
		return errors.New("формат: начальная_ёмкость количество_пар, затем пары ключ значение")
	}
	chain := structures.NewChainedHashTable[string](initialCapacity)
	cuckoo := structures.NewCuckooHashTable[string](initialCapacity)
	keys := make([]string, 0, n)
	for i := 0; i < n; i++ {
		var key, value string
		if _, err := fmt.Fscan(input, &key, &value); err != nil {
			return fmt.Errorf("не удалось прочитать пару %d: %w", i+1, err)
		}
		chain.Put(key, value)
		cuckoo.Put(key, value)
		keys = append(keys, key)
	}

	chainOK, cuckooOK := true, true
	for _, key := range keys {
		_, foundChain := chain.Get(key)
		_, foundCuckoo := cuckoo.Get(key)
		chainOK = chainOK && foundChain
		cuckooOK = cuckooOK && foundCuckoo
	}
	fmt.Fprintf(output, "Метод цепочек: элементов=%d, ёмкость после перестроения=%d, данные сохранены=%t\n", chain.Len(), chain.Capacity(), chainOK)
	fmt.Fprintf(output, "Хеширование кукушкой: элементов=%d, ёмкость после перестроения=%d, данные сохранены=%t\n", cuckoo.Len(), cuckoo.Capacity(), cuckooOK)
	return nil
}
