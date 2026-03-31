package main

import "fmt"

// Order представляет заказ в интернет-магазине
type Order struct {
	Product  string
	Quantity int
	Price    float64
}

// Total возвращает итоговую стоимость заказа с учётом НДС 20%
func (o Order) Total() float64 {
	return float64(o.Quantity) * o.Price * 1.20 // НДС 20%
}

func main() {
	order := Order{
		Product:  "Ноутбук",
		Quantity: 2,
		Price:    75000,
	}

	fmt.Printf("Товар:    %s\n", order.Product)
	fmt.Printf("Кол-во:   %d шт.\n", order.Quantity)
	fmt.Printf("Цена:     %.2f ₽\n", order.Price)
	fmt.Printf("НДС:      20%%\n")
	fmt.Printf("Итого:    %.2f ₽\n", order.Total())
}
