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
