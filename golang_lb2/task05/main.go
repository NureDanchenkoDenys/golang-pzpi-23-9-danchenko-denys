package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type TextLines []string

type SequenceProcessor interface {
	Process() ([]int, []string)
}

func matchesAt(text, fragment []rune, start int) bool {
	if len(fragment) == 0 || start+len(fragment) > len(text) {
		return false
	}

	for i := range fragment {
		if text[start+i] != fragment[i] {
			return false
		}
	}
	return true
}

func processLine(line string, fragment []rune) (bool, string) {
	text := []rune(line)
	result := make([]rune, 0, len(text))
	found := false

	for i := 0; i < len(text); {
		if matchesAt(text, fragment, i) {
			found = true
			i += len(fragment)
		} else {
			if text[i] != ' ' {
				result = append(result, text[i])
			}
			i++
		}
	}

	return found, string(result)
}

func (lines TextLines) Process() ([]int, []string) {
	fragment := []rune(lines[0])
	numbers := make([]int, 0)
	result := make([]string, len(lines))

	for i, line := range lines {
		found, cleaned := processLine(line, fragment)

		if found {
			numbers = append(numbers, i+1)
		}
		result[i] = cleaned
	}

	return numbers, result
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Введіть кількість рядків: ")

	if !scanner.Scan() {
		fmt.Println("Помилка читання кількості рядків.")
		return
	}

	n, err := strconv.Atoi(scanner.Text())
	if err != nil || n < 1 {
		fmt.Println("Помилка: кількість рядків має бути додатним цілим числом.")
		return
	}

	lines := make(TextLines, n)

	for i := range lines {
		fmt.Printf("Рядок %d: ", i+1)

		if !scanner.Scan() {
			fmt.Println("Помилка читання рядка.")
			return
		}

		lines[i] = scanner.Text()

		if i == 0 && lines[i] == "" {
			fmt.Println("Помилка: перший рядок не може бути порожнім.")
			return
		}
	}

	var processor SequenceProcessor = lines
	numbers, result := processor.Process()

	fmt.Println("Номери рядків із фрагментом:", numbers)
	fmt.Println("Рядки після обробки:")

	for i, line := range result {
		fmt.Printf("%d: %q\n", i+1, line)
	}
}
