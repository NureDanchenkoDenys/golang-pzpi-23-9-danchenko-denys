package main

import "fmt"

func main() {
	fmt.Print("Введіть натуральне чотиризначне число (1000–9999): ")
	var n int
	fmt.Scan(&n)

	first := n / 1000
	second := n / 100 % 10
	third := n / 10 % 10
	fourth := n % 10

	leftSum := first + second
	rightSum := third + fourth
	equal := leftSum == rightSum

	fmt.Printf("Сума перших двох цифр: %d + %d = %d\n", first, second, leftSum)
	fmt.Printf("Сума останніх двох цифр: %d + %d = %d\n", third, fourth, rightSum)
	fmt.Println("Суми рівні:", equal)
}
