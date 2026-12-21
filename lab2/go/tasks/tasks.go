package tasks

import (
	"bufio"
	"errors"
	"io"
)

func Run(number string, input *bufio.Reader, output io.Writer) error {
	switch number {
	case "1":
		return arithmetic(input, output)
	case "3":
		return partition(input, output)
	case "4":
		return subarraySum(input, output)
	case "5":
		return bstBranches(input, output)
	case "6.1":
		return hashBenchmark(output)
	case "6.2":
		return hashResizeDemo(input, output)
	case "7":
		return runLRU(input, output)
	default:
		return errors.New("неизвестный номер задания: " + number)
	}
}
