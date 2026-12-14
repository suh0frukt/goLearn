package main

import "fmt"

type FullTimeEmployee struct {
	Name   string
	Salary float64
}

type PartTimeEmployee struct {
	Name  string
	Hours float64
	Rate  float64
}

type Freelancer struct {
	Name         string
	Projects     int
	ProjectPrice float64
}

type Employee interface {
	GetName() string
	CalculateSalary() float64
}

func (f FullTimeEmployee) GetName() string {
	return f.Name
}

func (f PartTimeEmployee) GetName() string {
	return f.Name
}
func (f Freelancer) GetName() string {
	return f.Name
}

func (f FullTimeEmployee) CalculateSalary() float64 {
	return f.Salary
}

func (f PartTimeEmployee) CalculateSalary() float64 {
	return f.Hours * f.Rate
}
func (f Freelancer) CalculateSalary() float64 {
	return f.ProjectPrice * float64(f.Projects)
}

func main() {

	emp := []Employee{
		FullTimeEmployee{Name: "Александр", Salary: 80000},
		PartTimeEmployee{Name: "Мария", Hours: 120, Rate: 500},
		Freelancer{Name: "Иван", Projects: 4, ProjectPrice: 15000},
		FullTimeEmployee{Name: "Ольга", Salary: 95000},
		PartTimeEmployee{Name: "Дмитрий", Hours: 80, Rate: 600},
		FullTimeEmployee{Name: "Иван", Salary: 120000},
		Freelancer{Name: "Мария", Projects: 3, ProjectPrice: 10000},
	}

	PrintEmployees(emp)
	fmt.Printf("Общая сумма зарплат: %.2f\n", TotalSalary(emp))

	highest := HighestPaid(emp)

	if highest != nil {
		fmt.Printf("Самый высокооплачиваемый сотрудник: %s\nЗарплата: %.2f\n",
			highest.GetName(), highest.CalculateSalary())
	} else {
		fmt.Println("Список сотрудников пуст")
	}
	fmt.Println("Карта зарплат: ", SalaryMap(emp))
	fmt.Println("Обновленная Карта зарплат: ", GroupSalariesByName(emp))
}

func PrintEmployees(employees []Employee) {
	for _, val := range employees {
		fmt.Printf("%s — %.2f\n",
			val.GetName(), val.CalculateSalary())
	}
}

func TotalSalary(employees []Employee) float64 {
	var total float64
	for _, val := range employees {
		total += val.CalculateSalary()
	}
	return total
}

func HighestPaid(employees []Employee) Employee {
	var hiestsal = employees[0]
	for _, v := range employees[1:] {
		if v.CalculateSalary() > hiestsal.CalculateSalary() {
			hiestsal = v
		}
	}
	return hiestsal
}

func SalaryMap(employees []Employee) map[string]float64 {

	var salaries = make(map[string]float64)
	for _, v := range employees {
		salaries[v.GetName()] = v.CalculateSalary()

	}
	return salaries
}

func GroupSalariesByName(employees []Employee) map[string][]float64 {

	var salaries = make(map[string][]float64)
	for _, v := range employees {
		salaries[v.GetName()] = append(salaries[v.GetName()], v.CalculateSalary())
	}
	return salaries
}
