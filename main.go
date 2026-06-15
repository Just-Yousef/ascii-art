package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: text")
		return
	}

	input := os.Args[1]
	if input == "" {
		return
	}

	data, err := os.ReadFile("standard.txt")
	if err != nil {
		fmt.Println("error reading this file", err)
		return
	}

	content := string(data)

	banner := strings.Split(content, "\n")

	parts := strings.Split(input, "\\n")

	for _, word := range parts {

		if word == "" {
            fmt.Println()
			continue
        }

		for row := 1; row <= 8; row++ {
			// fmt.Println("ROW:", row)

			for _, r := range word {

				// fmt.Println("Character:", string(r))

				if r < 32 || r > 126 {
					continue
				}

				index := (int(r)-32)*9 + row
				// fmt.Println("  ASCII:", int(r), "→ Index:", index)

				if index >= 0 && index < len(banner) {
					 fmt.Print(banner[index])
				}
			}

			fmt.Println()
		}
	}
}

