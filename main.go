// версия 2
package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/fatih/color"
)

// CelsiusToFahrenheit переводит градусы Цельсия в градусы Фаренгейта.
func CelsiusToFahrenheit(c float64) float64 {
	return c*9/5 + 32
}

// FahrenheitToCelsius переводит градусы Фаренгейта в градусы Цельсия.
func FahrenheitToCelsius(f float64) float64 {
	return (f - 32) * 5 / 9
}

func main() {
	green := color.New(color.FgGreen, color.Bold)

	if len(os.Args) < 2 {
		fmt.Println("Использование: temperature <число>")
		fmt.Println("Пример:        temperature 36.6")
		os.Exit(1)
	}

	value, err := strconv.ParseFloat(os.Args[1], 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ошибка: %q — это не число\n", os.Args[1])
		os.Exit(1)
	}

	green.Printf("%.1f °C = %.1f °F\n", value, CelsiusToFahrenheit(value))
	fmt.Printf("%.1f °F = %.1f °C\n", value, FahrenheitToCelsius(value))
}
