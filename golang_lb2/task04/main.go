package main

import (
	"bufio"
	"fmt"
	"os"
)

type Text string

type TextProcessor interface {
	Process() string
}

func isVowel(ch rune) bool {
	for _, vowel := range "аеєиіїоуюяАЕЄИІЇОУЮЯaeiouAEIOU" {
		if ch == vowel {
			return true
		}
	}
	return false
}

func (t Text) Process() string {
	result := make([]rune, 0)

	for _, ch := range t {
		if !isVowel(ch) {
			result = append(result, ch)
		}
	}

	return string(result)
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Введіть рядок: ")

	if !scanner.Scan() {
		fmt.Println("Помилка: не вдалося прочитати рядок.")
		return
	}

	text := Text(scanner.Text())
	var processor TextProcessor = text

	fmt.Printf("Початковий рядок: %q\n", text)
	fmt.Printf("Рядок без голосних: %q\n", processor.Process())
}
