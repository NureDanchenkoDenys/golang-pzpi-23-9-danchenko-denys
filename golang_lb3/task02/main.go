package main

import (
	"fmt"

	"golang_lb3/applicants"
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Перехоплено паніку:", r)
		}
	}()

	if err := run(); err != nil {
		fmt.Println("Помилка:", err)
	}
}

func run() error {
	filename := "data/applicants.json"

	records := []applicants.Applicant{
		{
			FullName:           "Мельник Іван Петрович",
			BirthYear:          2007,
			ExamMarks:          [3]int{180, 175, 190},
			CertificateAverage: 10.5,
		},
		{
			FullName:           "Коваль Олена Сергіївна",
			BirthYear:          2006,
			ExamMarks:          [3]int{185, 190, 180},
			CertificateAverage: 11.2,
		},
		{
			FullName:           "Шевченко Олег Андрійович",
			BirthYear:          2007,
			ExamMarks:          [3]int{160, 170, 175},
			CertificateAverage: 9.8,
		},
	}

	if err := applicants.Write(filename, records); err != nil {
		return err
	}

	fmt.Println("Початковий вміст файлу:")

	if err := applicants.Print(filename); err != nil {
		return err
	}

	var number int
	fmt.Print("\nВведіть номер запису для видалення: ")

	if _, err := fmt.Scan(&number); err != nil {
		return fmt.Errorf("потрібно ввести цілий номер: %w", err)
	}

	if err := applicants.Delete(filename, number); err != nil {
		return err
	}

	fmt.Println("\nПісля видалення:")

	if err := applicants.Print(filename); err != nil {
		return err
	}

	newRecord := applicants.Applicant{
		FullName:           "Бондаренко Марія Олександрівна",
		BirthYear:          2007,
		ExamMarks:          [3]int{175, 185, 180},
		CertificateAverage: 10.8,
	}

	fmt.Println("\nНовий абітурієнт:", newRecord.FullName)
	fmt.Print("Введіть позицію для додавання: ")

	if _, err := fmt.Scan(&number); err != nil {
		return fmt.Errorf("потрібно ввести цілу позицію: %w", err)
	}

	if err := applicants.Insert(filename, number, newRecord); err != nil {
		return err
	}

	fmt.Println("\nПісля додавання:")

	if err := applicants.Print(filename); err != nil {
		return err
	}

	fmt.Println("\nФайл:", filename)
	return nil
}
