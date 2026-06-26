package main

import "fmt"

func ValidateInput(text string) (rune, error) {

	for _, char := range text {
		if char != '\n' && (char < 32 || char > 126) {
			return char, fmt.Errorf(": ASCII value not found")
		}
	}
	return 0, nil
}
