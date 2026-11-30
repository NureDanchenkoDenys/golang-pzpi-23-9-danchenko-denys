package solver

import (
	"fmt"
	"math"
)

type Result struct {
	Method     string
	Root       float64
	Iterations int
	ErrorBound float64
	Residual   float64
	Err        error
}

type Method func(float64, float64, float64) (float64, int, float64, error)

func F(x float64) float64 {
	return x*x*math.Cos(2*x) + 1
}

func Scan(a, b, step float64) (float64, float64, error) {
	if a >= b || step <= 0 {
		return 0, 0, fmt.Errorf("некоректні параметри сканування")
	}

	for left := a; left < b; {
		right := math.Min(left+step, b)

		if F(left)*F(right) <= 0 {
			return left, right, nil
		}

		left = right
	}

	return 0, 0, fmt.Errorf("відрізок локалізації не знайдено")
}

func Bisection(a, b, eps float64) (float64, int, float64, error) {
	if a >= b || F(a)*F(b) > 0 {
		return 0, 0, 0, fmt.Errorf("некоректний відрізок локалізації")
	}

	for i := 0; i < 1000; i++ {
		middle := (a + b) / 2
		bound := (b - a) / 2

		if bound <= eps {
			return middle, i, bound, nil
		}

		if F(a)*F(middle) <= 0 {
			b = middle
		} else {
			a = middle
		}
	}

	return 0, 1000, 0, fmt.Errorf("перевищено кількість ітерацій")
}

func Iteration(a, b, eps float64) (float64, int, float64, error) {
	const lambda = 0.2
	const q = 0.5

	if a >= b || a < 1.1-1e-12 || b > 1.2+1e-12 {
		return 0, 0, 0, fmt.Errorf(
			"для цього ітераційного перетворення потрібен відрізок у [1.1; 1.2]",
		)
	}

	x := (a + b) / 2

	for i := 1; i <= 1000; i++ {
		next := x + lambda*F(x)

		if math.IsNaN(next) || math.IsInf(next, 0) {
			return 0, i, 0, fmt.Errorf("отримано некоректне наближення")
		}

		if next < a || next > b {
			return 0, i, 0, fmt.Errorf("наближення вийшло за межі відрізка")
		}

		bound := q / (1 - q) * math.Abs(next-x)

		if bound <= eps {
			return next, i, bound, nil
		}

		x = next
	}

	return 0, 1000, 0, fmt.Errorf("перевищено кількість ітерацій")
}

func RunMethod(
	name string,
	method Method,
	a, b, eps float64,
	ch chan<- Result,
) {
	result := Result{Method: name}

	defer func() {
		if r := recover(); r != nil {
			result.Err = fmt.Errorf("перехоплено паніку: %v", r)
		}

		ch <- result
	}()

	if eps <= 0 || math.IsNaN(eps) || math.IsInf(eps, 0) {
		panic("похибка має бути скінченним додатним числом")
	}

	result.Root, result.Iterations, result.ErrorBound, result.Err =
		method(a, b, eps)

	if result.Err == nil {
		result.Residual = math.Abs(F(result.Root))
	}
}
