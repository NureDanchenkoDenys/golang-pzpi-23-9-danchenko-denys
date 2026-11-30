package main

import "fmt"

func main() {
	var matrix [4][5]int

	fmt.Println("Введіть матрицю 4 x 5: по 5 цілих чисел у кожному рядку.")

	for i := 0; i < len(matrix); i++ {
		fmt.Printf("Рядок %d: ", i+1)

		for j := 0; j < len(matrix[i]); j++ {
			if _, err := fmt.Scan(&matrix[i][j]); err != nil {
				fmt.Println("Помилка: потрібно вводити цілі числа.")
				return
			}
		}
	}

	fmt.Println("Введена матриця:")
	for _, row := range matrix {
		fmt.Println(row)
	}

	sum := 0

	for _, value := range matrix[3] {
		if value%2 == 0 {
			sum += value
		}
	}

	fmt.Println("Четвертий рядок:", matrix[3])
	fmt.Println("Сума парних чисел четвертого рядка:", sum)
}
