package tasks

import (
	"bufio"
	"bytes"
	"strings"
	"testing"
)

func runTask(t *testing.T, task, input string) string {
	t.Helper()
	var output bytes.Buffer
	if err := Run(task, bufio.NewReader(strings.NewReader(input)), &output); err != nil {
		t.Fatalf("task %s: %v", task, err)
	}
	return output.String()
}

func TestTask1Arithmetic(t *testing.T) {
	got := runTask(t, "1", "(2 + 3) * (4 - 1)\n")
	if strings.TrimSpace(got) != "15" {
		t.Fatalf("got %q, want 15", got)
	}
	got = runTask(t, "1", "-(2+3)*4+20")
	if strings.TrimSpace(got) != "0" {
		t.Fatalf("got %q, want 0", got)
	}
}

func TestTask3Partition(t *testing.T) {
	got := runTask(t, "3", "5\n5 8 1 14 7\n")
	if !strings.Contains(got, "Разница сумм: 3") {
		t.Fatalf("unexpected result: %s", got)
	}
}

func TestTask4SubarraySum(t *testing.T) {
	got := runTask(t, "4", "10\n4 -7 1 5 -4 0 -3 2 4 1\n5\n")
	if !strings.Contains(got, "Количество подмассивов: 4") {
		t.Fatalf("unexpected result: %s", got)
	}
}

func TestTask5Branches(t *testing.T) {
	got := runTask(t, "5", "7 3 2 1 9 5 4 6 8 0\n")
	if strings.TrimSpace(got) != "3 5 7" {
		t.Fatalf("got %q, want 3 5 7", got)
	}
}

func TestTask7LRU(t *testing.T) {
	input := "2 8\nSET 1 2\nSET 2 3\nSET 1 5\nSET 4 5\nSET 6 7\nGET 4\nSET 1 2\nGET 3\n"
	got := runTask(t, "7", input)
	if strings.TrimSpace(got) != "5 -1" {
		t.Fatalf("got %q, want 5 -1", got)
	}
}
