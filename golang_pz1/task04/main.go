package main

import "fmt"

func main() {
	var n int

	fmt.Print("Введіть натуральне число: ")
	fmt.Scan(&n)

	if n <= 0 {
		fmt.Println("Помилка: потрібно ввести ціле додатне число.")
		return
	}

	last := n % 10
	first := n

	for first >= 10 {
		first /= 10
	}

	sum := first + last

	fmt.Println("Перша цифра:", first)
	fmt.Println("Остання цифра:", last)
	fmt.Println("Сума першої та останньої цифр:", sum)
}
