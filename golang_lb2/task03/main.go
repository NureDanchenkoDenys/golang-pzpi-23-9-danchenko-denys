package main

import (
	"bufio"
	"fmt"
	"os"
)

type Matrix [][]float64

type MatrixFiller interface {
	Fill(values []float64)
}

func (m Matrix) Fill(values []float64) {
	n := len(m)
	k := 0

	for diagonal := 2*n - 2; diagonal >= 0; diagonal-- {
		first := 0
		if diagonal >= n {
			first = diagonal - n + 1
		}

		last := n - 1
		if diagonal < n {
			last = diagonal
		}

		if diagonal%2 == 0 {
			for i := last; i >= first; i-- {
				m[i][diagonal-i] = values[k]
				k++
			}
		} else {
			for i := first; i <= last; i++ {
				m[i][diagonal-i] = values[k]
				k++
			}
		}
	}
}

func (m Matrix) Print() {
	for _, row := range m {
		for _, value := range row {
			fmt.Printf("%8g ", value)
		}
		fmt.Println()
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	var n int

	fmt.Print("Введіть порядок матриці n: ")
	if _, err := fmt.Fscan(reader, &n); err != nil || n <= 0 {
		fmt.Println("Помилка: n має бути додатним цілим числом.")
		return
	}

	values := make([]float64, n*n)
	fmt.Printf("Введіть %d чисел послідовності:\n", n*n)

	for i := range values {
		if _, err := fmt.Fscan(reader, &values[i]); err != nil {
			fmt.Printf("Помилка введення числа %d.\n", i+1)
			return
		}
	}

	matrix := make(Matrix, n)
	for i := range matrix {
		matrix[i] = make([]float64, n)
	}

	var filler MatrixFiller = matrix
	filler.Fill(values)

	fmt.Println("Матриця:")
	matrix.Print()
}
