package tasks

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"dbms/structures"
)

func bstBranches(input io.Reader, output io.Writer) error {
	var tree structures.BST
	for {
		var value int64
		if _, err := fmt.Fscan(input, &value); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return err
		}
		if value == 0 {
			break
		}
		tree.Insert(value)
	}
	branches := tree.BranchesInOrder()
	if len(branches) == 0 {
		fmt.Fprintln(output, "Вершин с двумя детьми нет")
		return nil
	}
	parts := make([]string, len(branches))
	for i, value := range branches {
		parts[i] = fmt.Sprint(value)
	}
	fmt.Fprintln(output, strings.Join(parts, " "))
	return nil
}
