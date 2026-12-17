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
