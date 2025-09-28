# Evaluasi percobaan implementasi Multi Threading pada tugas membaca berkas menggunakan Golang

>Task:
>	1. Buatlah program (pilih salah satu: java, python, rust, golang). Buat program sederhana yang menggunakan dua thread. Satu thread bertugas membaca data dari file, dan thread lain bertugas menampilkan data ke layar.
>	2. Buat modifikasi pada program sehingga proses pembacaan file dipecah menjadi beberapa thread yang bekerja secara bersamaan.


## introduction
Eksperimen ini bermula dari kebingungan sederhana: ketika beberapa goroutine ingin membaca satu berkas secara bersamaan, bagaimana mereka mengetahui baris mana yang boleh diproses tanpa saling menumpuk atau justru melewatkan data? Masalah intinya adalah _shared counter_—sebuah nilai yang semua goroutine pakai untuk mencatat “baris terakhir yang sudah diambil”. Tanpa _locking_ (kunci) untuk menjamin hanya satu goroutine yang boleh menulis atau membaca counter tersebut pada waktu yang sama, akan muncul _race condition_, yaitu keadaan di mana dua goroutine saling mendahului dan hasil akhirnya menjadi tidak terduga. Go menyediakan operasi _atomic_ sebagai salah satu cara mengunci akses secara implisit: setiap kenaikan counter dilakukan dalam satu langkah yang tak dapat diinterupsi. Dengan mencatat apa yang terjadi saat kita menggunakan (atau justru mengabaikan) mekanisme-mekanisme ini, praktikum ini ingin menunjukkan bahwa “paralel” bukan sekadar menambah goroutine, melainkan juga memahami bagaimana data dibagi, diklaim, dan dilindungi agar tetap konsisten.


## Rincian Implementasi

### struktur folder

```sh
fzhnf@fedora> eza --tree 
.
├── big.txt
├── go.mod
├── lib
│   ├── multiple_readers_one_printer.go
│   ├── multiple_readers_one_printer_fix.go
│   ├── multiple_readers_one_printer_fix2.go
│   └── two_thread_reader_printer.go
└── main.go

```

### Kode Utama

```go
package main

import (
 "fileReader/lib"
 "fmt"
 "os"
)

func main() {
 const filePath = "big.txt"

 // Check if argument is provided
 if len(os.Args) < 2 {
  fmt.Println("Usage: go run main.go <mode>")
  fmt.Println("Modes:")
  fmt.Println("  single    - Run TwoThreadReaderPrinter")
  fmt.Println("  multiple  - Run MultipleReadersOnePrinter")
  fmt.Println("  multiple-fix - Run MultipleReadersOnePrinterFix")
  fmt.Println("  multiple-fix2 - Run MultipleReadersOnePrinterFix2")

  os.Exit(1)
 }

 mode := os.Args[1]

 switch mode {
 case "single":
  fmt.Println("Running TwoThreadReaderPrinter...")
  lib.TwoThreadReaderPrinter(filePath)
 case "multiple":
  fmt.Println("Running MultipleReadersOnePrinter...")
  lib.MultipleReadersOnePrinter(filePath)
 case "multiple-fix":
  fmt.Println("Running MultipleReadersOnePrinterFix...")
  lib.MultipleReadersOnePrinterFix(filePath)
 case "multiple-fix2":
  fmt.Println("Running MultipleReadersOnePrinterFix2...")
  lib.MultipleReadersOnePrinterFix2(filePath)
 default:
  fmt.Printf("Error: Unknown mode '%s'\n", mode)
  fmt.Println("Valid modes: single, multiple")
  os.Exit(1)
 }
}
```

### Implementasi 1: Two Thread of Reader & Printer 

```go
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
 fmt.Println("=== PART 1: One Reader and One Printer Threads ===")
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
```

### Implementasi 2:  Multi Reader (versi simple dimana masing-masing thread bekerja independen, menyebabkan hasil baca berupa 3x duplikasi)

```go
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
```

### Implementasi 3: Multi Reader Fix (memperbaiki code duplication, tapi melahirkan race condition, AI GENERATED)

```go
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
```

### Implementasi 4: Multi Reader Fix2 (pendekatan chunking, AI GENERATED)

```go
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
```

## Hasil Uji Kinerja

### Konfigurasi Uji

