package main

import (
	"fmt"
	"os"
	"reloaded/processor"
)

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println("Ошибка чтения input.txt:", err)
		return
	}

	text := string(input)
	text = processor.Process(text)

	err = os.WriteFile("result.txt", []byte(text), 0644)
	if err != nil {
		fmt.Println("Ошибка записи result.txt:", err)
		return
	}

	fmt.Println("Обработка завершена.")
}
