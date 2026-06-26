package main

import (
	"strings"
)

func SplitLine(text string) []string {
	return strings.Split(text, `\n`)
}
