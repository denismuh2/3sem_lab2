package commands

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"dbms/structures"
)

// ExecuteQuery реализует файловый интерфейс задания 2: SETADD, SETDEL и SET_AT.
func ExecuteQuery(fileName, query string) (string, error) {
	fields := strings.Fields(query)
	if len(fields) != 2 {
		return "", errors.New("ожидается команда и один элемент")
	}
	set := structures.NewStringSet()
	content, err := os.ReadFile(fileName)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	for _, value := range strings.Fields(string(content)) {
		set.Add(value)
	}
	command, value := fields[0], fields[1]
	switch command {
	case "SET_AT":
		return fmt.Sprint(set.Contains(value)), nil
	case "SETADD":
		if !set.Add(value) {
			return "false", nil
		}
	case "SETDEL":
		if !set.Remove(value) {
			return "false", nil
		}
	default:
		return "", fmt.Errorf("неизвестная команда %q", command)
	}
	if err := saveSet(fileName, set); err != nil {
		return "", err
	}
	return "true", nil
}

func saveSet(fileName string, set *structures.StringSet) error {
	if dir := filepath.Dir(fileName); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	var builder strings.Builder
	set.ForEach(func(value string) { builder.WriteString(value); builder.WriteByte('\n') })
	return os.WriteFile(fileName, []byte(builder.String()), 0o644)
}
