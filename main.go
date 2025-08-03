package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	f, err := os.ReadFile("messages.txt")
	if err != nil {
		log.Fatal(err)
	}

	fancyPrint(f)
}

func fancyPrint(file []byte) {
	// load in whole string
	// start at index 0
	// loop until index 7, appending to empty arr
	// print array
	// empty arr, continue
	// wrap whole thing in if statement to catch EOF
	var printable []string
	idx := 0
	readableFile := string(file)
	strlen := len(readableFile)

	for idx < strlen {
		i := 0
		printable = nil
		for i < 7 {
			printable = append(printable, string(readableFile[idx]))
			idx++
			i++
		}
		fmt.Println("Read: " + strings.Join(printable, ""))
		printable = printable[:0]
	}
}
