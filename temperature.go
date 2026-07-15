package main

func celsiusToFahrenheit(c float64) (F float64) {
	F = c*9/5 + 32
	return
}

func fahrenheitToCelsius(f float64) (C float64) {
	C = (f - 32) * 5 / 9
	return
}

func convertTemperature(value float64, scale string) (result float64, message string) {
	if scale == "C" {
		result = celsiusToFahrenheit(value)
		message = "Успешно"
	} else if scale == "F" {
		result = fahrenheitToCelsius(value)
		message = "Успешно"
	} else {
		message = "Неизвестная шкала. Используйте C или F"
	}
	return
}
func main() {
	result1, message1 := convertTemperature(24, "E")
	println(result1, message1)
	result2, message2 := convertTemperature(554, "C")
	println(result2, message2)
	result3, message3 := convertTemperature(154, "F")
	println(result3, message3)

}
