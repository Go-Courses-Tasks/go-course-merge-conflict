package main

import "fmt"

// Order представляет заказ в интернет-магазине
type Order struct {
	Product  string
	Quantity int
	Price    float64
}

// Total возвращает итоговую стоимость заказа
func (o Order) Total() float64 {
	return float64(o.Quantity) * o.Price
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
	fmt.Printf("Итого:    %.2f ₽\n", order.Total())
}
