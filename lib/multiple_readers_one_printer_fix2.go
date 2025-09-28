// Package lib
package lib

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"sort"
	"sync"
	"sync/atomic"
)

type LineWithIndex struct {
	Index   int64
	Content string
}

func MultipleReadersOnePrinterFix2(filePath string) {
	fmt.Println("=== PART 4: Multiple Reader Threads (Fix race condition with Chunking) ===")

	// First pass: scan file to find line boundaries
	lineOffsets, err := findLineOffsets(filePath)
	if err != nil {
		log.Fatal("Error finding line offsets:", err)
		return
	}

	if len(lineOffsets) == 0 {
		fmt.Println("File is empty")
		return
	}

	fmt.Printf("Found %d lines in file\n", len(lineOffsets)) // Fix: don't subtract 1

	// Channels for communication
	lines := make(chan LineWithIndex, 100)
	var readerWg sync.WaitGroup
	var printerWg sync.WaitGroup
	var totalLines int64

	numReaders := 3
	linesPerReader := len(lineOffsets) / numReaders // Fix: lineOffsets now contains exactly the number of lines

	// Single printer thread that maintains order
	printerWg.Add(1)
	go func() {
		defer printerWg.Done()

		// Collect all lines and sort by index to maintain order
		var allLines []LineWithIndex
		for line := range lines {
			allLines = append(allLines, line)
		}

		// Sort by index to ensure correct order
		sort.Slice(allLines, func(i, j int) bool {
			return allLines[i].Index < allLines[j].Index
		})

		// Print in order
		for _, line := range allLines {
			fmt.Printf("[Line %d] %s\n", line.Index, line.Content)
		}
	}()

	// Multiple reader threads - each processes a range of lines
	readerWg.Add(numReaders)
	for i := range numReaders {
		startLine := i * linesPerReader
		endLine := startLine + linesPerReader

		// Last reader takes any remaining lines
		if i == numReaders-1 {
			endLine = len(lineOffsets) // Fix: process up to the actual number of lines
		}

		go func(readerID int, startLine, endLine int) {
			defer readerWg.Done()

			if startLine >= endLine {
				return // No lines to process
			}

			file, err := os.Open(filePath)
			if err != nil {
				log.Printf("Reader %d: Error opening file: %v", readerID, err)
				return
			}
			defer file.Close()

			fmt.Printf("Reader %d processing lines %d to %d\n", readerID, startLine, endLine-1)

			// Process assigned lines
			for lineIndex := startLine; lineIndex < endLine; lineIndex++ {
				startOffset := lineOffsets[lineIndex]
				var endOffset int64

				// Calculate end offset for this line
				if lineIndex == len(lineOffsets)-1 {
					// Last line: read to end of file
					fileInfo, err := file.Stat()
					if err != nil {
						log.Printf("Reader %d: Error getting file size: %v", readerID, err)
						continue
					}
					endOffset = fileInfo.Size()
				} else {
					// Not last line: read up to start of next line
					endOffset = lineOffsets[lineIndex+1]
				}

				// Seek to line start
				_, err := file.Seek(startOffset, io.SeekStart)
				if err != nil {
					log.Printf("Reader %d: Error seeking to offset %d: %v", readerID, startOffset, err)
					continue
				}

				// Read exactly this line
				lineLength := endOffset - startOffset
				if lineLength <= 0 {
					continue // Skip empty lines
				}

				buffer := make([]byte, lineLength)
				_, err = io.ReadFull(file, buffer)
				if err != nil {
					log.Printf("Reader %d: Error reading line %d: %v", readerID, lineIndex, err)
					continue
				}

				// Remove trailing newline if present
				content := string(buffer)
				if len(content) > 0 && content[len(content)-1] == '\n' {
					content = content[:len(content)-1]
				}

				// Send to printer with index for ordering
				lines <- LineWithIndex{
					Index:   int64(lineIndex),
					Content: content,
				}

				atomic.AddInt64(&totalLines, 1)
			}

			fmt.Printf("Reader %d completed processing\n", readerID)
		}(i, startLine, endLine)
	}

	// Wait for all readers to complete, then close channel
	readerWg.Wait()
	close(lines)

	// Wait for printer to finish
	printerWg.Wait()

	fmt.Printf("Multiple-readers-fix2 completed! Total lines processed: %d\n", totalLines)
}

// findLineOffsets scans the file once to find the byte offset of each line
// Returns an array where each element is the starting byte position of a line
func findLineOffsets(filePath string) ([]int64, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var offsets []int64
	var currentOffset int64

	// First line starts at offset 0
	offsets = append(offsets, 0)

	reader := bufio.NewReader(file)

	for {
		line, err := reader.ReadBytes('\n')
		currentOffset += int64(len(line))

		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		// We found a complete line ending with \n
		// Next line starts at the current offset
		offsets = append(offsets, currentOffset)
	}

	return offsets, nil
}
