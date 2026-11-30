package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type Person struct {
	Surname, FirstName, Patronymic string
	Address, BirthDate             string
}

type Student struct {
	Person
	Values []float64
}

func fullName(p Person, parts ...string) string {
	names := []string{p.Surname, p.FirstName, p.Patronymic}
	copy(names, parts)
	return strings.Join(names, " ")
}

func minimum(first float64, rest ...float64) float64 {
	result := first
	for _, value := range rest {
		if value < result {
			result = value
		}
	}
	return result
}

func (p Person) Average(values ...float64) (float64, error) {
	if len(values) == 0 {
		return 0, fmt.Errorf("масив порожній")
	}
	sum := 0.0
	for _, value := range values {
		sum += value
	}
	result := sum / float64(len(values))
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return 0, fmt.Errorf("недопустимий результат обчислення середнього")
	}
	return result, nil
}

func (s Student) Average(values ...float64) (float64, error) {
	if len(values) == 0 {
		values = s.Values
	}
	return s.Person.Average(values...)
}

type Equation func(float64) float64

type IterationEquation interface {
	Next(float64) float64
}

func (f Equation) Next(x float64) float64 {
	return x - f(x)
}

func equationValue(x float64) float64 {
	return 3*math.Sin(math.Sqrt(x)) + 0.35*x - 3.8
}

func solveIterations(f *Equation, x, eps float64) (float64, int, error) {
	if f == nil || *f == nil {
		return 0, 0, fmt.Errorf("функцію рівняння не задано")
	}
	if math.IsNaN(x) || math.IsInf(x, 0) || x < 2 || x > 3 {
		return 0, 0, fmt.Errorf(
			"початкове наближення має належати [2; 3]")
	}
	if math.IsNaN(eps) || math.IsInf(eps, 0) || eps <= 0 {
		return 0, 0, fmt.Errorf(
			"точність має бути додатним скінченним числом")
	}
	var equation IterationEquation = *f
	const q = 0.8
	const limit = 10000
	for i := 1; i <= limit; i++ {
		next := equation.Next(x)
		if math.IsNaN(next) || math.IsInf(next, 0) ||
			next < 2 || next > 3 {
			return 0, i, fmt.Errorf("недопустиме значення наближення")
		}
		if q/(1-q)*math.Abs(next-x) <= eps {
			return next, i, nil
		}
		x = next
	}
	return 0, limit, fmt.Errorf("перевищено кількість ітерацій")
}

func readLine(in *bufio.Scanner) (string, error) {
	if !in.Scan() {
		if err := in.Err(); err != nil {
			return "", err
		}
		return "", fmt.Errorf("вхідні дані закінчилися")
	}
	text := strings.TrimSpace(in.Text())
	if text == "" {
		return "", fmt.Errorf("введено порожній рядок")
	}
	return text, nil
}

func parseNumber(text string) (float64, error) {
	value, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf(
			"%q не є допустимим скінченним числом", text)
	}
	return value, nil
}

func readStudents(in *bufio.Scanner) ([]Student, error) {
	fmt.Println("Введіть кількість записів:")
	text, err := readLine(in)
	if err != nil {
		return nil, err
	}
	n, err := strconv.Atoi(text)
	if err != nil || n <= 0 {
		return nil, fmt.Errorf(
			"кількість записів має бути цілим додатним числом")
	}
	students := make([]Student, n)
	for i := range students {
		fmt.Printf("\nВведення запису %d.\n", i+1)
		fmt.Println("Окремими рядками: прізвище, ім'я, по батькові,")
		fmt.Println("адреса, дата народження, числовий масив.")
		fmt.Println("Елементи масиву введіть через пробіл.")
		var data [6]string
		for j := range data {
			data[j], err = readLine(in)
			if err != nil {
				return nil, fmt.Errorf("запис %d: %w", i+1, err)
			}
		}
		students[i].Person = Person{
			data[0], data[1], data[2], data[3], data[4],
		}
		tokens := strings.Fields(data[5])
		students[i].Values = make([]float64, len(tokens))
		for j, token := range tokens {
			students[i].Values[j], err = parseNumber(token)
			if err != nil {
				return nil, fmt.Errorf(
					"запис %d: елемент %d: %w", i+1, j+1, err)
			}
		}
	}
	return students, nil
}

func printStudent(s Student) {
	fmt.Println("\nПІБ:", fullName(s.Person))
	fmt.Println("Адреса:", s.Address)
	fmt.Println("Дата народження:", s.BirthDate)
	fmt.Println("Масив:", s.Values)
}

func demonstrate(s Student) error {
	fmt.Println("\n1. Способи задання параметрів ПІБ:")
	fmt.Println("Усі складові явно:",
		fullName(s.Person, s.Surname, s.FirstName, s.Patronymic))
	fmt.Println("Усі складові із запису:", fullName(s.Person))
	fmt.Println("Прізвище явно, решта із запису:",
		fullName(s.Person, s.Surname))

	fmt.Println("\n2. Функція зі змінною кількістю параметрів:")
	fmt.Println("Мінімальний елемент:",
		minimum(s.Values[0], s.Values[1:]...))

	fmt.Println("\n3. Методи обчислення середнього арифметичного:")
	base, err := s.Person.Average(s.Values...)
	if err != nil {
		return err
	}
	derived, err := s.Average()
	if err != nil {
		return err
	}
	fmt.Printf("Person.Average з переданим масивом: %.6f\n", base)
	fmt.Printf("Student.Average з власним масивом: %.6f\n", derived)
	return nil
}

func run() error {
	in := bufio.NewScanner(os.Stdin)
	students, err := readStudents(in)
	if err != nil {
		return err
	}
	fmt.Println("\nВВЕДЕНІ ДАНІ:")
	for _, student := range students {
		printStudent(student)
	}
	fmt.Println("\nОБРОБКА ЗАПИСІВ:")
	for i, student := range students {
		fmt.Printf("\n--- Запис %d ---\n", i+1)
		if err := demonstrate(student); err != nil {
			return err
		}
	}
	fmt.Println("\n4. Розв'язання рівняння методом ітерацій:")
	fmt.Println("3*sin(sqrt(x)) + 0.35*x - 3.8 = 0; відрізок [2; 3]")
	fmt.Println("Введіть початкове наближення і точність окремими рядками:")
	var parameters [2]float64
	for i := range parameters {
		text, err := readLine(in)
		if err != nil {
			return err
		}
		parameters[i], err = parseNumber(text)
		if err != nil {
			return err
		}
	}
	start, eps := parameters[0], parameters[1]
	fmt.Printf("Початкове наближення: %g; точність: %g\n", start, eps)
	f := Equation(equationValue)
	root, iterations, err := solveIterations(&f, start, eps)
	if err != nil {
		return err
	}
	fmt.Printf("Обчислений корінь: %.8f\n", root)
	fmt.Printf("Кількість ітерацій: %d\n", iterations)
	fmt.Printf("Значення функції в корені: %.10f\n", f(root))
	return nil
}

func main() {
	defer func() {
		if problem := recover(); problem != nil {
			fmt.Println("Виконання припинено через паніку:", problem)
		}
	}()
	if err := run(); err != nil {
		fmt.Println("Помилка:", err)
	}
}
