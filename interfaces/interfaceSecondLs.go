/*
Задание — анализатор кодов ответов сервера.

Цель задания — изучить пустой интерфейс any, безопасное утверждение
типа (Type Assertion) и конструкцию comma-ok.

Закрепить работу со слайсами, map, функциями, циклами,
условными конструкциями, приведением типов и форматированием вывода.

На вход подаётся слайс []any, содержащий HTTP-коды ответов сервера
и посторонние данные различных типов (string, bool, float64, nil).

Необходимо реализовать следующие функции:

 1. FilterInts — отфильтровать исходный слайс с помощью безопасного
    Type Assertion и вернуть новый слайс []int, содержащий только
    целые числа. Исходный слайс должен остаться неизменным.

 2. CountCodes — подсчитать количество появлений каждого HTTP-кода
    и вернуть map[int]int, где ключ — код ответа, значение —
    количество его появлений.

 3. MostFrequentCode — определить наиболее часто встречающийся
    код ответа. Если мапа пустая, вернуть 0.

 4. ErrorPercentage — рассчитать процент ошибочных ответов сервера.
    Ошибочными считаются коды от 400 до 599 включительно.
    Если слайс пустой, вернуть 0.

В функции main организовать взаимодействие всех функций
и вывести итоговую статистику:
- общее количество полученных элементов;
- количество корректных и отброшенных элементов;
- статистику появления каждого кода;
- наиболее частый код ответа;
- процент ошибочных ответов с точностью до двух знаков после запятой.

Ограничения:
- Не использовать Type Switch.
- Использовать безопасный Type Assertion через ok.
- Каждая функция должна отвечать за свою задачу.
*/
package main

import "fmt"

func main() {

	data := []any{
		200, "200", 404, true, 500,
		200, nil, 404, 3.14, 201,
		"error", 500, 200, false, 400,
		404.0, 200, 201, "500", 404,
	}

	filtered := FilterInts(data)
	fmt.Printf("Всего получено элементов: %v\n", len(data))
	fmt.Printf("Корректных элементов: %v\n", len(filtered))
	fmt.Printf("Отброшено элементов: %v\n", len(data)-len(filtered))

	fmt.Println("Статистика ответов сервера:")
	countMap := CountCodes(filtered)
	for k, v := range countMap {
		fmt.Printf("%d — %d\n", k, v)
	}

	mostPopular := MostFrequentCode(countMap)
	fmt.Printf("Самый частый код: %v\n", mostPopular)

	errors := ErrorPercentage(filtered)
	fmt.Printf("Процент ошибок: %.2f%%", errors)
}

func FilterInts(data []any) []int {

	var integers = []int{}
	for _, v := range data {
		if number, ok := v.(int); ok {
			integers = append(integers, number)
		}
	}
	return integers
}

func CountCodes(codes []int) map[int]int {

	var counts = make(map[int]int)
	for _, v := range codes {
		counts[v] += 1
	}
	return counts
}

func MostFrequentCode(stats map[int]int) int {
	var first = 0
	var code int
	if len(stats) == 0 {
		return 0
	}
	for k, _ := range stats {
		if first < stats[k] {
			first = stats[k]
			code = k
		}

	}
	return code
}

func ErrorPercentage(codes []int) float64 {
	if len(codes) == 0 {
		return 0
	}
	var count int
	for _, v := range codes {
		if v >= 400 && v <= 599 {
			count += 1
		}
	}
	return (float64(count) / float64(len(codes))) * 100
}
