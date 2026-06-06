package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func countErrorsInLog(fileName string) (int, int) {
	file, err := os.Open(fileName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка открытия %s: %v\n", fileName, err)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNumber := 0
	errorCount := 0

	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()

		if strings.Contains(strings.ToLower(line), "error") {
			errorCount++
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка чтения файла: %v\n", err)
		os.Exit(1)
	}

	return lineNumber, errorCount
}

func main() {
	const fileName = "logfile.log"

	totalines, errorCount := countErrorsInLog(fileName)

	fmt.Printf("Обработано строк: %d\n", totalines)
	fmt.Printf("Найдено строк со словом 'error': %d\n", errorCount)
}
