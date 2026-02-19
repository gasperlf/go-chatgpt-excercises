package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
)

func main() {
	wp, err := NewPool(5, 5)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	wp.startWorker(ctx)

	for range 20 {
		task := NewTask(func() error {
			const urlString = "https://google.com"
			res, err := http.Get(urlString)
			if err != nil {
				return err
			}
			fmt.Printf("%s returned status code %d\n", urlString, res.StatusCode)
			return nil
		}, func(err error) {
			fmt.Println(err)
		})
		// Use Nonblocking
		//wp.AddTask(task)
		wp.AddTaskNonBlocking(task)
	}

	counter := 0
	for done := range wp.TasksCompleted() {
		if done {
			counter++
		}
		if counter == 20 {
			wp.Stop()
			return
		}
	}

}
