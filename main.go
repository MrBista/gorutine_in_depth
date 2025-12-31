package main

import (
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"
)

type Order struct {
	ID     int
	Status string
}

func main() {
	fmt.Println("Hello Go Rutine")
	ordersGenerated := generateOrders(100)

	var wg sync.WaitGroup

	wg.Add(2) // ini kaya async
	go processOrder(ordersGenerated, &wg)
	go updateStatusOrder(ordersGenerated, &wg)
	wg.Wait()
}

func processOrder(orders []*Order, wg *sync.WaitGroup) {
	defer wg.Done() // ini kaya await
	for _, v := range orders {
		time.Sleep(time.Duration(rand.Intn(500)) * time.Millisecond)

		log.Printf("Processing order %d\n", v.ID)
	}
}

func updateStatusOrder(orders []*Order, wg *sync.WaitGroup) {
	defer wg.Done() // ini kaya await
	for _, order := range orders {
		time.Sleep(time.Duration(rand.Intn(500)) * time.Millisecond)

		status := []string{
			"Processing", "Shipped", "Delivered",
		}[rand.Intn(3)]
		order.Status = status

		log.Printf("Updated order %d status: %s", order.ID, order.Status)
	}
}

func generateOrders(count int) []*Order {
	orders := make([]*Order, count)

	for i := 0; i < count; i++ {
		order := &Order{
			ID:     i + 1,
			Status: "pending",
		}
		orders[i] = order
	}
	return orders
}
