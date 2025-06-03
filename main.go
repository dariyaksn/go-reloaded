package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"reloaded/processor"
	"strings"
)

func main() {
	args := os.Args[1:]

	if len(args) != 2 {
		fmt.Println("Ошибка: требуется два аргумента - входной и выходной .txt файлы")
		fmt.Println("Пример: go run . input.txt output.txt")
		return
	}

	if filepath.Ext(args[0]) != ".txt" {
		fmt.Println("Ошибка: входной файл должен быть .txt")
		return
	}

	if filepath.Ext(args[1]) != ".txt" {
		fmt.Println("Ошибка: выходной файл должен быть .txt")
		return
	}

	inputFile, err := os.Open(args[0])
	if err != nil {
		fmt.Printf("Ошибка открытия %s: %v\n", args[0], err)
		return
	}
	defer inputFile.Close()

	outputFile, err := os.Create(args[1])
	if err != nil {
		fmt.Printf("Ошибка создания %s: %v\n", args[1], err)
		return
	}
	defer outputFile.Close()

	scanner := bufio.NewScanner(inputFile)
	writer := bufio.NewWriter(outputFile)

	for scanner.Scan() {
		line := scanner.Text()

		if line == "" {
			writer.WriteString("\n")
			continue
		}

		left := countLeadingSpaces(line)
		right := countTrailingSpaces(line)

		trimmed := strings.TrimSpace(line)
		processed := processor.Process(trimmed)

		processed = strings.Repeat(" ", left) + processed + strings.Repeat(" ", right)
		writer.WriteString(processed + "\n")
	}

	if err := writer.Flush(); err != nil {
		fmt.Println("Ошибка записи в файл:", err)
	}

	fmt.Println("Обработка завершена.")
}

func countLeadingSpaces(s string) int {
	return len(s) - len(strings.TrimLeft(s, " "))
}

func countTrailingSpaces(s string) int {
	return len(s) - len(strings.TrimRight(s, " "))
}
