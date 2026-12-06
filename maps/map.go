package main

import "strings"

func wordCount(text string) map[string]int {
	st := make(map[string]int)
	words := strings.Fields(text)
	for _, word := range words {
		st[word]++
	}
	return st
}

func main() {
	res := wordCount("apple banana apple orange banana apple")
	for a, b := range res {
		println(a, b)
	}
}

func cont(word string, str map[string]int) bool {
	for k, _ := range str {
		if k == word {
			return true
		}
	}
	return false
}
