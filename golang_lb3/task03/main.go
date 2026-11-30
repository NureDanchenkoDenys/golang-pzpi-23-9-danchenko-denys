package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"strings"

	"golang_lb3/solver"
)

func main() {
	eps := flag.Float64("eps", 0.00005, "Допустима похибка")
	flag.Parse()

	a, b, err := solver.Scan(0, math.Pi/2, 0.1)
	if err != nil {
		fmt.Println("Помилка сканування:", err)
		return
	}

	ch := make(chan solver.Result, 2)

	go solver.RunMethod(
		"Дихотомія", solver.Bisection, a, b, *eps, ch,
	)

	go solver.RunMethod(
		"Прості ітерації", solver.Iteration, a, b, *eps, ch,
	)

	results := make(map[string]solver.Result)

	for i := 0; i < 2; i++ {
		result := <-ch
		results[result.Method] = result
	}

	var output strings.Builder

	fmt.Fprintln(&output, "Рівняння: x^2*cos(2*x) + 1 = 0")
	fmt.Fprintln(&output, "Початковий інтервал: [0; pi/2]")
	fmt.Fprintln(&output, "Крок сканування: 0.1")
	fmt.Fprintf(&output, "Відрізок локалізації: [%.1f; %.1f]\n", a, b)
	fmt.Fprintf(&output, "Допустима похибка: %.8f\n", *eps)

	for _, name := range []string{"Дихотомія", "Прості ітерації"} {
		result := results[name]

		fmt.Fprintf(&output, "\nМетод: %s\n", name)

		if result.Err != nil {
			fmt.Fprintln(&output, "Помилка:", result.Err)
			continue
		}

		fmt.Fprintf(&output, "Корінь: %.10f\n", result.Root)
		fmt.Fprintf(&output, "Кількість ітерацій: %d\n", result.Iterations)
		fmt.Fprintf(&output, "Оцінка похибки: %.3e\n", result.ErrorBound)
		fmt.Fprintf(&output, "Нев'язка |f(x)|: %.3e\n", result.Residual)
	}

	first := results["Дихотомія"]
	second := results["Прості ітерації"]

	if first.Err == nil && second.Err == nil {
		fmt.Fprintf(
			&output,
			"\nРізниця між наближеннями: %.3e\n",
			math.Abs(first.Root-second.Root),
		)
	}

	fmt.Print(output.String())

	filename := "data/roots.txt"

	if err := os.WriteFile(filename, []byte(output.String()), 0644); err != nil {
		fmt.Println("Помилка запису:", err)
		return
	}

	fmt.Println("\nРезультати записано у файл:", filename)
}
