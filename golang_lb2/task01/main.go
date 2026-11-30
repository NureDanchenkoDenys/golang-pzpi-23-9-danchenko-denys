package main

import (
	"bufio"
	"fmt"
	"os"
)

func readArray(reader *bufio.Reader, n int) ([]float64, error) {
	a := make([]float64, n)
	fmt.Printf("Введіть %d елементів масиву:\n", n)

	for i := range a {
		if _, err := fmt.Fscan(reader, &a[i]); err != nil {
			return nil, fmt.Errorf("не вдалося прочитати елемент %d", i+1)
		}
	}

	return a, nil
}

func printArray(a []float64) {
	fmt.Println("Масив:", a)
}

func processArray(a []float64) (float64, float64, float64) {
	maxEven := a[1]
	minOdd := a[0]

	for i, value := range a {
		if (i+1)%2 == 0 {
			if value > maxEven {
				maxEven = value
			}
		} else if value < minOdd {
			minOdd = value
		}
	}

	return maxEven, minOdd, maxEven + minOdd
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	var n int

	fmt.Print("Введіть непарне N (не менше 3): ")
	if _, err := fmt.Fscan(reader, &n); err != nil {
		fmt.Println("Помилка: N має бути цілим числом.")
		return
	}

	if n < 3 || n%2 == 0 {
		fmt.Println("Помилка: N має бути непарним і не меншим за 3.")
		return
	}

	a, err := readArray(reader, n)
	if err != nil {
		fmt.Println("Помилка:", err)
		return
	}

	printArray(a)

	maxEven, minOdd, sum := processArray(a)
	fmt.Println("Максимум на парних позиціях:", maxEven)
	fmt.Println("Мінімум на непарних позиціях:", minOdd)
	fmt.Println("Сума:", sum)
}