- **File**: `big.txt` (3000 baris berisi "hello world")
- **Perintah**: `time go run main.go <mode>`
- **Jumlah Eksekusi**: 10 per implementasi
- **Host**: ASUS TUF Gaming A16 FA617NS_FA617NS (1.0)
- **Kernel**: Linux 6.16.8-200.fc42.x86_64
- **Shell**: fish 4.0.2
- **Terminal**: zellij 0.42.2
- **CPU**: AMD Ryzen 7 7735HS (16) @ 4.83 GHz
- **Memory**: 14.85 GiB

### Ringkasan Hasil

#### Implementasi 1: Pembaca Tunggal (`single`)

```
run 1: 76.09 millis, 3000 lines
run 2: 77.67 millis, 3000 lines
run 3: 72.16 millis, 3000 lines
run 4: 69.06 millis, 3000 lines
run 5: 90.61 millis, 3000 lines
run 6: 78.89 millis, 3000 lines
run 7: 67.21 millis, 3000 lines
run 8: 72.17 millis, 3000 lines
run 9: 77.86 millis, 3000 lines
run 10: 73.23 millis, 3000 lines
```

#### Implementasi 2: Pembaca Ganda dengan Duplikasi (`multiple`)

```
run 1: 94.88 millis, 9000 lines 
run 2: 96.66 millis, 9000 lines
run 3: 97.69 millis, 9000 lines
run 4: 84.15 millis, 9000 lines
run 5: 80.68 millis, 9000 lines
run 6: 93.05 millis, 9000 lines
run 7: 88.01 millis, 9000 lines
run 8: 97.75 millis, 9000 lines
run 9: 86.16 millis, 9000 lines
run 10: 88.42 millis, 9000 lines
```

#### Implementasi 3: Perbaikan namun dengan Race Condition (`multiple-fix`)

```
run 1: 68.00 millis, 86 lines
run 2: 58.73 millis, 65 lines
run 3: 53.15 millis, 102 lines
run 4: 61.00 millis, 64 lines
run 5: 67.87 millis, 102 lines
run 6: 51.92 millis, 1 lines
run 7: 65.28 millis, 102 lines
run 8: 63.74 millis, 101 lines
run 9: 49.84 millis, 102 lines
run 10: 51.23 millis, 102 lines
```

#### Implementasi 4: Perbaikan Pemotongan Pembaca Multi (`multiple-fix2`)

```
run 1: 76.90 millis, 3000 lines
run 2: 55.92 millis, 3000 lines
run 3: 73.20 millis, 3000 lines
run 4: 76.86 millis, 3000 lines
run 5: 79.40 millis, 3000 lines
run 6: 70.52 millis, 3000 lines
run 7: 68.31 millis, 3000 lines
run 8: 67.69 millis, 3000 lines
run 9: 74.02 millis, 3000 lines
run 1: 68.29 millis, 3000 lines
```

### Analisis

#### Keakuratan

- **Single**: ✅ Memproses semua 3000 baris dengan benar
- **Multiple**: ❌ Memproses 9000 baris (duplikasi berdasarkan jumlah thread yaitu 3)
- **Multiple-fix**: ❌ Kerusakan data parah (85-99% baris hilang)
- **Multiple-fix2**: ✅ Memproses semua 3000 baris dengan benar

#### Peringkat Kinerja (berdasarkan waktu eksekusi)

1. **Multiple-fix**: 59.076 ms (tetapi dengan kehilangan data yang besar)  
2. **Multiple-fix2**: 71.111 ms  
3. **Single**: 75.495 ms  
4. **Multiple**: 90.745 ms

### Kesimpulan

- Penggunaan pembaca ganda dengan duplikasi menunjukkan beban tambahan dari pemrosesan berlebihan
- Kondisi race “fix” tampak paling cepat tetapi kehilangan data terbanyak
- Pendekatan chunking (fix2) memberikan hasil yang benar dengan kinerja yang wajar

eksperimen ini menunjukkan bahwa “paralel” belum tentu “lebih cepat” jika tidak disertai kebijakan penjadwalan dan sinkronisasi yang tepat. Thread tunggal tetap kompetitif pada I/O sekuensial, sementara chunking berbasis offset (`multiple-fix2`) adalah satu-satunya strategi multi-reader yang benar-benar mempertahankan semua data tanpa duplikasi, bahkan hampir menyamai waktu sekuensial. *Race condition* pada `multiple-fix` mengingatkan bahwa *shared counter* tanpa *locking* membuat program “cepat” tapi tidak dapat dipercaya.