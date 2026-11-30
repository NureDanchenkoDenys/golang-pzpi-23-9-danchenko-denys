package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Введіть текст одним рядком:")

	text, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		fmt.Println("Помилка читання тексту:", err)
		return
	}

	words := strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) &&
			r != '\'' &&
			r != '’' &&
			r != 'ʼ'
	})

	fmt.Println("Слова, які містять м’який знак:")

	found := false

	for _, word := range words {
		if strings.ContainsAny(word, "ьЬ") {
			fmt.Println(word)
			found = true
		}
	}

	if !found {
		fmt.Println("Таких слів немає.")
	}
}
