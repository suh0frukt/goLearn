// package main

// import "fmt"

// var sum int
// var sr float64

// func main() {
// 	mas := [6]int{4, 8, 15, 16, 23, 42}
// 	for i := 0; i < len(mas); i++ {
// 		sum = sum + mas[i]
// 	}

// 	sr = float64(sum) / 6
// 	// sr := sum / 6

// 	fmt.Println("Сумма:", sum)
// 	fmt.Println("Среднее:", sr)
// }

// package main

// import "fmt"

// var min, max = 100000000000, -10000000000

// func main() {
// 	nums := []int{3, -1, 7, 30000, 12, -5000}
// 	for _, val := range nums {
// 		if val > max {
// 			max = val
// 		}
// 		if val < min {
// 			min = val
// 		}
// 	}
// 	fmt.Println("MIN", min)
// 	fmt.Println("Max", max)
// }

package main

import "fmt"

func main() {
	var a, b, e float64
	var c string
	fmt.Println("Введите первое число")
	fmt.Scan(&a)
	fmt.Println("Введите Второе число")
	fmt.Scan(&b)
	fmt.Println("Введите операцию")
	fmt.Scan(&c)

	switch c {
	case "+":
		e = a + b
		fmt.Println(e)
	case "-":
		e = a - b
		fmt.Println(e)
	case "*":
		e = a * b
		fmt.Println(e)
	case "/":
		if b == 0 {
			fmt.Println("Ошибка деления на 0")
			return
		}
		e = a / b
		fmt.Println(e)
	default:
		fmt.Println("Неизвестный знак попробуйте еще раз")

	}
}
