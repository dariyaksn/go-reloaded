package main

import (
	"bufio"
	"fmt"
	"os"
	"reloaded/processor"
)

func main() {

	args := os.Args[1:]

	inputFile, err := os.Open(args[0])
	if err != nil {
		fmt.Println("Ошибка открытия input.txt:", err)
		return
	}
	defer inputFile.Close()

	outputFile, err := os.Create(args[1])
	if err != nil {
		fmt.Println("Ошибка создания result.txt:", err)
		return
	}
	defer outputFile.Close()

	scanner := bufio.NewScanner(inputFile)
	writer := bufio.NewWriter(outputFile)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			writer.WriteString("\n") // пустая строка сохраняется
			continue
		}
		processed := processor.Process(line)
		writer.WriteString(processed + "\n") // предложение -> строка
	}

	if err := writer.Flush(); err != nil {
		fmt.Println("Ошибка записи в файл:", err)
	}

	fmt.Println("Обработка завершена.")
}
