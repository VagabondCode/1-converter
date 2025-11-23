package main

import (
  "fmt"
)

// Константы курса валют
const usdToEur float64 = 0.92
const usdToRub float64 = 78.23

func main() {
  conv := usdToRub / usdToEur

  // Выводим результат с форматированием
  fmt.Printf("converter EUR to RUB = %.2f\n",conv)
}