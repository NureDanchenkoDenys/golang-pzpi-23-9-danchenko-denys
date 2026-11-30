package main

import "fmt"

func main() {
	var rows, cols int

	fmt.Println("Введіть кількість рядків і стовпців:")

	if _, err := fmt.Scan(&rows, &cols); err != nil ||
		rows <= 0 || cols <= 0 {
		fmt.Println("Помилка: розміри мають бути додатними цілими числами.")
		return
	}

	matrix := make([][]int, rows)

	for i := range matrix {
		matrix[i] = make([]int, cols)

		fmt.Printf("Введіть %d цілих чисел для рядка %d:\n", cols, i+1)

		for j := range matrix[i] {
			if _, err := fmt.Scan(&matrix[i][j]); err != nil {
				fmt.Println("Помилка: потрібно вводити цілі числа.")
				return
			}
		}
	}

	fmt.Println("\nПочаткова матриця:")

	for _, row := range matrix {
		fmt.Println(row)
	}

	fmt.Println("\nРезультати обробки:")

	found := false

	for i, row := range matrix {
		allOdd := true
		positiveSum := 0

		for _, value := range row {
			if value%2 == 0 {
				allOdd = false
			}

			if value > 0 {
				positiveSum += value
			}
		}

		if allOdd {
			fmt.Printf(
				"Рядок %d: добуток непарний, сума додатних елементів = %d\n",
				i+1, positiveSum,
			)
			found = true
		} else {
			fmt.Printf("Рядок %d: добуток парний, рядок пропущено.\n", i+1)
		}
	}

	if !found {
		fmt.Println("Рядків із непарним добутком елементів немає.")
	}
}
