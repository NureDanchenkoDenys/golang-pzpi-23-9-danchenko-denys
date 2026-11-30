package numfile

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func WriteAbsoluteNumbers(filename string, numbers []int) error {
	var content strings.Builder

	for _, number := range numbers {
		if number < 0 {
			number = -number

			if number < 0 {
				return fmt.Errorf("переповнення під час обчислення модуля")
			}
		}

		fmt.Fprintln(&content, number)
	}

	return os.WriteFile(filename, []byte(content.String()), 0644)
}

func ReadNumbers(filename string) ([]int, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var numbers []int

	for {
		var number int

		_, err := fmt.Fscan(file, &number)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("некоректні дані у файлі: %w", err)
		}

		numbers = append(numbers, number)
	}

	if len(numbers) == 0 {
		return nil, fmt.Errorf("файл не містить чисел")
	}

	return numbers, nil
}

func CountEven(filename string) (int, error) {
	numbers, err := ReadNumbers(filename)
	if err != nil {
		return 0, err
	}

	count := 0

	for _, number := range numbers {
		if number%2 == 0 {
			count++
		}
	}

	return count, nil
}
