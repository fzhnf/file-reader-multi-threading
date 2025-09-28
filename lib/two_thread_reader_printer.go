// Package lib
package lib

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sync"
)

func TwoThreadReaderPrinter(filePath string) {
	lines := make(chan string)
	var wg sync.WaitGroup
	wg.Add(2)

	// Reader
	go func() {
		defer wg.Done()
		defer close(lines)

		file, err := os.Open(filePath)
		if err != nil {
			log.Println("Error opening file:", err)
			return
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
	}()

	// Printer
	go func() {
		defer wg.Done()
		lineCount := 0
		for line := range lines {
			fmt.Println(line)
			lineCount++
		}
		fmt.Printf("Printed %d lines\n", lineCount)
	}()

	wg.Wait()
}
