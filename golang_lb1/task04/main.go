package main

import "fmt"

func main() {
	var n int

	fmt.Println("Введіть кількість елементів:")

	if _, err := fmt.Scan(&n); err != nil || n <= 0 {
		fmt.Println("Помилка: потрібне додатне ціле число.")
		return
	}

	numbers := make([]int, n)

	fmt.Printf("Введіть %d цілих чисел:\n", n)

	for i := range numbers {
		if _, err := fmt.Scan(&numbers[i]); err != nil {
			fmt.Println("Помилка: потрібно вводити цілі числа.")
			return
		}
	}

	fmt.Println("Початковий масив:", numbers)

	maxIndex := 0

	for i := 1; i < len(numbers); i++ {
		if numbers[i] > numbers[maxIndex] {
			maxIndex = i
		}
	}

	maximum := numbers[maxIndex]

	numbers = append(numbers[:maxIndex], numbers[maxIndex+1:]...)

	fmt.Println("Видалений максимальний елемент:", maximum)
	fmt.Println("Після видалення:", numbers)

	var k int

	fmt.Println("Введіть кількість елементів для додавання на початок:")

	if _, err := fmt.Scan(&k); err != nil || k < 0 {
		fmt.Println("Помилка: потрібне ціле число, не менше нуля.")
		return
	}

	added := make([]int, k)

	if k > 0 {
		fmt.Printf("Введіть %d цілих чисел для додавання:\n", k)
	}

	for i := range added {
		if _, err := fmt.Scan(&added[i]); err != nil {
			fmt.Println("Помилка: потрібно вводити цілі числа.")
			return
		}
	}

	numbers = append(added, numbers...)

	fmt.Println("Після додавання на початок:", numbers)

	for i, j := 0, len(numbers)-1; i < j; i, j = i+1, j-1 {
		numbers[i], numbers[j] = numbers[j], numbers[i]
	}

	fmt.Println("Після перевертання:", numbers)

	found := false

	for i, value := range numbers {
		if value%2 == 0 {
			fmt.Println("Перший парний елемент:", value)
			fmt.Println("Його індекс:", i)
			fmt.Println("Його порядковий номер:", i+1)

			found = true
			break
		}
	}

	if !found {
		fmt.Println("Парних елементів немає.")
	}
}
