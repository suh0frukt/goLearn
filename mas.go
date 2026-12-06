package main

import "fmt"

func main() {

	average := [10]int{5, 3, 4, 2, 5, 4, 3, 5, 3, 4}

	var a int
	fmt.Println("Введите порог")
	fmt.Scan(&a)

	fmt.Printf("Средний балл: %.2f\n", aveerage(average))
	fmt.Printf("Максимальная оценка: %d\n", maxGrade(average))
	fmt.Printf("Оценок ниже %d: %d\n", a, countBelow(average, a))
}

func aveerage(g [10]int) float64 {
	cr := 0
	for i := 0; i < len(g); i++ {
		cr += g[i]
	}
	return float64(cr) / float64(len(g))
}

func maxGrade(g [10]int) int {
	maxV := g[0]
	for i := 0; i < len(g); i++ {
		if g[i] > maxV {
			maxV = g[i]
		}
	}
	return maxV
}

func countBelow(g [10]int, treshhold int) int {
	count := 0
	for i := 0; i < len(g); i++ {
		if g[i] < treshhold {
			count += 1
		}
	}
	return count
}
