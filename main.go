package main

import (

	"fmt"
	"os"
	"reloaded/processor"
)

func main() {
	inputBytes, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println("Ошибка при чтении input.txt:", err)
		return
	}

	inputText := string(inputBytes)
	resultText := processor.Process(inputText)

	err = os.WriteFile("result.txt", []byte(resultText), 0644)
	if err != nil {
		fmt.Println("Ошибка при записи result.txt:", err)
		return
	}
	
}
