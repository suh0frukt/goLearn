package main

//Работа со слайсами удаление элемента, проход циклом, добавление элементов

// func main() {
// 	var shoppingList = []string{"Milk", "Bread", "Eggs"}
// 	println(cap(shoppingList))
// 	println(len(shoppingList))
// 	shoppingList = append(shoppingList, "Butter", "Cheese")
// 	println(cap(shoppingList))
// 	println(len(shoppingList))
// 	i := 1
// 	shoppingList = append(shoppingList[:i], shoppingList[i+1:]...)
// 	for j, b := range shoppingList {
// 		println(j, b)
// 	}

// }

// Функция удаления элемента из слайса по индексу
// func removeItem(slice []string, index int) []string {
// 	if index >= len(slice) {
// 		return slice
// 	}
// 		slice = append(slice[:index], slice[index+1:]...)
// 		return slice
// }

// func main() {
// 	items := []string{"A", "B", "C"}
// 	items = removeItem(items, 1)
// 	for _, a := range items {
// 		print(a)
// 	}
// }

func uniq(sl []int) []int {
	result := []int{}

	for _, g := range sl {
		if contains(result, g) {
			continue
		}
		result = append(result, g)

	}
	return result
}

func contains(slice []int, val int) bool {
	for _, v := range slice {
		if v == val {
			return true
		}
	}
	return false
}

func main() {
	res := uniq([]int{1, 2, 2, 3, 3, 2, 4})
	for _, a := range res {
		print(a)
	}
}
