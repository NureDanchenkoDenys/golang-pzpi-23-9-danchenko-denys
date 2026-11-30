package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

type STUDENT struct {
	NAME  string
	GROUP int
	SES   [5]int
}

func average(marks [5]int) float64 {
	sum := 0
	for _, mark := range marks {
		sum += mark
	}
	return float64(sum) / float64(len(marks))
}

func main() {
	var STUD1 [10]STUDENT
	reader := bufio.NewReader(os.Stdin)
	fileInfo, statErr := os.Stdin.Stat()
	echoInput := statErr == nil && fileInfo.Mode()&os.ModeCharDevice == 0

	fmt.Println("Введіть дані 10 студентів.")
	fmt.Println("Для кожного: окремий рядок з прізвищем та ініціалами,")
	fmt.Println("потім рядок з номером групи та п'ятьма оцінками від 1 до 5.")

	for i := range STUD1 {
		fmt.Printf("\nСтудент %d. Прізвище та ініціали: ", i+1)

		name, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Помилка читання імені.")
			return
		}

		STUD1[i].NAME = strings.TrimSpace(name)
		if echoInput {
			fmt.Println(STUD1[i].NAME)
		}
		if STUD1[i].NAME == "" {
			fmt.Println("Помилка: прізвище та ініціали не можуть бути порожніми.")
			return
		}

		fmt.Print("Номер групи та 5 оцінок через пробіл: ")

		_, err = fmt.Fscan(reader,
			&STUD1[i].GROUP,
			&STUD1[i].SES[0],
			&STUD1[i].SES[1],
			&STUD1[i].SES[2],
			&STUD1[i].SES[3],
			&STUD1[i].SES[4],
		)

		if err != nil {
			fmt.Println("Помилка: потрібно ввести номер групи та 5 цілих оцінок.")
			return
		}

		if echoInput {
			fmt.Print(STUD1[i].GROUP)
			for _, mark := range STUD1[i].SES {
				fmt.Printf(" %d", mark)
			}
			fmt.Println()
		}

		reader.ReadString('\n')

		if STUD1[i].GROUP <= 0 {
			fmt.Println("Помилка: номер групи має бути додатним.")
			return
		}

		for _, mark := range STUD1[i].SES {
			if mark < 1 || mark > 5 {
				fmt.Println("Помилка: оцінки мають бути від 1 до 5.")
				return
			}
		}
	}

	sort.SliceStable(STUD1[:], func(i, j int) bool {
		return STUD1[i].GROUP < STUD1[j].GROUP
	})

	fmt.Println("\nУсі студенти за зростанням номера групи:")
	for _, student := range STUD1 {
		fmt.Printf("%s | Група: %d | Оцінки: %v | Середній бал: %.2f\n",
			student.NAME, student.GROUP, student.SES, average(student.SES))
	}

	fmt.Println("\nСтуденти із середнім балом більше 4.0:")
	found := false

	for _, student := range STUD1 {
		avg := average(student.SES)

		if avg > 4.0 {
			fmt.Printf("%s | Група: %d | Середній бал: %.2f\n",
				student.NAME, student.GROUP, avg)
			found = true
		}
	}

	if !found {
		fmt.Println("Студентів із середнім балом більше 4.0 немає.")
	}
}
