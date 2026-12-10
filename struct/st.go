// package main

// import "fmt"

// type Employee struct {
// 	Name   string
// 	Age    int
// 	Salary float64
// }

// var sl = []Employee{
// 	{"Вова", 25, 64},
// 	{"Стера", 22, 95},
// 	{"Сережа", 33, 71},
// }

// func main() {
// 	fmt.Println(getAveregeSalary(sl))
// 	emp := &Employee{"Олег", 15, 29}
// 	fmt.Println(emp)
// 	emp.GiveRaiseMEthod(7000)
// 	fmt.Println(emp)
// }

// func getAveregeSalary(emps []Employee) float64 {
// 	avg := 0.0
// 	for _, v := range emps {
// 		avg += v.Salary
// 	}
// 	return avg / float64(len(emps))
// }

// func (e *Employee) GiveRaiseMEthod(amount float64) {
// 	e.Salary += amount
// }

package main

import "fmt"

type Product struct {
	Name     string
	Prise    float64
	Quantity int
}

func main() {

	var sl = []Product{
		{"Milk", 250, 3},
		{"Bread", 45, 4},
		{"Apple", 22, 66},
	}

	for i := range sl {
		a := 10.0
		sl[i].ChangePrice(a)
	}
	fmt.Println(sl)
}

func (p *Product) ChangePrice(percent float64) {
	if percent > 0 {
		p.Prise = p.Prise * (1 + (percent / (percent * 10)))
	} else {
		p.Prise = p.Prise * (1 - (percent / (percent * 10)))
	}
}
