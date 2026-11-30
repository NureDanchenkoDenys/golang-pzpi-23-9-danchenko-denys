package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type person struct {
	name  string
	adres string
	age   int
}

func main() {
	people := [4]person{
		{name: "Anna", adres: "Харків, вул. Сумська, 10", age: 20},
		{name: "Bohdan", adres: "Харків, вул. Полтавський Шлях, 15", age: 22},
		{name: "Andrii", adres: "Харків, просп. Науки, 12", age: 21},
		{name: "Olena", adres: "Харків, вул. Культури, 8", age: 19},
	}

	fmt.Println("Масив структур:")

	for i, p := range people {
		fmt.Printf(
			"%d. Ім’я: %s; адреса: %s; вік: %d\n",
			i+1, p.name, p.adres, p.age,
		)
	}

	fmt.Println("\nЛюди, імена яких починаються на латинську літеру A:")

	found := false

	for _, p := range people {
		if strings.HasPrefix(p.name, "A") {
			fmt.Printf(
				"Ім’я: %s; адреса: %s; вік: %d\n",
				p.name, p.adres, p.age,
			)
			found = true
		}
	}

	if !found {
		fmt.Println("Відповідних записів немає.")
	}

	lines := []string{
		"Перший рядок",
		"Другий рядок",
		"Третій рядок",
	}

	fmt.Println("\nПочатковий масив рядків:")

	for i, line := range lines {
		fmt.Printf("%d. %s\n", i+1, line)
	}

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Printf("\nВведіть позицію нового рядка від 1 до %d:\n", len(lines)+1)

	if !scanner.Scan() {
		fmt.Println("Не вдалося прочитати позицію.")
		return
	}

	position, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil || position < 1 || position > len(lines)+1 {
		fmt.Println("Помилка: введено недопустиму позицію.")
		return
	}

	fmt.Println("Введіть новий рядок:")

	if !scanner.Scan() {
		fmt.Println("Не вдалося прочитати новий рядок.")
		return
	}

	newLine := scanner.Text()
	index := position - 1

	lines = append(lines, "")

	copy(lines[index+1:], lines[index:])

	lines[index] = newLine

	fmt.Println("\nМасив після вставлення:")

	for i, line := range lines {
		fmt.Printf("%d. %s\n", i+1, line)
	}
}
