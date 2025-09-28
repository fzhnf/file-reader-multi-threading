// Package lib
package lib

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sync"
	"sync/atomic"
)

func MultipleReadersOnePrinter(filePath string) {
	fmt.Println("=== PART 2: Multiple Reader Threads ===")

	lines := make(chan string, 100)
	var readerWg sync.WaitGroup
	var printerWg sync.WaitGroup
	var totalLines int64
	numReaders := 3

	// Single printer thread
	printerWg.Add(1)
	go func() {
		defer printerWg.Done()
		for line := range lines {
			fmt.Println(line)
		}
	}()

	// Multiple reader threads - each reads the entire file independently
	// BUG: This will process each line 3 times (once per reader)!
	readerWg.Add(numReaders)
	for i := range numReaders {
		go func(readerID int) {
			defer readerWg.Done()

			file, err := os.Open(filePath)
			if err != nil {
				log.Printf("Reader %d: Error opening file: %v", readerID, err)
				return
			}
			defer file.Close()

			scanner := bufio.NewScanner(file)
			for scanner.Scan() {
				lines <- fmt.Sprintf("[R%d] %s", readerID, scanner.Text())
				atomic.AddInt64(&totalLines, 1)
			}

			if err := scanner.Err(); err != nil {
				log.Printf("Reader %d: Error reading: %v", readerID, err)
			}
		}(i)
	}

	// Wait for readers, close channel, then wait for printer
	readerWg.Wait()
	close(lines)
	printerWg.Wait()

	fmt.Printf("Multiple-readers completed! Total lines processed: %d (should be %dx original due to duplication bug)\n", totalLines, numReaders)
}
