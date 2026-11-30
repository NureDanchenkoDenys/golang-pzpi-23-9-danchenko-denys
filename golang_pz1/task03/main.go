package main

import "fmt"

func main() {
	var day int

	fmt.Print("Введіть номер дня тижня (1 — понеділок, 7 — неділя): ")
	fmt.Scan(&day)

	switch day {
	case 1:
		fmt.Println("Понеділок. Кількість занять: 2")
	case 2:
		fmt.Println("Вівторок. Кількість занять: 3")
	case 3:
		fmt.Println("Середа. Кількість занять: 5")
	case 4:
		fmt.Println("Четвер. Кількість занять: 2")
	case 5:
		fmt.Println("П'ятниця. Кількість занять: 2")
	case 6:
		fmt.Println("Субота. Кількість занять: 4")
	case 7:
		fmt.Println("Неділя. Кількість занять: 0")
	default:
		fmt.Println("Помилка: номер дня має бути від 1 до 7.")
	}
}
