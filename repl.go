package main

import (
	"strings"
)

func cleanInput(input string) []string {
	var x []string = make([]string, 0)
	x = strings.Fields(strings.ToLower(input))
	return x
}
