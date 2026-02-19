package main

import (
	"context"
	"fmt"
	"sync"
)

func worker(ctx context.Context, id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup, t Transformer) {

	// 1. Ensure wg.Done() is called
	defer wg.Done()

	fmt.Printf("[Worker %d] started\n", id)

	// 2. Loop over the jobs channel
	for j := range jobs {

		select {
		// 4. Respect the ctx.Done() if the job needs to be cancelled
		case <-ctx.Done():
			results <- Result{JobID: j.ID, Err: ctx.Err()}
			return
		// 3. Call t.Transform and send the result to the results channel
		default:
			output, err := t.Transform(ctx, j.Input)
			results <- Result{JobID: j.ID, Output: output, Err: err}
		}
	}
	fmt.Printf("Worker done %d \n", id)
}
