package main

import "fmt"

func main() {
	var a, b, c float64

	fmt.Print("Введіть три дійсні числа через пробіл: ")
	fmt.Scan(&a, &b, &c)

	if a > 0 {
		a = a * a
	} else if a < 0 {
		a = a * a * a * a
	}

	if b > 0 {
		b = b * b
	} else if b < 0 {
		b = b * b * b * b
	}

	if c > 0 {
		c = c * c
	} else if c < 0 {
		c = c * c * c * c
	}

	fmt.Printf("Результат: a = %g, b = %g, c = %g\n", a, b, c)
}
