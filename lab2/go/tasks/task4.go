package tasks

import (
	"errors"
	"fmt"
	"io"

	"dbms/structures"
)

// subarraySum находит все непрерывные подмассивы с заданной суммой.
func subarraySum(input io.Reader, output io.Writer) error {
	var n int
	if _, err := fmt.Fscan(input, &n); err != nil || n < 0 {
		return errors.New("ожидалось неотрицательное количество элементов массива")
	}
	var array structures.IntArray
	for i := 0; i < n; i++ {
		var value int64
		if _, err := fmt.Fscan(input, &value); err != nil {
			return fmt.Errorf("не удалось прочитать элемент массива %d: %w", i+1, err)
		}
		array.Append(value)
	}
	var target int64
	if _, err := fmt.Fscan(input, &target); err != nil {
		return errors.New("после массива необходимо указать целевую сумму")
	}

	// Для каждой префиксной суммы храним все индексы, где она встречалась.
	prefixIndices := make(map[int64][]int, n+1)
	prefixIndices[0] = []int{-1}
	var prefix int64
	matches := 0
	for end := 0; end < array.Len(); end++ {
		value, _ := array.Get(end)
		prefix += value
		for _, previous := range prefixIndices[prefix-target] {
			start := previous + 1
			if matches > 0 {
				fmt.Fprint(output, "; ")
			}
			fmt.Fprint(output, "[")
			for i := start; i <= end; i++ {
				if i > start {
					fmt.Fprint(output, ", ")
				}
				item, _ := array.Get(i)
				fmt.Fprint(output, item)
			}
			fmt.Fprint(output, "]")
			matches++
		}
		prefixIndices[prefix] = append(prefixIndices[prefix], end)
	}
	if matches == 0 {
		fmt.Fprintln(output, "Подмассивы не найдены")
	} else {
		fmt.Fprintf(output, "\nКоличество подмассивов: %d\n", matches)
	}
	return nil
}
