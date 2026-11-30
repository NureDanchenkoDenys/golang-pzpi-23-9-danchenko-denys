package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

type Array []int
type Matrix [][]int

type Processor interface {
	Process()
}

func (a Array) Process() {
	even := make([]int, 0)

	for _, value := range a {
		if value%2 == 0 {
			even = append(even, value)
		}
	}

	sort.Ints(even)

	k := 0
	for i, value := range a {
		if value%2 == 0 {
			a[i] = even[k]
			k++
		}
	}
}

func (m Matrix) Process() {
	for i := 1; i < len(m); i += 2 {
		left := 0
		right := len(m[i]) - 1

		for left < right {
			m[i][left], m[i][right] = m[i][right], m[i][left]
			left++
			right--
		}
	}
}

func readInt(reader *bufio.Reader) (int, error) {
	var token string

	if _, err := fmt.Fscan(reader, &token); err != nil {
		return 0, fmt.Errorf(
			"не вдалося прочитати ціле число: %w", err,
		)
	}

	value, err := strconv.Atoi(token)
	if err != nil {
		return 0, fmt.Errorf(
			"%q не є допустимим цілим числом", token,
		)
	}

	return value, nil
}

func readArray(reader *bufio.Reader) (Array, error) {
	fmt.Println("Введіть кількість елементів масиву:")

	n, err := readInt(reader)
	if err != nil {
		return nil, err
	}
	if n <= 0 {
		return nil, fmt.Errorf(
			"кількість елементів масиву має бути додатною",
		)
	}

	a := make(Array, n)
	fmt.Printf("Введіть %d цілих елементів масиву:\n", n)

	for i := range a {
		a[i], err = readInt(reader)
		if err != nil {
			return nil, fmt.Errorf(
				"елемент %d масиву: %w", i+1, err,
			)
		}
	}

	return a, nil
}

func readMatrix(reader *bufio.Reader) (Matrix, error) {
	fmt.Println("Введіть кількість рядків і стовпців матриці:")

	rows, err := readInt(reader)
	if err != nil {
		return nil, err
	}

	cols, err := readInt(reader)
	if err != nil {
		return nil, err
	}

	if rows <= 0 || cols <= 0 {
		return nil, fmt.Errorf(
			"кількість рядків і стовпців має бути додатною",
		)
	}

	m := make(Matrix, rows)
	fmt.Println("Введіть цілі елементи матриці по рядках:")

	for i := range m {
		m[i] = make([]int, cols)

		for j := range m[i] {
			m[i][j], err = readInt(reader)
			if err != nil {
				return nil, fmt.Errorf(
					"елемент матриці (%d, %d): %w",
					i+1, j+1, err,
				)
			}
		}
	}

	return m, nil
}

func printData(a Array, m Matrix) {
	fmt.Println("Масив:", a)
	fmt.Println("Матриця:")

	for i, row := range m {
		fmt.Printf("Рядок %d: %v\n", i+1, row)
	}
}

func copyMatrix(m Matrix) Matrix {
	result := make(Matrix, len(m))

	for i := range m {
		result[i] = append([]int(nil), m[i]...)
	}

	return result
}

func demonstrate(a Array, m Matrix) {
	for mode := 1; mode <= 2; mode++ {
		arrayCopy := append(Array(nil), a...)
		matrixCopy := copyMatrix(m)

		if mode == 1 {
			fmt.Println("\nа) Прямі виклики методів:")

			arrayCopy.Process()
			matrixCopy.Process()
		} else {
			fmt.Println("\nб) Виклики через інтерфейс Processor:")

			processors := []Processor{arrayCopy, matrixCopy}
			for _, processor := range processors {
				processor.Process()
			}
		}

		printData(arrayCopy, matrixCopy)
	}
}

func main() {
	defer func() {
		if problem := recover(); problem != nil {
			fmt.Println("Виконання припинено через паніку:", problem)
		}
	}()

	reader := bufio.NewReader(os.Stdin)

	a, err := readArray(reader)
	if err != nil {
		fmt.Println("Помилка:", err)
		return
	}

	m, err := readMatrix(reader)
	if err != nil {
		fmt.Println("Помилка:", err)
		return
	}

	fmt.Println("\nПочаткові дані:")
	printData(a, m)

	demonstrate(a, m)
}
