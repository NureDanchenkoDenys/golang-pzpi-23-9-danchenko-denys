package main

import "fmt"

func main() {
	var a, b, c float64

	fmt.Println("Введіть три числа через пробіл:")

	if _, err := fmt.Scan(&a, &b, &c); err != nil {
		fmt.Println("Помилка: потрібно ввести три числа.")
		return
	}

	minimum, maximum := a, a

	if b <= a && b <= c {
		minimum = b
	}
	if c <= a && c <= b {
		minimum = c
	}

	if b >= a && b >= c {
		maximum = b
	}
	if c >= a && c >= b {
		maximum = c
	}

	sum := minimum + maximum

	fmt.Printf("Найменше число: %g\n", minimum)
	fmt.Printf("Найбільше число: %g\n", maximum)
	fmt.Printf("Сума: %g\n", sum)
}
