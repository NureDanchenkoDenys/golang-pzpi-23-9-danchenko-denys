package main

import (
	"bufio"
	"fmt"
	"os"

	"golang_lb3/numfile"
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Перехоплено паніку:", r)
		}
	}()

	reader := bufio.NewReader(os.Stdin)

	var n int
	fmt.Print("Введіть кількість чисел: ")

	if _, err := fmt.Fscan(reader, &n); err != nil {
		fmt.Println("Помилка: потрібно ввести ціле число.")
		return
	}

	if n <= 0 {
		fmt.Println("Помилка: кількість чисел має бути додатною.")
		return
	}

	numbers := make([]int, n)

	fmt.Printf("Введіть %d цілих чисел: ", n)

	for i := range numbers {
		if _, err := fmt.Fscan(reader, &numbers[i]); err != nil {
			fmt.Printf("Помилка введення числа №%d.\n", i+1)
			return
		}
	}

	filename := "data/numbers.txt"

	if err := numfile.WriteAbsoluteNumbers(filename, numbers); err != nil {
		fmt.Println("Помилка запису:", err)
		return
	}

	fileNumbers, err := numfile.ReadNumbers(filename)
	if err != nil {
		fmt.Println("Помилка читання:", err)
		return
	}

	count, err := numfile.CountEven(filename)
	if err != nil {
		fmt.Println("Помилка підрахунку:", err)
		return
	}

	fmt.Println("Початкові числа:", numbers)
	fmt.Println("Числа у файлі:", fileNumbers)
	fmt.Println("Кількість парних чисел:", count)
	fmt.Println("Файл:", filename)
}
