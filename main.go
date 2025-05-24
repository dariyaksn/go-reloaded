package main

import (
	"bufio"
	"fmt"
	"os"
	"reloaded/processor"
)

func main() {
	inputFile, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Ошибка открытия input.txt:", err)
		return
	}
	defer inputFile.Close()

	outputFile, err := os.Create("result.txt")
	if err != nil {
		fmt.Println("Ошибка создания result.txt:", err)
		return
	}
	defer outputFile.Close()

	scanner := bufio.NewScanner(inputFile)
	writer := bufio.NewWriter(outputFile)

	for scanner.Scan() {
		line := scanner.Text()
		processed := processor.Process(line)
		_, _ = writer.WriteString(processed + "\n")
	}

	if err := writer.Flush(); err != nil {
		fmt.Println("Ошибка записи в файл:", err)
	}

	fmt.Println("Обработка завершена.")
}
