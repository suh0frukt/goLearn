// package main

// import (
// 	"fmt"
// 	"strings"
// )

// func main() {
// 	text := "Go это круто. Go быстрый. Go надежный. Изучай Go и пиши на Go!"
// 	analyzeText(text)

// }

// func analyzeText(text string) {
// 	text = strings.ToLower(text)
// 	words := strings.Fields(text)
// 	for i, word := range words {
// 		words[i] = strings.Trim(word, ".,!?;:")
// 	}
// 	fmt.Println(words)

// 	var mp = make(map[string]int)

// 	for _, v := range words {
// 		mp[v]++
// 	}

// 	maxWord := ""
// 	maxCount := 0
// 	for key, val := range mp {
// 		if val > maxCount {
// 			maxCount = val
// 			maxWord = key
// 		}

// 		fmt.Printf("Слово %s встретилось %d раз \n", key, val)
// 	}
// 	fmt.Printf("Самое частое слово: %s (встретилось %d раз)", maxWord, maxCount)
// }

// Задание: На вход подается мапа с именами студентов и их факультетами.
// Нужно вернуть новую мапу, где ключ — название факультета, а значение — слайс с именами студентов этого факультета.
package main

import "fmt"

func main() {

	students := map[string]string{
		"Анна":   "IT",
		"Иван":   "Экономика",
		"Мария":  "IT",
		"Петр":   "Медицина",
		"Ольга":  "IT",
		"Сергей": "Экономика",
	}

	fmt.Println(groupByFac(students))
}

func groupByFac(students map[string]string) map[string][]string {

	studentMap := make(map[string][]string)
	for key, value := range students {
		studentMap[value] = append(studentMap[value], key)
	}
	return studentMap
}
