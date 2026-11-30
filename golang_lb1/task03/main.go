package main

import (
	"fmt"
	"math"
)

func main() {
	const (
		a    = 0.75
		b    = 1.19
		c    = -2.5
		step = 0.1
	)

	fmt.Println("Таблиця значень функції")
	fmt.Println("Проміжок: [0; 2], крок: 0.1")
	fmt.Println("a = 0.75, b = 1.19, c = -2.5")
	fmt.Println()
	fmt.Printf("%-6s %s\n", "x", "y")

	for i := 0; i <= 20; i++ {
		x := float64(i) * step

		switch {
		case x < 0.5:
			y := a*x + b*math.Cos(x)
			fmt.Printf("%-6.1f %.6f\n", x, y)

		case x < 1:
			y := b*x*x + c*math.Sin(2*x)
			fmt.Printf("%-6.1f %.6f\n", x, y)

		default:
			fmt.Printf("%-6.1f %s\n", x, "не визначено умовою")
		}
	}
}
