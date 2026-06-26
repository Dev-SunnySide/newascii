package main

import (
	"fmt"
	"os"
	"strings"
)

func LoadBanner(filename string) (map[rune][]string, error) {

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("file reading file")

	}
	if len(data) == 0 {
		return nil, fmt.Errorf("file is empty")
	}
	window := strings.ReplaceAll(string(data), "\r\n", "\n")
	line := strings.Split(window, "\n")

	index := 1
	char := rune(32)
	font := make(map[rune][]string)

	for char <= 126 {
		if index+8 > len(line) {
			return nil, fmt.Errorf("invaild banner file")
		}
		font[char] = line[index : index+8]
		index = index + 9
		char++
	}
	if len(font) != 95 {
		return nil, fmt.Errorf("character isn't 95")
	}

	return font, nil

}
