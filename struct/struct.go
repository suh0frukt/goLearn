// package main

// type Employee struct {
// 	Id       int
// 	Name     string
// 	Position string
// 	Salary   float64
// }

// func PrintInfo(work []Employee) string {
// 	for _, emp := range work {
// 		print("ID:", emp.Id, " Name:", emp.Name, " Position:", emp.Position, "\n")
// 	}
// 	return ""
// }

// func main() {
// 	workers := []Employee{
// 		Employee{Id: 1, Name: "Alice", Position: "developer", Salary: 5000},
// 		Employee{Id: 2, Name: "Bob", Position: "Manager", Salary: 6000},
// 		Employee{Id: 3, Name: "Charlie", Position: "Designer", Salary: 4500},
// 	}
// 	PrintInfo(workers)
// }

package main

import "fmt"

type Book struct {
	Title       string
	Author      string
	Year        int
	IsAvailable bool
}

type Reader struct {
	Name  string
	Age   int
	Books []Book
}

func (b Book) PrintInfo() string {
	return fmt.Sprintf("%s - %s (%d). Доступна: %t", b.Title, b.Author, b.Year, b.IsAvailable)
}

func (b *Book) Borrow() bool {
	if b.IsAvailable {
		b.IsAvailable = false
		return true
	} else {
		return false
	}
}

func (b *Book) Return() {
	b.IsAvailable = true
}

func ShowBooks(r Reader) []Book {
	return r.Books
}

func (r *Reader) TakeBook(book *Book) (string, bool) {
	f, _ := BookInBooks(book.Title, *r)
	if f {
		message := "У вас уже есть эта книга"
		return message, false
	} else {
		if book.Borrow() {
			r.Books = append(r.Books, *book)
			return "Книга взята", true
		}
	}
	return "Книга занята", false
}

func BookInBooks(a string, r Reader) (bool, int) {
	for index, i := range r.Books {
		if i.Title == a {
			return true, index
		}
	}
	return false, 0
}

func (r *Reader) ReturnBook(title string) (string, bool) {
	found, index := BookInBooks(title, *r)
	if found {
		r.Books = append(r.Books[:index], r.Books[index+1:]...)
		return "Книга возвращена", true
	}
	return "У вас нет такой книги", false
}

func main() {

	b1 := Book{
		Title:       "Мастер и Маргарита",
		Author:      "Булгаков",
		Year:        1967,
		IsAvailable: true,
	}
	b2 := Book{
		Title:       "Преступление и наказание",
		Author:      "Достоевский",
		Year:        1866,
		IsAvailable: true,
	}
	// b3 := Book{
	// 	Title:       "Три товарища",
	// 	Author:      "Ремарк",
	// 	Year:        1936,
	// 	IsAvailable: true,
	// }
	r1 := Reader{
		Name: "Алексей",
	}

	message, success := r1.TakeBook(&b1)
	fmt.Println(message, success)

	message1, success1 := r1.TakeBook(&b1)
	fmt.Println(message1, success1)

	message2, success2 := r1.TakeBook(&b2)
	fmt.Println(message2, success2)

	for _, b := range r1.Books {
		fmt.Println(b)
	}

	message3, sucess3 := r1.ReturnBook("Мастер и Маргарита")
	fmt.Println(message3, sucess3)
	for _, c := range r1.Books {
		fmt.Println(c)
	}

}
