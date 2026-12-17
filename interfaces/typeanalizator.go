/*
Задание — анализатор типов данных.

Цель задания — изучить механизм Type Switch и закрепить работу
с пустым интерфейсом any, структурами, методами, указателями,
слайсами, словарями и преобразованием типов.

На вход подаётся слайс []any, содержащий значения различных типов.

Необходимо реализовать структуру DataStorage для хранения данных,
распределённых по типам, и следующие методы:

 1. Process — пройти по входному слайсу и с помощью Type Switch
    определить тип каждого элемента. Распределить значения int,
    string, float64 и bool по соответствующим слайсам структуры.
    Отдельно подсчитать количество nil и элементов неизвестных типов.
    Для изменения оригинальной структуры использовать Pointer Receiver.

 2. PrintInfo — вывести содержимое всех полей структуры
    в читаемом формате.

 3. GetStatistics — сформировать и вернуть map[string]int,
    где ключ — название типа данных, а значение — количество
    элементов соответствующего типа.

 4. SumNumbers — вычислить общую сумму целых и дробных чисел
    с использованием явного преобразования int в float64.
    Строки, содержащие числа, в вычислениях не учитывать.

В функции main создать экземпляр структуры DataStorage,
обработать исходный слайс и вывести результаты работы всех методов.

Дополнительные условия:
- Не изменять исходный слайс.
- Обрабатывать неизвестные типы через default.
- Использовать Value Receiver для методов чтения данных.
- При повторном вызове Process накапливать результаты обработки.
*/
package main

import "fmt"

type DataStorage struct {
	Integers     []int
	Strings      []string
	Floats       []float64
	Booleans     []bool
	NilCount     int
	UnknownCount int
}

func (d *DataStorage) Process(data []any) {
	for _, v := range data {
		switch m := v.(type) {
		case int:
			d.Integers = append(d.Integers, m)
		case string:
			d.Strings = append(d.Strings, m)
		case float64:
			d.Floats = append(d.Floats, m)
		case bool:
			d.Booleans = append(d.Booleans, m)
		case nil:
			d.NilCount++
		default:
			d.UnknownCount++
		}
	}
}

func (d DataStorage) PrintInfo() {
	fmt.Printf("Целые числа: %v\n", d.Integers)
	fmt.Printf("Строки: %v\n", d.Strings)
	fmt.Printf("Дробные числа: %v\n", d.Floats)
	fmt.Printf("Логические значения: %v\n", d.Booleans)
	fmt.Printf("Количество nil: %v\n", d.NilCount)
	fmt.Printf("Неизвестных типов: %v\n", d.UnknownCount)
}

func (d DataStorage) GetStatistics() map[string]int {
	var v = make(map[string]int)
	v["int"] = len(d.Integers)
	v["string"] = len(d.Strings)
	v["float64"] = len(d.Floats)
	v["bool"] = len(d.Booleans)
	v["nil"] = d.NilCount
	v["unknown"] = d.UnknownCount
	return v
}

func (d DataStorage) SumNumbers() float64 {
	countInt := 0
	countFloat := 0.0
	for _, v := range d.Integers {
		countInt += v
	}
	for _, v := range d.Floats {
		countFloat += v
	}

	return countFloat + float64(countInt)
}

func main() {
	data := []any{
		10, "Go", true, 3.14,
		20, "Python", false, nil,
		30, 2.5, "Java", true,
		[]int{1, 2, 3},
		"Backend", 40, nil,
		5.5, false, 50, "100",
	}
	var storage DataStorage
	storage.Process(data)
	fmt.Println(storage)
	storage.PrintInfo()
	mp := storage.GetStatistics()
	fmt.Println(mp)
	fmt.Printf("Сумма всех чисел: %v", storage.SumNumbers())
}
