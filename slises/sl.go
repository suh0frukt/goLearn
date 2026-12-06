package main

import "fmt"

func main() {
	var a string
	var b int
	cart := []string{"Хлеб", "Молоко"}
	cart = append(cart, "Сыр")
	cart = append(cart, "Колбаса")
	cart = append(cart, "Яблоки")
	cart = append(cart, "Чай")

	cart1 := []string{"Хлеб", "Сыр"}
	cart2 := []string{"Молоко", "Чай", "Яблоки"}
	cart3 := append(cart1, cart2...)
	fmt.Println("Новый слайс: ", cart3)
	prices := []float64{50.5, 80.0, 300.0, 450.0, 120.0, 150.0}
	fmt.Println(cart)
	fmt.Println("Тотал:", getTotalPrice(prices))
	fmt.Println("Выберите какой товар удалить")
	fmt.Scan(&a)
	fmt.Println("После удаления:", DeleteProd(cart, a))

	fmt.Println("Выберите какой id удалить")
	fmt.Scan(&b)
	fmt.Println("До функции:", prices)
	fmt.Println("Результат:", splitBil(prices, b))
	fmt.Println("После функции:", prices)

	arr := [5]float64{10.5, 500.0, 20.0, 300.0, 15.0}

	fmt.Println("До функции:", arr)
	changeMaxToZero(arr)
	fmt.Println("После функции:", arr)
}

func getTotalPrice(p []float64) float64 {
	var total float64
	for i := range p {
		total += p[i]
	}
	return total
}

func DeleteProd(p []string, deletetovar string) []string {
	newslice := []string{}
	for i := range p {
		if p[i] != deletetovar {
			newslice = append(newslice, p[i])
		}
	}
	return newslice
}

func splitBil(pr []float64, index int) []float64 {
	sl := []float64{}
	sl = append(sl, pr[:index]...)
	sl = append(sl, pr[index+1:]...)
	return sl
}

func changeMaxToZero(a [5]float64) {
	maxel := a[0]
	for i := 0; i < len(a); i++ {
		if a[i] > maxel {
			maxel = a[i]
		}
	}
	for i := 0; i < len(a); i++ {
		if a[i] == maxel {
			a[i] = 0
		}
	}
}
