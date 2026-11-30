package main

import "fmt"

type Expression struct {
	X, Y float64
}

func sign(x float64) int {
	if x < 0 {
		return -1
	}
	if x > 0 {
		return 1
	}
	return 0
}

func (e Expression) Calculate(result *int) {
	*result = (sign(e.X) + sign(e.Y)) * sign(e.X+e.Y)
}

func main() {
	var expression Expression

	fmt.Print("Введіть x та y: ")
	if _, err := fmt.Scan(&expression.X, &expression.Y); err != nil {
		fmt.Println("Помилка: потрібно ввести два числа.")
		return
	}

	var result int
	expression.Calculate(&result)

	fmt.Println("sign(x):", sign(expression.X))
	fmt.Println("sign(y):", sign(expression.Y))
	fmt.Println("sign(x+y):", sign(expression.X+expression.Y))
	fmt.Println("Результат z:", result)
}
