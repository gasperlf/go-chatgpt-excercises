package main

import (
	"context"
	"fmt"
	"log"
	"time"
)

func main() {

	start := time.Now()

	ctx := context.WithValue(context.Background(), "requestID", "req-1234")
	userID := 10
	val, err := fetchUserData(ctx, userID)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("fetched value:", val)
	fmt.Println("took", time.Since(start))
}

type Response struct {
	val int
	err error
}

func fetchUserData(ctx context.Context, userID int) (int, error) {
	// retrieve value from context
	val := ctx.Value("requestID")
	fmt.Println("request ID from context:", val)

	// create a child context with timeout
	ctx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()

	respCh := make(chan Response)

	go func() {
		val, err := fetchThirdPartyStuffWhichCanBeSlow()
		respCh <- Response{val, err}

	}()

	for {
		select {
		case <-ctx.Done():
			return 0, fmt.Errorf("fetching data from third party took too long")
		case resp := <-respCh:
			return resp.val, resp.err
		}
	}
}

func fetchThirdPartyStuffWhichCanBeSlow() (int, error) {
	time.Sleep(150 * time.Millisecond)
	return 42, nil
}
