package main

import (
	"fmt"
	"strings"
)

func main() {
	text := "Go это круто. Go быстрый. Go надежный. Изучай Go и пиши на Go!"
	analyzeText(text)

}

func analyzeText(text string) {
	text = strings.ToLower(text)
	words := strings.Fields(text)
	for i, word := range words {
		words[i] = strings.Trim(word, ".,!?;:")
	}
	fmt.Println(words)

	var mp = make(map[string]int)

	for _, v := range words {
		mp[v]++
	}

	maxWord := ""
	maxCount := 0
	for key, val := range mp {
		if val > maxCount {
			maxCount = val
			maxWord = key
		}

		fmt.Printf("Слово %s встретилось %d раз \n", key, val)
	}
	fmt.Printf("Самое частое слово: %s (встретилось %d раз)", maxWord, maxCount)
}
