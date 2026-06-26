package main

import (
	"strings"
)

func GenerateArt(input string, banner map[rune][]string) string {
	if input == "" {
		return ""
	}

	input = strings.ReplaceAll(input, "\\n", `\n`)

	parts := SplitLine(input)

	result := ""
	for i, word := range parts {
		if word == "" {
			if i < len(parts)-1 {
				result += ("\n")
			}
			continue
		}

		row := RenderLine(word, banner)
		for _, line := range row {
			result += (line + "\n")
		}
	}

	return result
}
