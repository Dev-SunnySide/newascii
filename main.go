package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("error : invalid command ")
		return
	}

	input := strings.Join(os.Args[1:], " ")

	badchar, err := ValidateInput(input)
	if err != nil {
		fmt.Printf("%q is not a valid ascii character\n", badchar)
		return
	}

	banner, err := LoadBanner("standard.txt")
	if err != nil {
		fmt.Println("file not found")
		return
	}

	output := GenerateArt(input, banner)
	fmt.Print(output)
}
