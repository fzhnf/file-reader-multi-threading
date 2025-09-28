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

func MultipleReadersOnePrinterFix(filePath string) {
	fmt.Println("=== PART 3: Multiple Reader Threads Fix duplication ===")

	lines := make(chan string, 100)
	var readerWg sync.WaitGroup
	var printerWg sync.WaitGroup
	var totalLines int64
	numReaders := 3

	// Shared line counter - each reader will try to claim line numbers
	var globalLineCounter int64

	// Single printer thread
	printerWg.Add(1)
	go func() {
		defer printerWg.Done()
		for line := range lines {
			fmt.Println(line)
		}
	}()

	// Multiple reader threads - attempt to avoid duplicates using shared counter
	// BUG: This creates a race condition between file reading and line claiming!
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
			fileLineNumber := int64(0)

			for scanner.Scan() {
				fileLineNumber++

				// Try to "claim" this line number atomically
				claimedLineNumber := atomic.AddInt64(&globalLineCounter, 1)

				// BUG: Only process if our file position matches our claimed number
				// This will cause most lines to be skipped due to timing issues!
				if fileLineNumber == claimedLineNumber {
					lines <- fmt.Sprintf("[R%d-L%d] %s", readerID, claimedLineNumber, scanner.Text())
					atomic.AddInt64(&totalLines, 1)
				}
				// If fileLineNumber != claimedLineNumber, this line gets lost!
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

	fmt.Printf("Multiple-readers completed! Total lines processed: %d (many lines likely lost due to race condition)\n", totalLines)
}
