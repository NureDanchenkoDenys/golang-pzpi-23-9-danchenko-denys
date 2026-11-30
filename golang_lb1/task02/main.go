package main

import "fmt"

func main() {
	lessonsByDay := map[int]int{
		1: 2, // Понеділок
		2: 3, // Вівторок
		3: 5, // Середа
		4: 2, // Четвер
		5: 2, // П’ятниця
		6: 4, // Субота
		7: 0, // Неділя
	}

	var day int

	fmt.Println("Введіть номер дня тижня від 1 до 7:")
	fmt.Println("1 – понеділок, 7 – неділя.")

	if _, err := fmt.Scan(&day); err != nil {
		fmt.Println("Помилка: потрібно ввести ціле число.")
		return
	}

	lessons, ok := lessonsByDay[day]
	if !ok {
		fmt.Println("Помилка: номер дня має бути від 1 до 7.")
		return
	}

	fmt.Printf("Номер дня тижня: %d\n", day)
	fmt.Printf("Кількість занять: %d\n", lessons)
}
