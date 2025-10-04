package main

import (
	"fmt"
	"math/rand"
	"time"
)

type Order struct {
	ID     int
	Status string
}

func main() {
	orders := generateOrders(20)

	processOrders(orders)

	updateOrderStatus(orders)

	reportOrderStatus(orders)

	fmt.Println("all operations completed. exiting")
}

func processOrders(orders []*Order) {
	for _, order := range orders {
		time.Sleep(time.Duration(rand.Intn(500)) * time.Millisecond)
		fmt.Printf("processing order %d\n", order.ID)
	}
}

func updateOrderStatus(orders []*Order) {
	for _, order := range orders {
		time.Sleep(time.Duration(rand.Intn(300)) * time.Millisecond)
		status := []string{
			"processing", "shipped", "delivered",
		}[rand.Intn(3)]
		order.Status = status

		fmt.Printf("updated order %d status: %s\n", order.ID, order.Status)
	}
}

func generateOrders(count int) []*Order {
	orders := make([]*Order, count)
	for i := 0; i < count; i++ {
		orders[i] = &Order{ID: i + 1, Status: "Pending"}
	}
	return orders
}

func reportOrderStatus(orders []*Order) {
	for i := 0; i < 5; i++ {
		time.Sleep(1 * time.Second)
		fmt.Println("\n--- order status report ---")
		for _, order := range orders {
			fmt.Printf("order %d: %s\n", order.ID, order.Status)
		}
		fmt.Println("------------\n")
	}
}

