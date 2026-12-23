package main

import "testing"

func TestCelsiusToFahrenheit(t *testing.T) {
	cases := []struct {
		in, want float64
	}{
		{0, 32},
		{100, 212},
		{40, 104},
		{-40, -40},
	}
	for _, c := range cases {
		got := CelsiusToFahrenheit(c.in)
		if got != c.want {
			t.Errorf("CelsiusToFahrenheit(%v) = %v, ожидалось %v", c.in, got, c.want)
		}
	}
}

func TestFahrenheitToCelsius(t *testing.T) {
	cases := []struct {
		in, want float64
	}{
		{32, 0},
		{212, 100},
		{-40, -40},
	}
	for _, c := range cases {
		got := FahrenheitToCelsius(c.in)
		if got != c.want {
			t.Errorf("FahrenheitToCelsius(%v) = %v, ожидалось %v", c.in, got, c.want)
		}
	}
}
