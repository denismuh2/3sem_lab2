package tasks

import (
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"dbms/structures"
)

func arithmetic(input io.Reader, output io.Writer) error {
	data, err := io.ReadAll(input)
	if err != nil {
		return err
	}
	expression := strings.TrimSpace(string(data))
	if expression == "" {
		return errors.New("пустое выражение")
	}

	var operators, values structures.Stack
	expectOperand := true
	tokens := 0

	applyTop := func() error {
		op, ok := operators.Pop()
		if !ok || op == "(" {
			return errors.New("неверное выражение")
		}
		if op == "u+" || op == "u-" {
			token, ok := values.Pop()
			if !ok {
				return errors.New("не хватает операнда")
			}
			value, parseErr := strconv.ParseInt(token, 10, 64)
			if parseErr != nil {
				return parseErr
			}
			if op == "u-" {
				if value == math.MinInt64 {
					return errors.New("переполнение целого числа")
				}
				value = -value
			}
			values.Push(strconv.FormatInt(value, 10))
			return nil
		}

		rightToken, okRight := values.Pop()
		leftToken, okLeft := values.Pop()
		if !okLeft || !okRight {
			return errors.New("для бинарной операции нужны два операнда")
		}
		left, parseErr := strconv.ParseInt(leftToken, 10, 64)
		if parseErr != nil {
			return parseErr
		}
		right, parseErr := strconv.ParseInt(rightToken, 10, 64)
		if parseErr != nil {
			return parseErr
		}
		var result int64
		switch op {
		case "+":
			result = left + right
		case "-":
			result = left - right
		case "*":
			result = left * right
		default:
			return fmt.Errorf("неизвестная операция %q", op)
		}
		values.Push(strconv.FormatInt(result, 10))
		return nil
	}

	precedence := func(op string) int {
		switch op {
		case "u+", "u-":
			return 3
		case "*":
			return 2
		case "+", "-":
			return 1
		default:
			return 0
		}
	}

	for i := 0; i < len(expression); {
		c := expression[i]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			i++
			continue
		}

		if c >= '0' && c <= '9' {
			if !expectOperand {
				return errors.New("между числами отсутствует операция")
			}
			start := i
			for i < len(expression) && expression[i] >= '0' && expression[i] <= '9' {
				i++
			}
			value, parseErr := strconv.ParseInt(expression[start:i], 10, 64)
			if parseErr != nil {
				return fmt.Errorf("неверное число: %w", parseErr)
			}
			values.Push(strconv.FormatInt(value, 10))
			tokens++
			expectOperand = false
			for {
				op, ok := operators.Peek()
				if !ok || (op != "u+" && op != "u-") {
					break
				}
				if err := applyTop(); err != nil {
					return err
				}
			}
			continue
		}

		switch c {
		case '(':
			if !expectOperand {
				return errors.New("перед '(' отсутствует операция")
			}
			operators.Push("(")
			i++
		case ')':
			if expectOperand {
				return errors.New("пустые скобки или отсутствующий операнд")
			}
			foundOpen := false
			for operators.Len() > 0 {
				op, _ := operators.Peek()
				if op == "(" {
					_, _ = operators.Pop()
					foundOpen = true
					break
				}
				if err := applyTop(); err != nil {
					return err
				}
			}
			if !foundOpen {
				return errors.New("лишняя закрывающая скобка")
			}
			for {
				op, ok := operators.Peek()
				if !ok || (op != "u+" && op != "u-") {
					break
				}
				if err := applyTop(); err != nil {
					return err
				}
			}
			expectOperand = false
			i++
		case '+', '-', '*':
			op := string(c)
			if expectOperand {
				if c == '*' {
					return errors.New("операция '*' не может быть унарной")
				}
				if c == '+' {
					operators.Push("u+")
				} else {
					operators.Push("u-")
				}
				i++
				continue
			}
			for operators.Len() > 0 {
				top, _ := operators.Peek()
				if top == "(" || precedence(top) < precedence(op) {
					break
				}
				if err := applyTop(); err != nil {
					return err
				}
			}
			operators.Push(op)
			expectOperand = true
			i++
		default:
			return fmt.Errorf("недопустимый символ %q в выражении", c)
		}
	}

	if tokens == 0 || expectOperand {
		return errors.New("выражение заканчивается без операнда")
	}
	for operators.Len() > 0 {
		op, _ := operators.Peek()
		if op == "(" {
			return errors.New("непарная открывающая скобка")
		}
		if err := applyTop(); err != nil {
			return err
		}
	}
	if values.Len() != 1 {
		return errors.New("ошибка структуры выражения")
	}
	answer, _ := values.Pop()
	fmt.Fprintln(output, answer)
	return nil
}
