package main

import "fmt"

func main() {
	var celsius float64
	celsius = 100.0
	result := CelsiusToFahrenheit(celsius)
	fmt.Printf("this temperecher is %.3f and fahrenheit is %.3f\n", celsius, result)

}

func CelsiusToFahrenheit(celsius float64) float64 {
	return (celsius * 9 / 5) + 32
}
