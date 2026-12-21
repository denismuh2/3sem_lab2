package tasks

import (
	"errors"
	"fmt"
	"io"
	"sort"

	"dbms/structures"
)

const dpPartitionLimit int64 = 5_000_000
const meetInMiddleLimit = 42

type subsetState struct {
	sum  int64
	mask uint64
}

func partition(input io.Reader, output io.Writer) error {
	var n int
	if _, err := fmt.Fscan(input, &n); err != nil || n < 0 {
		return errors.New("ожидалось неотрицательное количество элементов")
	}

	set := structures.NewStringSet()
	for i := 0; i < n; i++ {
		var value int64
		if _, err := fmt.Fscan(input, &value); err != nil {
			return fmt.Errorf("не удалось прочитать элемент %d: %w", i+1, err)
		}
		if value <= 0 {
			return errors.New("элементы множества должны быть натуральными числами")
		}
		set.Add(fmt.Sprint(value))
	}

	values := make([]int64, 0, set.Len())
	set.ForEach(func(text string) {
		var value int64
		_, _ = fmt.Sscan(text, &value)
		values = append(values, value)
	})
	sort.Slice(values, func(i, j int) bool { return values[i] > values[j] })
	if len(values) == 0 {
		fmt.Fprintln(output, "Подмножество 1: {}")
		fmt.Fprintln(output, "Подмножество 2: {}")
		fmt.Fprintln(output, "Разница сумм: 0")
		return nil
	}

	var total int64
	for _, value := range values {
		if total > int64(^uint64(0)>>1)-value {
			return errors.New("сумма элементов слишком велика")
		}
		total += value
	}

	var selected []bool
	var err error
	if total/2 <= dpPartitionLimit {
		selected, err = partitionDP(values, total)
	} else if len(values) <= meetInMiddleLimit {
		selected, err = partitionMeetInMiddle(values, total)
	} else {
		return fmt.Errorf("для точного решения при сумме > %d поддерживается не более %d элементов", dpPartitionLimit, meetInMiddleLimit)
	}
	if err != nil {
		return err
	}

	var left, right []int64
	var sumLeft, sumRight int64
	for i, value := range values {
		if selected[i] {
			left = append(left, value)
			sumLeft += value
		} else {
			right = append(right, value)
			sumRight += value
		}
	}
	fmt.Fprintf(output, "Подмножество 1: %s (сумма %d)\n", formatSet(left), sumLeft)
	fmt.Fprintf(output, "Подмножество 2: %s (сумма %d)\n", formatSet(right), sumRight)
	difference := sumLeft - sumRight
	if difference < 0 {
		difference = -difference
	}
	fmt.Fprintf(output, "Разница сумм: %d\n", difference)
	return nil
}

func partitionDP(values []int64, total int64) ([]bool, error) {
	target := int(total / 2)
	seen := make([]bool, target+1)
	previousSum := make([]int, target+1)
	previousItem := make([]int, target+1)
	for i := range previousItem {
		previousItem[i] = -1
	}
	seen[0] = true

	for item, value64 := range values {
		value := int(value64)
		if value > target {
			continue
		}
		for sum := target; sum >= value; sum-- {
			if !seen[sum] && seen[sum-value] {
				seen[sum] = true
				previousSum[sum] = sum - value
				previousItem[sum] = item
			}
		}
	}

	best := target
	for best > 0 && !seen[best] {
		best--
	}
	selected := make([]bool, len(values))
	for sum := best; sum > 0; sum = previousSum[sum] {
		item := previousItem[sum]
		if item < 0 {
			return nil, errors.New("не удалось восстановить найденное подмножество")
		}
		selected[item] = true
	}
	return selected, nil
}

func partitionMeetInMiddle(values []int64, total int64) ([]bool, error) {
	n := len(values)
	half := n / 2
	leftValues, rightValues := values[:half], values[half:]
	leftStates := enumerateSubsets(leftValues)
	rightStates := enumerateSubsets(rightValues)
	sort.Slice(rightStates, func(i, j int) bool { return rightStates[i].sum < rightStates[j].sum })

	target := total / 2
	bestSum := int64(-1)
	var bestLeft, bestRight uint64
	for _, left := range leftStates {
		remaining := target - left.sum
		if remaining < 0 {
			continue
		}
		index := sort.Search(len(rightStates), func(i int) bool { return rightStates[i].sum > remaining }) - 1
		if index < 0 {
			continue
		}
		candidate := left.sum + rightStates[index].sum
		if candidate > bestSum {
			bestSum = candidate
			bestLeft, bestRight = left.mask, rightStates[index].mask
		}
	}
	if bestSum < 0 {
		return nil, errors.New("не удалось подобрать подмножество")
	}
	selected := make([]bool, n)
	for i := 0; i < len(leftValues); i++ {
		selected[i] = (bestLeft & (uint64(1) << i)) != 0
	}
	for i := 0; i < len(rightValues); i++ {
		selected[half+i] = (bestRight & (uint64(1) << i)) != 0
	}
	return selected, nil
}

func enumerateSubsets(values []int64) []subsetState {
	count := 1 << len(values)
	states := make([]subsetState, count)
	for mask := 1; mask < count; mask++ {
		bit := mask & -mask
		index := 0
		for (1 << index) != bit {
			index++
		}
		previous := mask ^ bit
		states[mask] = subsetState{sum: states[previous].sum + values[index], mask: uint64(mask)}
	}
	return states
}

func formatSet(values []int64) string {
	if len(values) == 0 {
		return "{}"
	}
	result := "{"
	for i, value := range values {
		if i > 0 {
			result += ", "
		}
		result += fmt.Sprint(value)
	}
	return result + "}"
}
