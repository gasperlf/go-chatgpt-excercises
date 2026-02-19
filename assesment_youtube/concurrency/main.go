package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Order struct {
	ID     int
	Status string
	mu     sync.Mutex
}

var (
	totalUpdates int
	updateMutex  sync.Mutex
)

func main() {

	var wg sync.WaitGroup
	wg.Add(3)

	orderChan := make(chan *Order, 20)
	processedChan := make(chan *Order, 20)

	go func() {
		defer wg.Done()
		for _, order := range generateOrder(20) {
			orderChan <- order
		}
		close(orderChan)
		fmt.Println("Done with generating orders!")
	}()

	go processOrder(orderChan, processedChan, &wg)

	go func() {
		defer wg.Done()
		for {
			select {
			case processedOrder, ok := <-processedChan:
				if !ok {
					fmt.Println("Processing channel closed!")
					return
				}
				fmt.Printf("Processed order %d  with status: %s\n", processedOrder.ID, processedOrder.Status)
			case <-time.After(10 * time.Second):
				fmt.Println("Timeout  waiting for operations to complete!")
				return
			}
		}
	}()

	wg.Wait()
	fmt.Println("All operations completed successfully!")
}

func processOrder(inChan <-chan *Order, outChan chan<- *Order, wg *sync.WaitGroup) {

	defer wg.Done()

	for order := range inChan {
		time.Sleep(
			time.Duration(rand.Intn(500)) * time.Millisecond)
		order.Status = "Processed"
		outChan <- order
	}
	close(outChan)
}

func generateOrder(count int) []*Order {

	orders := make([]*Order, count)

	for i := 0; i < count; i++ {
		orders[i] = &Order{
			ID:     i + 1,
			Status: "Pending",
		}
	}
	return orders
}

func updateOrderStatus(order *Order) {

	order.mu.Lock()
	time.Sleep(
		time.Duration(rand.Intn(300)) * time.Millisecond)

	status := []string{"Processing", "Shipped", "Delivered"}[rand.Intn(3)]
	order.Status = status
	fmt.Printf("Updated order %d status to %s\n", order.ID, order.Status)

	order.mu.Unlock()

	updateMutex.Lock()
	defer updateMutex.Unlock()

	currentUpdates := totalUpdates
	time.Sleep(5 * time.Millisecond)

	totalUpdates = currentUpdates + 1

}

/*
func processOrder(order []*Order) {

		for _, o := range order {
			time.Sleep(
				time.Duration(rand.Intn(500)) * time.Millisecond)
			fmt.Printf("Processing order %d\n", o.ID)
		}
	}
*/
func reportOrderStatus(orders []*Order) {

	for i := 0; i < 5; i++ {
		time.Sleep(time.Second)
		fmt.Printf("\n--- Order status report---")
		for _, order := range orders {
			fmt.Printf("Order %d status: %s\n", order.ID, order.Status)
		}
	}
}
